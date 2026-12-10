package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/ghclient"
	"github.com/Depthmark/repositories-settings/internal/logger"
	"github.com/Depthmark/repositories-settings/internal/reconciler"
)

// ghStub is a flexible fake GitHub server: every recorded request
// goes into reqs and the test asserts on those. Set the fields before
// the first webhook to shape its answers.
type ghStub struct {
	reqs []recordedReq
	srv  *httptest.Server

	// headSHA is the head of pull request 42; a non-zero pullStatus
	// fails its lookup with that status instead.
	headSHA    string
	pullStatus int
}

type recordedReq struct {
	Method, Path string
	Body         string
}

func newGHStub(t *testing.T) *ghStub {
	t.Helper()
	g := &ghStub{headSHA: "headsha"}
	g.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		g.reqs = append(g.reqs, recordedReq{Method: r.Method, Path: r.URL.Path, Body: string(body)})
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/repos/o/r":
			_ = json.NewEncoder(w).Encode(map[string]any{"description": "live", "topics": []string{}})
		case r.Method == http.MethodPatch && r.URL.Path == "/repos/o/r":
			_ = json.NewEncoder(w).Encode(map[string]any{})
		case r.Method == http.MethodGet && r.URL.Path == "/repos/o/r/pulls/42":
			if g.pullStatus != 0 {
				http.Error(w, `{"message":"lookup failed"}`, g.pullStatus)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"number": 42, "head": map[string]any{"sha": g.headSHA}})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/comments") &&
			strings.Contains(r.URL.Path, "/issues/"):
			_ = json.NewEncoder(w).Encode([]map[string]any{})
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/comments"):
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 555, "body": "ok"})
		case r.Method == http.MethodPatch && strings.Contains(r.URL.Path, "/comments/"):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{}"))
		default:
			http.NotFound(w, r)
		}
	}))
	return g
}

func (g *ghStub) close()                  { g.srv.Close() }
func (g *ghStub) requests() []recordedReq { return append([]recordedReq(nil), g.reqs...) }
func (g *ghStub) count(method, path string) int {
	n := 0
	for _, r := range g.reqs {
		if r.Method == method && r.Path == path {
			n++
		}
	}
	return n
}

func newServer(t *testing.T, gh *ghStub, settings func(context.Context, config.Repo, string) (*config.Resolution, error)) *Server {
	t.Helper()
	return newServerWithLogger(t, gh, settings, logger.Discard())
}

func newServerWithLogger(t *testing.T, gh *ghStub, settings func(context.Context, config.Repo, string) (*config.Resolution, error), log *slog.Logger) *Server {
	t.Helper()
	rl := ghclient.NewRateLimiter(logger.Discard(), ghclient.Options{Concurrency: 4})
	t.Cleanup(rl.Stop)
	cl := ghclient.New(ghclient.Config{
		APIURL: gh.srv.URL, Limiter: rl, HTTPClient: gh.srv.Client(), Logger: logger.Discard(),
	})
	return New(":0", Deps{
		Logger:          log,
		Client:          cl,
		Reconciler:      reconciler.New(logger.Discard()),
		WebhookVerifier: testVerifier(t),
		AppSlug:         "repo-settings",
		Settings:        settings,
	})
}

func postWebhook(s *Server, event, payload string) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	s.httpSrv.Handler.ServeHTTP(rr, newWebhookRequest(event, payload, testWebhookSecret))
	return rr
}

// settingsByRef serves a different repository description at the PR
// head than on the default branch, so a test can tell from the sticky
// comment which ref was planned. It records every ref it was asked for.
func settingsByRef(refs *[]string) func(context.Context, config.Repo, string) (*config.Resolution, error) {
	return func(_ context.Context, _ config.Repo, ref string) (*config.Resolution, error) {
		*refs = append(*refs, ref)
		desc := "from-main"
		if ref == "headsha" {
			desc = "from-head"
		}
		return config.RepoOnly(&config.Settings{Repo: &config.RepoConfig{Description: config.Ptr(desc)}}), nil
	}
}

// postedBodies returns the bodies of every comment the bot created.
func (g *ghStub) postedBodies() []string {
	var out []string
	for _, r := range g.reqs {
		if r.Method == http.MethodPost && strings.HasSuffix(r.Path, "/comments") {
			out = append(out, r.Body)
		}
	}
	return out
}

