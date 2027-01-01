package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Depthmark/repositories-settings/internal/catalog"
	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/ghclient"
	"github.com/Depthmark/repositories-settings/internal/logger"
	"github.com/Depthmark/repositories-settings/internal/reconciler"
)

// onlyReviewCalls fails unless every request the fake GitHub received
// listed the pull request's files, looked the pull request or a permission
// up, or wrote the check run: no settings, no live state and no comment.
func onlyReviewCalls(t *testing.T, gh *ghStub) {
	t.Helper()
	for _, r := range gh.requests() {
		switch {
		case r.Method == http.MethodGet && r.Path == "/repos/o/r/pulls/42":
		case r.Method == http.MethodGet && r.Path == "/repos/o/r/pulls/42/files":
		case r.Method == http.MethodGet && strings.HasPrefix(r.Path, "/repos/o/r/collaborators/"):
		case strings.HasPrefix(r.Path, "/repos/o/r/check-runs"):
		default:
			t.Errorf("the fake GitHub received %s %s; want no settings, live-state or comment call", r.Method, r.Path)
		}
	}
}

// refusedAs fails unless the response names reason and the only check run
// write fails the check with title and the fixed explanation.
func refusedAs(t *testing.T, gh *ghStub, body, reason, title string) {
	t.Helper()
	var got struct {
		Refused string `json:"refused"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil || got.Refused != reason {
		t.Fatalf("response %s, want refused %q", body, reason)
	}
	writes := gh.checkWrites(t)
	if len(writes) != 1 {
		t.Fatalf("check run writes = %+v, want one completed write", writes)
	}
	w := writes[0]
	if w.Method != http.MethodPost || w.Status != "completed" || w.Conclusion != "failure" || w.Output.Title != title {
		t.Fatalf("check run = %s %s/%s %q, want POST completed/failure %q", w.Method, w.Status, w.Conclusion, w.Output.Title, title)
	}
	if !strings.Contains(w.Output.Summary, "read no live setting") || !strings.Contains(w.Output.Summary, "no re-run or command") {
		t.Fatalf("check run summary %q, want the fixed explanation", w.Output.Summary)
	}
}

// A pull request whose head is a fork's, or whose head repository GitHub
// no longer names, makes the service read no settings and no live state
// and post no comment, and fails the check: a fork never changes the
// repository's settings.
func TestWebhook_PullRequest_SkipsForkHeads(t *testing.T) {
	tests := []struct {
		name     string
		headRepo map[string]any
	}{
		{name: "head in a fork", headRepo: map[string]any{"full_name": "mallory/r"}},
		{name: "head in a fork named like the repository", headRepo: map[string]any{"full_name": "o/r-fork"}},
		{name: "deleted fork", headRepo: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			var refs []string
			s := newServer(t, gh, settingsByRef(&refs))

			rr := postWebhook(s, "pull_request", pullRequestEventFrom("opened", "main", "alice", tt.headRepo))
			if rr.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
			}
			if len(refs) != 0 {
				t.Fatalf("settings loaded at %q for a fork's head", refs)
			}
			if got := gh.count(http.MethodGet, "/repos/o/r/collaborators/alice/permission"); got != 0 {
				t.Fatalf("permission lookups = %d, want none: a fork is refused first", got)
			}
			onlyReviewCalls(t, gh)
			refusedAs(t, gh, rr.Body.String(), "pull request from a fork", "Refused: settings changes from a fork")
		})
	}

	t.Run("a fork that changes no settings still passes", func(t *testing.T) {
		gh := newGHStub(t)
		defer gh.close()
		gh.files = []map[string]any{{"filename": "README.md", "status": "modified"}}
		var refs []string
		s := newServer(t, gh, settingsByRef(&refs))

		rr := postWebhook(s, "pull_request", pullRequestEventFrom("opened", "main", "mallory", map[string]any{"full_name": "mallory/r"}))
		if rr.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
		}
		writes := gh.checkWrites(t)
		if len(writes) != 1 || writes[0].Conclusion != "success" || writes[0].Output.Title != "No settings changes" {
			t.Fatalf("check run writes = %+v, want one success: no settings changes", writes)
		}
		if len(refs) != 0 || gh.count(http.MethodGet, "/repos/o/r/collaborators/mallory/permission") != 0 {
			t.Fatalf("settings loaded at %q or permission looked up for a pull request that changes no settings", refs)
		}
		onlyReviewCalls(t, gh)
	})
}

// A pull request from a branch of the repository dry-runs for an author
// with write, maintain or admin, and fails the check below that. The
// author's own permission decides, looked up on GitHub, not the payload's
// author_association.
func TestWebhook_PullRequest_DryRunNeedsWriteAuthor(t *testing.T) {
	tests := []struct {
		name                 string
		permission, roleName string
		wantDryRun           bool
	}{
		{name: "write", permission: "write", roleName: "write", wantDryRun: true},
		{name: "maintain", permission: "write", roleName: "maintain", wantDryRun: true},
		{name: "admin", permission: "admin", roleName: "admin", wantDryRun: true},
		{name: "read", permission: "read", roleName: "read"},
		{name: "triage", permission: "read", roleName: "triage"},
		{name: "no access", permission: "none"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			gh.permission, gh.roleName = tt.permission, tt.roleName
			var refs []string
			s := newServer(t, gh, settingsByRef(&refs))

			rr := postWebhook(s, "pull_request", pullRequestEventFrom("synchronize", "main", "bob", map[string]any{"full_name": "O/R"}))
			if rr.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
			}
			if got := gh.count(http.MethodGet, "/repos/o/r/collaborators/bob/permission"); got != 1 {
				t.Fatalf("lookups of the author's permission = %d, want 1", got)
			}
			if !tt.wantDryRun {
				if len(refs) != 0 {
					t.Fatalf("settings loaded at %q for an author with %s", refs, tt.roleName)
				}
				onlyReviewCalls(t, gh)
				refusedAs(t, gh, rr.Body.String(), "author below write permission", "Refused: author below write permission")
				return
			}
			if len(refs) != 1 || refs[0] != "headsha" {
				t.Fatalf("settings refs = %q, want the head once", refs)
			}
			writes := gh.checkWrites(t)
			if len(writes) != 2 || writes[0].Status != "in_progress" || writes[1].Status != "completed" {
				t.Fatalf("check run writes = %+v, want the dry run's in_progress then completed", writes)
			}
		})
	}
}

// A permission lookup that fails reads nothing live and fails the check
// with its trace ID, so a required check stays red until a re-run; the
// log names the repository, the pull request, the user and GitHub's
// status, and the payload's author_association is never used instead.
func TestWebhook_PullRequest_PermissionLookupFailureSkips(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusBadGateway} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			gh.permStatus = status
			var logs bytes.Buffer
			var refs []string
			s := newServerWithLogger(t, gh, settingsByRef(&refs), slog.New(slog.NewJSONHandler(&logs, nil)))

			payload := strings.Replace(pullRequestEventFrom("opened", "main", "carol", map[string]any{"full_name": "o/r"}),
				`"user":{"login":"carol"}`, `"user":{"login":"carol"},"author_association":"OWNER"`, 1)
			rr := postWebhook(s, "pull_request", payload)
			if rr.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want 500: %s", rr.Code, rr.Body.String())
			}
			if len(refs) != 0 {
				t.Fatalf("settings loaded at %q after a failed lookup", refs)
			}
			onlyReviewCalls(t, gh)
			writes := gh.checkWrites(t)
			if len(writes) != 1 || writes[0].Conclusion != "failure" || writes[0].Output.Title != "Dry run could not finish" {
				t.Fatalf("check run writes = %+v, want one failure: dry run could not finish", writes)
			}
			for _, want := range []string{`"repo":"o/r"`, `"pr":42`, `"user":"carol"`, fmt.Sprintf(`"status":%d`, status)} {
				if !strings.Contains(logs.String(), want) {
					t.Errorf("log %s does not carry %s", logs.String(), want)
				}
			}
		})
	}
}

// A recheck repeats the pull_request trust check with the looked-up pull
// request's author and head repository: a fork head, a deleted fork or an
// author below write reads no settings, reads no live state and posts no
// comment.
func TestWebhook_IssueComment_RecheckTrusted(t *testing.T) {
	tests := []struct {
		name       string
		fork       bool
		headRepo   string
		permission string
		roleName   string
		wantReason string
		wantTitle  string
	}{
		{name: "fork head is refused", fork: true, headRepo: "fork/r",
			wantReason: "pull request from a fork", wantTitle: "Refused: settings changes from a fork"},
		{name: "deleted fork is refused", fork: true, headRepo: "",
			wantReason: "pull request from a fork", wantTitle: "Refused: settings changes from a fork"},
		{name: "author below write is refused", permission: "read", roleName: "read",
			wantReason: "author below write permission", wantTitle: "Refused: author below write permission"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			if tt.fork {
				gh.headRepo = tt.headRepo
			}
			if tt.permission != "" {
				gh.permission, gh.roleName = tt.permission, tt.roleName
			}
			var refs []string
			s := newServer(t, gh, settingsByRef(&refs))

			rr := postWebhook(s, "issue_comment", recheckPayload())
			refusedAs(t, gh, rr.Body.String(), tt.wantReason, tt.wantTitle)
			if len(refs) != 0 || gh.count(http.MethodGet, "/repos/o/r") != 0 {
				t.Fatalf("settings loaded at %q and live state read %d times, want neither", refs, gh.count(http.MethodGet, "/repos/o/r"))
			}
			if got := len(gh.postedBodies()); got != 0 {
				t.Fatalf("comments posted = %d, want 0", got)
			}
		})
	}
}

// A recheck whose trust lookup fails fails the check with the trace ID,
// never falling back to the payload's author_association.
func TestWebhook_IssueComment_RecheckTrustLookupFailure(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	gh.permStatus = http.StatusBadGateway
	var logs bytes.Buffer
	var refs []string
	s := newServerWithLogger(t, gh, settingsByRef(&refs), slog.New(slog.NewJSONHandler(&logs, nil)))

	rr := postWebhook(s, "issue_comment", recheckPayload())
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rr.Code, rr.Body.String())
	}
	if len(refs) != 0 {
		t.Fatalf("settings loaded at %q after a failed lookup", refs)
	}
	writes := gh.checkWrites(t)
	if len(writes) != 1 || writes[0].Conclusion != "failure" || writes[0].Output.Title != "Dry run could not finish" {
		t.Fatalf("check run writes = %+v, want one failure: dry run could not finish", writes)
	}
	for _, want := range []string{`"repo":"o/r"`, `"pr":42`, `"user":"alice"`, fmt.Sprintf(`"status":%d`, http.StatusBadGateway)} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log %s does not carry %s", logs.String(), want)
		}
	}
}

// A re-run of the check repeats the pull_request trust check with the
// pull request looked up, since the re-run data names no author and no
// full repository name: a fork head, a deleted fork or an author below
// write reads no settings, reads no live state and posts no comment, and
// fails the check.
func TestWebhook_CheckRerunTrusted(t *testing.T) {
	tests := []struct {
		name       string
		event      string
		payload    string
		fork       bool
		headRepo   string
		permission string
		roleName   string
		wantReason string
		wantTitle  string
	}{
		{name: "check run re-run of a fork", event: "check_run",
			payload: checkRunEvent("rerequested", "repo-settings", pullInto("main")),
			fork:    true, headRepo: "fork/r",
			wantReason: "pull request from a fork", wantTitle: "Refused: settings changes from a fork"},
		{name: "check suite re-run of a fork", event: "check_suite",
			payload: checkSuiteEvent("rerequested", pullInto("main")),
			fork:    true, headRepo: "fork/r",
			wantReason: "pull request from a fork", wantTitle: "Refused: settings changes from a fork"},
		{name: "check run re-run of a deleted fork", event: "check_run",
			payload:    checkRunEvent("rerequested", "repo-settings", pullInto("main")),
			fork:       true,
			wantReason: "pull request from a fork", wantTitle: "Refused: settings changes from a fork"},
		{name: "check run re-run of an author below write", event: "check_run",
			payload:    checkRunEvent("rerequested", "repo-settings", pullInto("main")),
			permission: "read", roleName: "read",
			wantReason: "author below write permission", wantTitle: "Refused: author below write permission"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			if tt.fork {
				gh.headRepo = tt.headRepo
			}
			if tt.permission != "" {
				gh.permission, gh.roleName = tt.permission, tt.roleName
			}
			var refs []string
			s := newServer(t, gh, settingsByRef(&refs))

			rr := postWebhook(s, tt.event, tt.payload)
			refusedAs(t, gh, rr.Body.String(), tt.wantReason, tt.wantTitle)
			if got := gh.count(http.MethodGet, "/repos/o/r/pulls/42"); got != 1 {
				t.Fatalf("pull request lookups = %d, want 1: the re-run data names no author and no full repository name", got)
			}
			if len(refs) != 0 || gh.count(http.MethodGet, "/repos/o/r") != 0 {
				t.Fatalf("settings loaded at %q and live state read %d times, want neither", refs, gh.count(http.MethodGet, "/repos/o/r"))
			}
			if got := len(gh.postedBodies()); got != 0 {
				t.Fatalf("comments posted = %d, want 0", got)
			}
		})
	}
}

// A re-run whose pull request lookup fails fails the check with the trace
// ID: the re-run data names no author and no full repository name, so
// without the lookup the check cannot vouch for the pull request.
func TestWebhook_CheckRerunLookupFailure(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	gh.pullStatus = http.StatusBadGateway
	var logs bytes.Buffer
	var refs []string
	s := newServerWithLogger(t, gh, settingsByRef(&refs), slog.New(slog.NewJSONHandler(&logs, nil)))

	rr := postWebhook(s, "check_run", checkRunEvent("rerequested", "repo-settings", pullInto("main")))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rr.Code, rr.Body.String())
	}
	if len(refs) != 0 {
		t.Fatalf("settings loaded at %q after a failed lookup", refs)
	}
	writes := gh.checkWrites(t)
	if len(writes) != 1 || writes[0].Conclusion != "failure" || writes[0].Output.Title != "Dry run could not finish" {
		t.Fatalf("check run writes = %+v, want one failure: dry run could not finish", writes)
	}
	if !strings.Contains(logs.String(), "getting pull request") {
		t.Errorf("log %s does not carry the failed lookup", logs.String())
	}
}

// A prTarget without Trust fails closed: the bot cannot vouch for the
// head or the author, so it reads nothing and fails the check.
func TestReviewPullRequest_NoTrustFailsClosed(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	rl := ghclient.NewRateLimiter(logger.Discard(), ghclient.Options{Concurrency: 4})
	t.Cleanup(rl.Stop)
	cl := ghclient.New(ghclient.Config{APIURL: gh.srv.URL, Limiter: rl, HTTPClient: gh.srv.Client(), Logger: logger.Discard()})
	var refs []string
	h := &webhookHandler{deps: Deps{
		Logger: logger.Discard(), Client: cl,
		Reconciler: reconciler.New(logger.Discard()),
		Settings:   settingsByRef(&refs), Language: catalog.English, AppSlug: "repo-settings",
	}}
	rr := httptest.NewRecorder()
	h.reviewPullRequest(rr, context.Background(), config.Repo{Owner: "o", Name: "r"},
		prTarget{Number: 42, HeadSHA: "headsha", IntoDefault: true, MayHaveComment: true}, reviewChanges)
	refusedAs(t, gh, rr.Body.String(), "trusted context missing", "Refused: could not verify the pull request")
	if len(refs) != 0 || gh.count(http.MethodGet, "/repos/o/r") != 0 {
		t.Fatalf("settings loaded at %q and live state read %d times, want neither", refs, gh.count(http.MethodGet, "/repos/o/r"))
	}
}
