package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Depthmark/repositories-settings/internal/catalog"
	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/yamlstrict"
)

// checkWrite is one check run write the fake GitHub received.
type checkWrite struct {
	Method     string
	Name       string `json:"name"`
	HeadSHA    string `json:"head_sha"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	Output     struct {
		Title   string `json:"title"`
		Summary string `json:"summary"`
	} `json:"output"`
}

// checkWrites returns every check run write, oldest first.
func (g *ghStub) checkWrites(t *testing.T) []checkWrite {
	t.Helper()
	var out []checkWrite
	for _, r := range g.reqs {
		if !strings.HasPrefix(r.Path, "/repos/o/r/check-runs") {
			continue
		}
		w := checkWrite{Method: r.Method}
		if err := json.Unmarshal([]byte(r.Body), &w); err != nil {
			t.Fatalf("check run write %s %s: %v", r.Method, r.Path, err)
		}
		out = append(out, w)
	}
	return out
}

// pullRequestEvent is a pull_request delivery for pull request 42 at
// headsha, into base, opened by alice from a branch of o/r.
func pullRequestEvent(action, base string) string {
	return pullRequestEventFrom(action, base, "alice", map[string]any{"full_name": "o/r"})
}

// pullRequestEventFrom is pullRequestEvent opened by author, with headRepo
// as the head's repository; a nil headRepo sends it as null.
func pullRequestEventFrom(action, base, author string, headRepo map[string]any) string {
	var repo any
	if headRepo != nil {
		repo = headRepo
	}
	return marshalJSON(map[string]any{
		"action": action, "number": 42,
		"repository": map[string]any{"name": "r", "full_name": "o/r", "owner": map[string]any{"login": "o"}, "default_branch": "main"},
		"pull_request": map[string]any{
			"number": 42,
			"user":   map[string]any{"login": author},
			"head":   map[string]any{"ref": "feature", "sha": "headsha", "repo": repo},
			"base":   map[string]any{"ref": base},
		},
	})
}

// describedAs plans a repository description of desc and records every
// ref the settings were loaded at. The fake GitHub's live description is
// "live", so desc "live" plans no change.
func describedAs(desc string, refs *[]string) func(context.Context, config.Repo, string) (*config.Resolution, error) {
	return func(_ context.Context, _ config.Repo, ref string) (*config.Resolution, error) {
		*refs = append(*refs, ref)
		return config.RepoOnly(&config.Settings{Repo: &config.RepoConfig{Description: config.Ptr(desc)}}), nil
	}
}

// A pull request that changes settings gets one check run at its head,
// in progress first, then completed with the dry run's verdict.
func TestWebhook_PullRequest_ReportsTheCheckRun(t *testing.T) {
	invalid := func(_ context.Context, _ config.Repo, _ string) (*config.Resolution, error) {
		return nil, &config.ValidationError{File: "teams.yml", Problems: []yamlstrict.Problem{{Code: yamlstrict.CodeRequired, Line: 3, Path: "teams[0].slug"}}}
	}
	unreachable := func(_ context.Context, _ config.Repo, _ string) (*config.Resolution, error) {
		return nil, errors.New("contents API unreachable")
	}
	var refs []string
	tests := []struct {
		name           string
		settings       func(context.Context, config.Repo, string) (*config.Resolution, error)
		repoStatus     int
		wantStatus     int
		wantConclusion string
		wantTitle      string
		wantSummary    string
	}{
		{name: "settings already match", settings: describedAs("live", &refs), wantStatus: 200,
			wantConclusion: "success", wantTitle: "Settings already match", wantSummary: "no changes"},
		{name: "changes apply on merge", settings: describedAs("from-head", &refs), wantStatus: 200,
			wantConclusion: "neutral", wantTitle: "1 change(s) apply on merge", wantSummary: "from-head"},
		{name: "a lane fails", settings: describedAs("from-head", &refs), repoStatus: http.StatusForbidden, wantStatus: 200,
			wantConclusion: "failure", wantTitle: "Settings cannot apply", wantSummary: "blocked"},
		{name: "invalid settings", settings: invalid, wantStatus: 200,
			wantConclusion: "failure", wantTitle: "Invalid settings", wantSummary: "teams.yml"},
		{name: "dry run cannot finish", settings: unreachable, wantStatus: 500,
			wantConclusion: "failure", wantTitle: "Dry run could not finish", wantSummary: "@repo-settings recheck"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			gh.repoStatus = tt.repoStatus
			s := newServer(t, gh, tt.settings)

			rr := postWebhook(s, "pull_request", pullRequestEvent("opened", "main"))
			if rr.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rr.Code, tt.wantStatus, rr.Body.String())
			}
			writes := gh.checkWrites(t)
			if len(writes) != 2 {
				t.Fatalf("check run writes = %d, want 2 (create, complete): %+v", len(writes), writes)
			}
			start, done := writes[0], writes[1]
			if start.Method != http.MethodPost || start.Name != "repo-settings" || start.HeadSHA != "headsha" || start.Status != "in_progress" {
				t.Fatalf("first write = %+v, want POST repo-settings in_progress at headsha", start)
			}
			if done.Method != http.MethodPatch || done.Status != "completed" || done.Conclusion != tt.wantConclusion {
				t.Fatalf("last write = %s %s/%s, want PATCH completed/%s", done.Method, done.Status, done.Conclusion, tt.wantConclusion)
			}
			if done.Output.Title != tt.wantTitle || !strings.Contains(done.Output.Summary, tt.wantSummary) {
				t.Fatalf("output = %q / %q, want title %q and a summary naming %q",
					done.Output.Title, done.Output.Summary, tt.wantTitle, tt.wantSummary)
			}
			if tt.wantStatus == 500 {
				var body struct {
					TraceID string `json:"trace_id"`
				}
				_ = json.Unmarshal(rr.Body.Bytes(), &body)
				if body.TraceID == "" || !strings.Contains(done.Output.Summary, body.TraceID) {
					t.Fatalf("summary %q does not carry the response's trace ID %q", done.Output.Summary, body.TraceID)
				}
			}
		})
	}
}

// A pull request that changes no settings passes at once, whatever the
// default branch holds: no settings read, no live read, no new comment.
func TestWebhook_PullRequest_NoSettingsChangesPasses(t *testing.T) {
	tests := []struct {
		name        string
		action      string
		sticky      string
		wantRewrite bool
	}{
		{name: "opened", action: "opened"},
		{name: "synchronize that reverts a settings change", action: "synchronize", sticky: "old plan", wantRewrite: true},
		{name: "synchronize with no comment", action: "synchronize"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			gh.files = []map[string]any{{"filename": "README.md", "status": "modified"}}
			gh.sticky = tt.sticky
			var refs []string
			s := newServer(t, gh, describedAs("from-head", &refs))

			rr := postWebhook(s, "pull_request", pullRequestEvent(tt.action, "main"))
			if rr.Code != 200 || !strings.Contains(rr.Body.String(), "no settings changes") {
				t.Fatalf("got %d %s, want 200 and no settings changes", rr.Code, rr.Body.String())
			}
			if len(refs) != 0 || gh.count(http.MethodGet, "/repos/o/r") != 0 {
				t.Fatalf("settings loaded at %q and live state read %d times, want neither", refs, gh.count(http.MethodGet, "/repos/o/r"))
			}
			writes := gh.checkWrites(t)
			if len(writes) != 1 || writes[0].Method != http.MethodPost || writes[0].Conclusion != "success" ||
				writes[0].Output.Title != "No settings changes" || writes[0].HeadSHA != "headsha" {
				t.Fatalf("check run writes = %+v, want one completed success titled No settings changes", writes)
			}
			if got := len(gh.postedBodies()); got != 0 {
				t.Fatalf("comments posted = %d, want 0", got)
			}
			rewrites := gh.count(http.MethodPatch, "/repos/o/r/issues/comments/556")
			if tt.wantRewrite != (rewrites == 1) {
				t.Fatalf("sticky rewrites = %d, want rewrite %v", rewrites, tt.wantRewrite)
			}
			if tt.action == "opened" && gh.count(http.MethodGet, "/repos/o/r/issues/42/comments") != 0 {
				t.Fatal("an opened pull request had its comments listed")
			}
		})
	}
}

// Each way a pull request can touch the settings directory gets a dry run.
func TestWebhook_PullRequest_CountsEverySettingsChange(t *testing.T) {
	manyFiles := make([]map[string]any, 3000)
	for i := range manyFiles {
		manyFiles[i] = map[string]any{"filename": fmt.Sprintf("docs/page-%d.md", i), "status": "added"}
	}
	tests := []struct {
		name  string
		files []map[string]any
	}{
		{name: "a settings file removed", files: []map[string]any{{"filename": ".github/settings/repo.yml", "status": "removed"}}},
		{name: "a settings file renamed out", files: []map[string]any{
			{"filename": "docs/repo.yml", "previous_filename": ".github/settings/repo.yml", "status": "renamed"},
		}},
		{name: "a list cut at 3000 files", files: manyFiles},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			gh.files = tt.files
			var refs []string
			s := newServer(t, gh, describedAs("live", &refs))

			rr := postWebhook(s, "pull_request", pullRequestEvent("opened", "main"))
			if rr.Code != 200 {
				t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
			}
			if len(refs) != 1 || refs[0] != "headsha" {
				t.Fatalf("settings refs = %q, want a dry run of headsha", refs)
			}
		})
	}
}

// A pull request into another branch, or one whose repository names no
// default branch, gets no dry run, no comment and no check run.
func TestWebhook_PullRequest_SkipsOtherBranches(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    string
	}{
		{name: "into another branch", payload: pullRequestEvent("opened", "release"), want: "not into the default branch"},
		{name: "no default branch", payload: strings.Replace(pullRequestEvent("opened", "main"), `"default_branch":"main",`, "", 1),
			want: "missing default branch"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			var refs []string
			s := newServer(t, gh, describedAs("from-head", &refs))

			rr := postWebhook(s, "pull_request", tt.payload)
			if rr.Code != 200 || !strings.Contains(rr.Body.String(), tt.want) {
				t.Fatalf("got %d %s, want 200 naming %q", rr.Code, rr.Body.String(), tt.want)
			}
			if len(gh.requests()) != 0 || len(refs) != 0 {
				t.Fatalf("GitHub got %v and settings loaded at %q, want nothing", gh.requests(), refs)
			}
		})
	}
}

// A file listing that fails fails the check closed, before any settings
// are read.
func TestWebhook_PullRequest_FileListingFailureFailsTheCheck(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	gh.filesStatus = http.StatusBadGateway
	var refs []string
	s := newServer(t, gh, describedAs("from-head", &refs))

	rr := postWebhook(s, "pull_request", pullRequestEvent("opened", "main"))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rr.Code, rr.Body.String())
	}
	writes := gh.checkWrites(t)
	if len(writes) != 1 || writes[0].Conclusion != "failure" || writes[0].Output.Title != "Dry run could not finish" {
		t.Fatalf("check run writes = %+v, want one failure: Dry run could not finish", writes)
	}
	if len(refs) != 0 {
		t.Fatalf("settings loaded at %q, want no load", refs)
	}
}

// An installation that has not accepted checks: write keeps its sticky
// comment, tries the check once, and logs why it is missing.
func TestWebhook_PullRequest_RefusedCheckKeepsTheComment(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	gh.checkStatus = http.StatusForbidden
	var refs []string
	var logs bytes.Buffer
	s := newServerWithLogger(t, gh, describedAs("from-head", &refs), slog.New(slog.NewTextHandler(&logs, nil)))

	rr := postWebhook(s, "pull_request", pullRequestEvent("opened", "main"))
	if rr.Code != 200 {
		t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
	}
	if got := len(gh.checkWrites(t)); got != 1 {
		t.Fatalf("check run writes = %d, want 1: a refusal stops the rest", got)
	}
	if bodies := gh.postedBodies(); len(bodies) != 1 || !strings.Contains(bodies[0], "from-head") {
		t.Fatalf("comments = %q, want the dry-run comment as before", bodies)
	}
	if !strings.Contains(logs.String(), "level=WARN") || !strings.Contains(logs.String(), "checks: write") {
		t.Fatalf("log = %q, want a warning naming checks: write", logs.String())
	}
}

// A summary past GitHub's limit is cut, and the check links to the sticky
// comment that holds the whole report.
func TestWebhook_PullRequest_LongSummaryLinksTheComment(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	var refs []string
	s := newServer(t, gh, describedAs(strings.Repeat("x", maxCheckSummary+1000), &refs))

	if rr := postWebhook(s, "pull_request", pullRequestEvent("opened", "main")); rr.Code != 200 {
		t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
	}
	writes := gh.checkWrites(t)
	summary := writes[len(writes)-1].Output.Summary
	if len(summary) > maxCheckSummary || !strings.HasSuffix(summary, "(https://github.com/o/r/pull/42#issuecomment-555).") {
		t.Fatalf("summary is %d bytes ending %q, want at most %d ending with the comment link",
			len(summary), summary[max(0, len(summary)-80):], maxCheckSummary)
	}
}

// checkRunEvent is a check_run delivery for the check name, on a head
// that the pull requests prs point at.
func checkRunEvent(action, name string, prs ...map[string]any) string {
	return marshalJSON(map[string]any{
		"action":       action,
		"repository":   map[string]any{"name": "r", "owner": map[string]any{"login": "o"}, "default_branch": "main"},
		"check_run":    map[string]any{"id": 77, "name": name, "head_sha": "rerunsha", "pull_requests": prs},
		"installation": map[string]any{"id": 1},
	})
}

// checkSuiteEvent is a check_suite delivery for the head the pull
// requests prs point at.
func checkSuiteEvent(action string, prs ...map[string]any) string {
	return marshalJSON(map[string]any{
		"action":      action,
		"repository":  map[string]any{"name": "r", "owner": map[string]any{"login": "o"}, "default_branch": "main"},
		"check_suite": map[string]any{"id": 88, "head_sha": "rerunsha", "pull_requests": prs},
	})
}

// pullInto is a pull request entry of a check payload, into base, exactly
// as GitHub's re-run data sends it: a number, the branches' refs and the
// head's repository by id and name only — no author, no head SHA and no
// full repository name, which is why a re-run looks the pull request up.
func pullInto(base string) map[string]any {
	return map[string]any{
		"id":     7,
		"number": 42,
		"head":   map[string]any{"ref": "feature", "repo": map[string]any{"id": 1, "name": "r"}},
		"base":   map[string]any{"ref": base, "repo": map[string]any{"id": 1, "name": "r"}},
	}
}

// Re-running the repo-settings check, alone or with the whole suite,
// looks the pull request up and reviews it again; any other check run
// event is ignored.
func TestWebhook_CheckRerequested(t *testing.T) {
	tests := []struct {
		name      string
		event     string
		payload   string
		baseRef   string
		wantRerun bool
		wantSkip  string
		lookups   int
	}{
		{name: "check run re-run", event: "check_run", payload: checkRunEvent("rerequested", "repo-settings", pullInto("main")), wantRerun: true},
		{name: "check suite re-run", event: "check_suite", payload: checkSuiteEvent("rerequested", pullInto("main")), wantRerun: true},
		{name: "another check", event: "check_run", payload: checkRunEvent("rerequested", "ci", pullInto("main")), wantSkip: "another check"},
		{name: "check run completed", event: "check_run", payload: checkRunEvent("completed", "repo-settings", pullInto("main")), wantSkip: "unhandled action"},
		{name: "check suite requested", event: "check_suite", payload: checkSuiteEvent("requested", pullInto("main")), wantSkip: "unhandled action"},
		{name: "head pushed to a fork", event: "check_run", payload: checkRunEvent("rerequested", "repo-settings"), wantSkip: "no pull request into the default branch"},
		{name: "pull request into another branch", event: "check_run", payload: checkRunEvent("rerequested", "repo-settings", pullInto("release")),
			baseRef: "release", wantSkip: "no pull request into the default branch", lookups: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			if tt.baseRef != "" {
				gh.baseRef = tt.baseRef
			}
			var refs []string
			s := newServer(t, gh, describedAs("from-head", &refs))

			rr := postWebhook(s, tt.event, tt.payload)
			if rr.Code != 200 {
				t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
			}
			if !tt.wantRerun {
				if !strings.Contains(rr.Body.String(), tt.wantSkip) || gh.count(http.MethodGet, "/repos/o/r/pulls/42") != tt.lookups {
					t.Fatalf("got %s and %d pull request lookups, want skipped %q with %d lookups",
						rr.Body.String(), gh.count(http.MethodGet, "/repos/o/r/pulls/42"), tt.wantSkip, tt.lookups)
				}
				return
			}
			if got := gh.count(http.MethodGet, "/repos/o/r/pulls/42"); got != 1 {
				t.Fatalf("pull request lookups = %d, want 1: the re-run data names no author and no full repository name", got)
			}
			if len(refs) != 1 || refs[0] != "rerunsha" {
				t.Fatalf("settings refs = %q, want a dry run of the re-run head", refs)
			}
			writes := gh.checkWrites(t)
			if len(writes) != 2 || writes[0].Method != http.MethodPost || writes[0].HeadSHA != "rerunsha" || writes[1].Conclusion != "neutral" {
				t.Fatalf("check run writes = %+v, want a new run at rerunsha completed neutral", writes)
			}
		})
	}
}

// recheckPayload is an @repo-settings recheck comment on pull request 42
// of a repository whose default branch is main.
func recheckPayload() string {
	return marshalJSON(map[string]any{
		"action":     "created",
		"repository": map[string]any{"name": "r", "owner": map[string]any{"login": "o"}, "default_branch": "main"},
		"issue":      map[string]any{"number": 42, "pull_request": map[string]any{"url": "x"}},
		"comment":    map[string]any{"body": "@repo-settings recheck", "user": map[string]any{"login": "alice", "type": "User"}},
	})
}

// recheck refreshes the check of a pull request into the default branch,
// and still dry-runs and comments whatever the pull request changes.
func TestWebhook_RecheckRefreshesTheCheck(t *testing.T) {
	tests := []struct {
		name       string
		baseRef    string
		files      []map[string]any
		wantChecks []string
	}{
		{name: "settings change", baseRef: "main", files: []map[string]any{settingsFile}, wantChecks: []string{"", "neutral"}},
		{name: "no settings change", baseRef: "main", files: []map[string]any{{"filename": "README.md"}}, wantChecks: []string{"success"}},
		{name: "into another branch", baseRef: "release", files: []map[string]any{settingsFile}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			gh.baseRef, gh.files = tt.baseRef, tt.files
			var refs []string
			s := newServer(t, gh, describedAs("from-head", &refs))

			if rr := postWebhook(s, "issue_comment", recheckPayload()); rr.Code != 200 {
				t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
			}
			if len(refs) != 1 || refs[0] != "headsha" || len(gh.postedBodies()) != 1 {
				t.Fatalf("settings refs = %q, comments = %d, want one dry run of headsha and its comment", refs, len(gh.postedBodies()))
			}
			var got []string
			for _, w := range gh.checkWrites(t) {
				got = append(got, w.Conclusion)
			}
			if strings.Join(got, ",") != strings.Join(tt.wantChecks, ",") {
				t.Fatalf("check run conclusions = %q, want %q", got, tt.wantChecks)
			}
		})
	}
}

func TestCutSummary(t *testing.T) {
	const url = "https://github.com/o/r/pull/42#issuecomment-1"
	tests := []struct {
		name     string
		summary  string
		url      string
		wantLink bool
	}{
		{name: "short summary", summary: "## verdict"},
		{name: "long summary", summary: strings.Repeat("a", maxCheckSummary+1), url: url, wantLink: true},
		{name: "long summary of two-byte characters", summary: strings.Repeat("é", maxCheckSummary), url: url, wantLink: true},
		{name: "long summary with no comment", summary: strings.Repeat("a", maxCheckSummary*2)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cutSummary(tt.summary, tt.url, catalog.English)
			if len(tt.summary) <= maxCheckSummary {
				if got != tt.summary {
					t.Fatalf("got %q, want the summary unchanged", got)
				}
				return
			}
			if len(got) > maxCheckSummary || !utf8.ValidString(got) {
				t.Fatalf("got %d bytes, valid UTF-8 %v, want at most %d valid bytes", len(got), utf8.ValidString(got), maxCheckSummary)
			}
			if !strings.Contains(got, "size limit") || strings.Contains(got, url) != tt.wantLink {
				t.Fatalf("got ending %q, want the cut note with link %v", got[len(got)-120:], tt.wantLink)
			}
		})
	}
}