// recheck plans the pull request's head, not the default branch: the
// sticky comment must carry the change the pull request proposes.
func TestWebhook_IssueComment_RecheckDryRunsPRHead(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	var refs []string
	s := newServer(t, gh, settingsByRef(&refs))

	rr := postWebhook(s, "issue_comment",
		buildPayload("@repo-settings recheck", "NONE"))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
	}
	if got := gh.count(http.MethodGet, "/repos/o/r/pulls/42"); got != 1 {
		t.Fatalf("pull request lookups = %d, want 1", got)
	}
	if len(refs) != 1 || refs[0] != "headsha" {
		t.Fatalf("settings refs = %q, want [headsha]", refs)
	}
	bodies := gh.postedBodies()
	if len(bodies) != 1 {
		t.Fatalf("sticky comments posted = %d, want 1", len(bodies))
	}
	if !strings.Contains(bodies[0], "from-head") || strings.Contains(bodies[0], "from-main") {
		t.Fatalf("sticky comment does not plan the PR head: %s", bodies[0])
	}
}

// A recheck whose pull request cannot be read stops before loading any
// settings: falling back to the default branch is the bug this replaces.
func TestWebhook_IssueComment_RecheckFailsWhenPRLookupFails(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	gh.pullStatus = http.StatusNotFound
	var refs []string
	s := newServer(t, gh, settingsByRef(&refs))

	rr := postWebhook(s, "issue_comment", buildPayload("@repo-settings recheck", "NONE"))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rr.Code, rr.Body.String())
	}
	if len(refs) != 0 {
		t.Fatalf("settings loaded at %q, want no load", refs)
	}
	bodies := gh.postedBodies()
	if len(bodies) != 1 || !strings.Contains(bodies[0], "loading the pull request failed") {
		t.Fatalf("comments = %q, want one naming the failed lookup", bodies)
	}
}

// apply is gone (ADR 0005): a comment that still asks for it, on an open
// or a merged pull request, by an owner or anyone else, reads no settings,
// looks up no permission and writes nothing but the help reply, which says
// that settings apply on merge.
func TestWebhook_IssueComment_ApplyIsGone(t *testing.T) {
	open := map[string]any{"url": "x"}
	merged := map[string]any{"url": "x", "merged_at": "2026-12-09T10:00:00Z"}
	tests := []struct {
		name        string
		body        string
		association string
		pullRequest map[string]any
	}{
		{name: "mention on an open pull request", body: "@repo-settings apply", association: "OWNER", pullRequest: open},
		{name: "slash form on an open pull request", body: "/repo-settings apply", association: "MEMBER", pullRequest: open},
		{name: "mention on a merged pull request", body: "@repo-settings apply", association: "OWNER", pullRequest: merged},
		{name: "from a stranger", body: "@repo-settings apply", association: "NONE", pullRequest: open},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			var refs []string
			s := newServer(t, gh, settingsByRef(&refs))

			rr := postWebhook(s, "issue_comment", marshalJSON(map[string]any{
				"action":     "created",
				"repository": map[string]any{"name": "r", "owner": map[string]any{"login": "o"}},
				"issue":      map[string]any{"number": 42, "pull_request": tt.pullRequest},
				"comment": map[string]any{
					"body":               tt.body,
					"author_association": tt.association,
					"user":               map[string]any{"login": "alice", "type": "User"},
				},
			}))
			if rr.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
			}
			if len(refs) != 0 {
				t.Fatalf("settings loaded at %q, want no load", refs)
			}
			for _, r := range gh.requests() {
				if !strings.HasPrefix(r.Path, "/repos/o/r/issues/") {
					t.Errorf("request %s %s, want only the help comment's calls", r.Method, r.Path)
				}
			}
			bodies := gh.postedBodies()
			if len(bodies) != 1 {
				t.Fatalf("comments posted = %d, want 1", len(bodies))
			}
			if want := "**repo-settings** commands:"; !strings.Contains(bodies[0], want) {
				t.Fatalf("comment %q is not the help reply", bodies[0])
			}
			if !strings.Contains(rr.Body.String(), `"command":"help"`) {
				t.Fatalf("response %s does not name the help command", rr.Body.String())
			}
		})
	}
}

