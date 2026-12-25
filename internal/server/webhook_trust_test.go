package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

// onlyReviewCalls fails unless every request the fake GitHub received
// listed the pull request's files, looked up a permission or wrote the
// check run: no settings, no live state and no comment.
func onlyReviewCalls(t *testing.T, gh *ghStub) {
	t.Helper()
	for _, r := range gh.requests() {
		switch {
		case r.Method == http.MethodGet && r.Path == "/repos/o/r/pulls/42/files":
		case r.Method == http.MethodGet && strings.HasPrefix(r.Path, "/repos/o/r/collaborators/"):
		case strings.HasPrefix(r.Path, "/repos/o/r/check-runs"):
		default:
			t.Errorf("the fake GitHub received %s %s; want no settings, live-state or comment call", r.Method, r.Path)
		}
	}
}

// skippedAs fails unless the response names reason and the only check run
// write completes it neutral with title.
func skippedAs(t *testing.T, gh *ghStub, body, reason, title string) {
	t.Helper()
	var got struct {
		Skipped string `json:"skipped"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil || got.Skipped != reason {
		t.Fatalf("response %s, want skipped %q", body, reason)
	}
	writes := gh.checkWrites(t)
	if len(writes) != 1 {
		t.Fatalf("check run writes = %+v, want one completed write", writes)
	}
	w := writes[0]
	if w.Method != http.MethodPost || w.Status != "completed" || w.Conclusion != "neutral" || w.Output.Title != title {
		t.Fatalf("check run = %s %s/%s %q, want POST completed/neutral %q", w.Method, w.Status, w.Conclusion, w.Output.Title, title)
	}
	if !strings.Contains(w.Output.Summary, "read no live setting") {
		t.Fatalf("check run summary %q, want the fixed explanation", w.Output.Summary)
	}
}

// A pull request whose head is a fork's, or whose head repository GitHub
// no longer names, makes the service read no settings and no live state
// and post no comment; the check is neutral, so a required check still
// lets a maintainer merge after reading the diff.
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
			skippedAs(t, gh, rr.Body.String(), "pull request from a fork", "Not reviewed: pull request from a fork")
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
// with write, maintain or admin, and is skipped below that. The author's
// own permission decides, looked up on GitHub, not the payload's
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
				skippedAs(t, gh, rr.Body.String(), "author below write permission", "Not reviewed: author below write permission")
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
