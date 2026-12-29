package server

import (
	"encoding/json"
	"errors"
	"flag"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Depthmark/repositories-settings/internal/applier"
	"github.com/Depthmark/repositories-settings/internal/catalog"
	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/diff"
	"github.com/Depthmark/repositories-settings/internal/ghclient"
	"github.com/Depthmark/repositories-settings/internal/logger"
	"github.com/Depthmark/repositories-settings/internal/reconciler"
)

// update rewrites the golden files instead of comparing against them:
// go test ./internal/server/ -run TestComments_MatchGoldenFiles -update
var update = flag.Bool("update", false, "rewrite the golden files under testdata/comments")

// goldenReports are the reports behind the dry-run comments, one per
// verdict, built so every section of the formatter renders at least once.
var goldenReports = map[string]*reconciler.Report{
	"dry-run-changes": {
		DryRun: true,
		Diffs: []diff.Diff{
			{Resource: "teams.platform", Action: diff.Create, Changes: []diff.FieldChange{
				{Path: "slug", To: "platform"},
				{Path: "permission", To: "push"},
			}},
			{Resource: "repository", Action: diff.Update, Changes: []diff.FieldChange{
				{Path: "description", From: "old", To: "Settings for <team>"},
			}},
			{Resource: "rulesets.legacy", Action: diff.Delete, Changes: []diff.FieldChange{
				{Path: "enforcement", From: "active"},
			}},
			{Resource: "autolinks.JIRA-", Action: diff.Noop},
		},
		Applied: []applier.Result{
			{Resource: "secrets", Action: applier.Skipped, Success: true, Error: "disabled by DISABLED_RESOURCES"},
		},
		Violations: []config.PolicyViolation{
			{Field: "repository.visibility", OrgPolicy: "locked", Message: "the org will lock visibility on 2027-01-01", Severity: config.SevWarning},
		},
	},
	"dry-run-no-changes": {DryRun: true},
	"dry-run-blocked": {
		DryRun: true,
		Diffs: []diff.Diff{
			{Resource: "branches.main", Action: diff.Update, Changes: []diff.FieldChange{
				{Path: "required_status_checks.strict", From: false, To: true},
			}},
		},
		Applied: []applier.Result{
			{Resource: "branches.main", Action: applier.Updated, Error: "PUT /repos/o/r/branches/main/protection: 403 Resource not accessible by integration | missing administration"},
		},
	},
	"dry-run-refused": {
		DryRun:  true,
		Blocked: true,
		Violations: []config.PolicyViolation{
			{Field: "repository.visibility", OrgPolicy: "locked", Message: "visibility is locked to private by the org", Severity: config.SevError},
			{Field: "repository.has_wiki", OrgPolicy: "allowed_values", Message: "has_wiki must be false", Severity: config.SevWarning},
		},
	},
	"applied-changes": {
		Diffs: []diff.Diff{
			{Resource: "repository", Action: diff.Update, Changes: []diff.FieldChange{
				{Path: "has_issues", From: false, To: true},
			}},
		},
		Applied: []applier.Result{{Resource: "repository", Action: applier.Updated, Success: true}},
	},
}

// goldenComments renders every comment body the bot posts, in lang.
func goldenComments(lang catalog.Language) map[string]string {
	out := map[string]string{}
	for name, rep := range goldenReports {
		out[name] = formatDryRunComment(rep, lang)
	}
	out["apply"] = formatApplyReport(&reconciler.Report{Applied: []applier.Result{
		{Resource: "repository", Action: applier.Updated, Success: true},
		{Resource: "teams.platform", Action: applier.Created, Error: "POST /orgs/o/teams: 422 Validation Failed"},
	}}, lang)
	out["apply-nothing"] = formatApplyReport(&reconciler.Report{}, lang)
	out["config-error"] = formatConfigErrors(errors.Join(
		goldenConfigError("repo.yml", "_version: 1\nrepository:\n  has_wiki: yes\n  visibility: secret\n  has_issue: true\n"),
		goldenConfigError("teams.yml", "_version: 1\nteams:\n  - slug: platform\n    permission: push\n  - slug: platform\n  - slug: ci\n    permission: \"`@octocat` owner\"\n"),
		errors.New("reading .github/settings/variables.yml: 404 Not Found"),
	), lang)
	out["refusal-permission-too-low"] = formatPermissionTooLow("octocat", "triage", lang)
	out["refusal-permission-unchecked"] = formatPermissionUnchecked("octocat", lang)
	out["help"] = HelpMarkdown("repo-settings", lang)
	return out
}