// Bot-authored comments are skipped to break feedback loops.
func TestWebhook_IssueComment_IgnoresBotAuthor(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	settings := func(_ context.Context, _ config.Repo, _ string) (*config.Resolution, error) {
		return config.RepoOnly(nil), nil
	}
	s := newServer(t, gh, settings)

	payload := `{
      "action":"created",
      "repository":{"name":"r","owner":{"login":"o"}},
      "issue":{"number":42,"pull_request":{"url":"x"}},
      "comment":{"body":"@repo-settings recheck","author_association":"NONE","user":{"login":"repo-settings[bot]","type":"Bot"}}
    }`
	rr := postWebhook(s, "issue_comment", payload)
	if rr.Code != 200 {
		t.Fatalf("status %d body %s", rr.Code, rr.Body.String())
	}
	for _, r := range gh.requests() {
		if strings.Contains(r.Path, "/issues/") {
			t.Fatalf("bot comment must not trigger any GitHub call, saw %v", r)
		}
	}
}

// Configuration errors from the loader are surfaced as a sticky comment
// (and the HTTP response is still 200 with the error in the body).
func TestWebhook_PullRequest_ConfigErrorPostsComment(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	settings := func(_ context.Context, _ config.Repo, _ string) (*config.Resolution, error) {
		return nil, &config.ValidationError{File: "teams.yml", Issues: []string{"missing required field 'slug'"}}
	}
	s := newServer(t, gh, settings)

	payload := `{
      "action":"opened",
      "number":7,
      "repository":{"name":"r","owner":{"login":"o"}},
      "pull_request":{"number":7,"head":{"ref":"feature","sha":"deadbeef"}}
    }`
	rr := postWebhook(s, "pull_request", payload)
	if rr.Code != 200 {
		t.Fatalf("status %d body %s", rr.Code, rr.Body.String())
	}
	if got := gh.count(http.MethodPost, "/repos/o/r/issues/7/comments"); got != 1 {
		t.Fatalf("expected 1 POST with config errors, got %d (reqs=%v)", got, gh.requests())
	}
	// Body should mention the offending file so the contributor knows
	// where to look.
	var sawTeamsYml bool
	for _, r := range gh.requests() {
		if r.Method == http.MethodPost && strings.Contains(r.Body, "teams.yml") {
			sawTeamsYml = true
		}
	}
	if !sawTeamsYml {
		t.Fatal("config-error comment didn't mention the bad file")
	}
}

// Help text fires when the bot is mentioned with no recognised verb.
func TestWebhook_IssueComment_HelpOnBareMention(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	settings := func(_ context.Context, _ config.Repo, _ string) (*config.Resolution, error) {
		return config.RepoOnly(nil), nil
	}
	s := newServer(t, gh, settings)
	// Trigger on its own line with no verb → help. Casual mentions
	// embedded in prose are intentionally ignored, so the trigger must
	// be at the start of a line.
	rr := postWebhook(s, "issue_comment", buildPayload("@repo-settings", "MEMBER"))
	if rr.Code != 200 {
		t.Fatalf("status %d body %s", rr.Code, rr.Body.String())
	}
	// Help still posts a comment even though no command ran.
	if got := gh.count(http.MethodPost, "/repos/o/r/issues/42/comments"); got != 1 {
		t.Fatalf("expected 1 POST help, got %d", got)
	}
}

// Sanity: ParseComment / IsConfigError are wired through the
// flattenErrors helper for joined errors.
func TestIsConfigError_HandlesJoinedErrors(t *testing.T) {
	leaf := &config.ValidationError{File: "x.yml", Issues: []string{"oops"}}
	wrapped := errors.Join(errors.New("preamble"), leaf)
	if !isConfigError(wrapped) {
		t.Fatal("expected joined ValidationError to be detected")
	}
	if isConfigError(errors.New("plain")) {
		t.Fatal("plain error should not be a config error")
	}
}

// buildPayload composes a minimal issue_comment payload with a
// configurable comment body and author_association.
func buildPayload(body, association string) string {
	return marshalJSON(map[string]any{
		"action":     "created",
		"repository": map[string]any{"name": "r", "owner": map[string]any{"login": "o"}},
		"issue":      map[string]any{"number": 42, "pull_request": map[string]any{"url": "x"}},
		"comment": map[string]any{
			"body":               body,
			"author_association": association,
			"user":               map[string]any{"login": "alice", "type": "User"},
		},
	})
}

func marshalJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}