// goldenConfigError is what the loader reports for one real file, so the
// golden comment shows the engine's own issues, not hand-written ones.
func goldenConfigError(name, content string) error {
	_, err := config.LoadFromMap(map[string][]byte{name: []byte(content)})
	if err == nil {
		panic(name + " must not load")
	}
	return err
}

// TestFormatApplyReport_FencesAttackerValues pins that the apply report
// fences a resource name and an error that carry backticks or newlines.
func TestFormatApplyReport_FencesAttackerValues(t *testing.T) {
	out := formatApplyReport(&reconciler.Report{Applied: []applier.Result{
		{Resource: "teams.`x`", Action: applier.Created, Error: "bad `value`\nsecond line"},
	}}, catalog.English)
	for _, want := range []string{
		config.Fence("teams.`x`"),
		config.Fence("bad `value` second line"),
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "  - `teams.`x`: ") {
		t.Fatalf("single-fence breakout survived:\n%s", out)
	}
}

// TestComments_MatchGoldenFiles pins every PR comment body in every
// language byte for byte, so a wording change shows in review as a diff of
// what readers will see. The English files are the comments as they were
// before the catalog.
func TestComments_MatchGoldenFiles(t *testing.T) {
	for _, lang := range []catalog.Language{catalog.English, catalog.French} {
		for name, got := range goldenComments(lang) {
			t.Run(name+"."+string(lang), func(t *testing.T) {
				matchGoldenFile(t, filepath.Join("testdata", "comments", name+"."+string(lang)+".md"), got)
			})
		}
	}
}

// TestComments_NoFormattingErrors fails when a comment carries a fmt error
// such as %!d(MISSING): an entry and its call site disagree on arguments.
func TestComments_NoFormattingErrors(t *testing.T) {
	for _, lang := range []catalog.Language{catalog.English, catalog.French} {
		for name, got := range goldenComments(lang) {
			if strings.Contains(got, "%!") {
				t.Errorf("%s.%s carries a formatting error:\n%s", name, lang, got)
			}
		}
	}
}

func matchGoldenFile(t *testing.T, path, got string) {
	t.Helper()
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v (run with -update to create it)", path, err)
	}
	if got != string(want) {
		t.Errorf("%s differs\ngot:\n%s\nwant:\n%s", path, got, want)
	}
}

// With DEFAULT_LANGUAGE=fr, the comments the bot posts reach GitHub in
// French and keep the sticky marker, so the next run still finds and
// replaces them.
func TestComments_PostedInTheDefaultLanguage(t *testing.T) {
	tests := []struct {
		name    string
		comment string
		want    string
	}{
		{name: "help", comment: "@repo-settings help", want: catalog.French.Text(catalog.HelpTitle, "repo-settings")},
		{name: "recheck", comment: "@repo-settings recheck", want: catalog.French.Text(catalog.VerdictReady, 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			var refs []string
			rl := ghclient.NewRateLimiter(logger.Discard(), ghclient.Options{Concurrency: 4})
			t.Cleanup(rl.Stop)
			s := New(":0", Deps{
				Logger:          logger.Discard(),
				Client:          ghclient.New(ghclient.Config{APIURL: gh.srv.URL, Limiter: rl, HTTPClient: gh.srv.Client(), Logger: logger.Discard()}),
				Reconciler:      reconciler.New(logger.Discard()),
				WebhookVerifier: testVerifier(t),
				AppSlug:         "repo-settings",
				Settings:        settingsByRef(&refs),
				Language:        catalog.French,
			})
			if rr := postWebhook(s, "issue_comment", buildPayload(tt.comment, "NONE")); rr.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
			}
			bodies := gh.postedBodies()
			if len(bodies) != 1 {
				t.Fatalf("comments posted = %d, want 1", len(bodies))
			}
			var posted struct {
				Body string `json:"body"`
			}
			if err := json.Unmarshal([]byte(bodies[0]), &posted); err != nil {
				t.Fatalf("decoding %q: %v", bodies[0], err)
			}
			if !strings.HasPrefix(posted.Body, stickyMarker+"\n") {
				t.Errorf("comment does not start with the sticky marker: %q", posted.Body)
			}
			if !strings.Contains(posted.Body, tt.want) {
				t.Errorf("comment does not say %q in French:\n%s", tt.want, posted.Body)
			}
		})
	}
}
