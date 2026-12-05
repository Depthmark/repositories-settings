package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/ghclient"
	"github.com/Depthmark/repositories-settings/internal/logger"
	"github.com/Depthmark/repositories-settings/internal/metrics"
	"github.com/Depthmark/repositories-settings/internal/reconciler"
	"github.com/prometheus/client_golang/prometheus"
)

// fakeTimers stands in for time.AfterFunc: it records each scheduled
// check, and the test fires them when it chooses.
type fakeTimers struct {
	mu      sync.Mutex
	delays  []time.Duration
	fns     []func()
	stopped int
}

func (f *fakeTimers) after(d time.Duration, fn func()) func() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delays = append(f.delays, d)
	f.fns = append(f.fns, fn)
	return func() bool {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.stopped++
		return true
	}
}

func (f *fakeTimers) fireAll() {
	f.mu.Lock()
	fns := f.fns
	f.fns = nil
	f.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

func (f *fakeTimers) scheduled() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.delays)
}

// driftServer serves /webhook against gh, logs to logs, and schedules
// drift checks on the returned fake timers.
func driftServer(t *testing.T, gh *ghStub, logs *bytes.Buffer, settings func(context.Context, config.Repo, string) (*config.Resolution, error)) (*Server, *fakeTimers) {
	t.Helper()
	rl := ghclient.NewRateLimiter(logger.Discard(), ghclient.Options{Concurrency: 4})
	t.Cleanup(rl.Stop)
	s := New(":0", Deps{
		Logger:          slog.New(slog.NewTextHandler(logs, nil)),
		Client:          ghclient.New(ghclient.Config{APIURL: gh.srv.URL, Limiter: rl, HTTPClient: gh.srv.Client(), Logger: logger.Discard()}),
		Reconciler:      reconciler.New(logger.Discard()),
		WebhookVerifier: testVerifier(t),
		AppSlug:         "repo-settings",
		Settings:        settings,
	})
	timers := &fakeTimers{}
	s.drift.after = timers.after
	return s, timers
}

// settingsEvent is a settings event payload from sender, about
// repository o/r unless withRepository is false.
func settingsEvent(action, login, senderType string, withRepository bool) string {
	payload := map[string]any{"sender": map[string]any{"login": login, "type": senderType}}
	if action != "" {
		payload["action"] = action
	}
	if withRepository {
		payload["repository"] = map[string]any{"owner": map[string]any{"login": "o"}, "name": "r"}
	}
	b, _ := json.Marshal(payload)
	return string(b)
}

func postSettingsEvent(t *testing.T, s *Server, event, payload string) string {
	t.Helper()
	rr := postWebhook(s, event, payload)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rr.Code, rr.Body.String())
	}
	var body struct {
		Drift string `json:"drift"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("decoding %q: %v", rr.Body.String(), err)
	}
	return body.Drift
}

// metricValue reads one series of c as the exposition format prints it,
// such as `repo_settings_drift_detected_total{resource="branches"}`.
func metricValue(t *testing.T, c prometheus.Collector, series string) float64 {
	t.Helper()
	registry := prometheus.NewRegistry()
	registry.MustRegister(c)
	rr := httptest.NewRecorder()
	metrics.Handler(registry).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	for _, line := range strings.Split(rr.Body.String(), "\n") {
		if value, ok := strings.CutPrefix(line, series+" "); ok {
			v, err := strconv.ParseFloat(value, 64)
			if err != nil {
				t.Fatalf("parsing %q: %v", line, err)
			}
			return v
		}
	}
	return 0
}

func eventsSeries(event, result string) string {
	return `repo_settings_drift_events_total{event="` + event + `",result="` + result + `"}`
}

// managed declares a description and a protected main branch, so a check
// has something to compare in both resources.
func managed(description string) func(context.Context, config.Repo, string) (*config.Resolution, error) {
	return func(context.Context, config.Repo, string) (*config.Resolution, error) {
		return config.RepoOnly(&config.Settings{
			Repo: &config.RepoConfig{Description: config.Ptr(description)},
			Branches: &config.BranchesConfig{Branches: []config.BranchProtection{
				{Pattern: "main", EnforceAdmins: config.Ptr(true)},
			}},
		}), nil
	}
}

func onlyGets(t *testing.T, gh *ghStub) {
	t.Helper()
	for _, r := range gh.requests() {
		if r.Method != http.MethodGet {
			t.Errorf("a drift check sent %s %s: drift is reported, never written", r.Method, r.Path)
		}
	}
}

// A person's change to branch protection dry-runs only the branches,
// logs who changed what, counts it, and writes nothing.
func TestDrift_UserChangeIsReportedForItsResourceOnly(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	var logs bytes.Buffer
	s, timers := driftServer(t, gh, &logs, managed("from-main"))
	detected := metricValue(t, metrics.DriftDetectedTotal, `repo_settings_drift_detected_total{resource="branches"}`)
	checked := metricValue(t, metrics.DriftEventsTotal, eventsSeries("branch_protection_rule", "checked"))

	if got := postSettingsEvent(t, s, "branch_protection_rule", settingsEvent("edited", "octocat", "User", true)); got != "scheduled" {
		t.Fatalf("drift = %q, want scheduled", got)
	}
	if len(gh.requests()) != 0 {
		t.Fatalf("the delivery read GitHub before the quiet period: %v", gh.requests())
	}
	if timers.delays[0] != driftQuietPeriod {
		t.Fatalf("check scheduled after %v, want %v", timers.delays[0], driftQuietPeriod)
	}
	timers.fireAll()

	onlyGets(t, gh)
	for _, r := range gh.requests() {
		if r.Path == "/repos/o/r" {
			t.Errorf("the check read the repository resource, which the event did not touch")
		}
	}
	for _, want := range []string{`msg="settings drift"`, "repo=o/r", "event=branch_protection_rule", "sender=octocat", "branches"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("the log does not say %q:\n%s", want, logs.String())
		}
	}
	if got := metricValue(t, metrics.DriftDetectedTotal, `repo_settings_drift_detected_total{resource="branches"}`); got != detected+1 {
		t.Errorf("drift detected for branches = %v, want %v", got, detected+1)
	}
	if got := metricValue(t, metrics.DriftEventsTotal, eventsSeries("branch_protection_rule", "checked")); got != checked+1 {
		t.Errorf("checked events = %v, want %v", got, checked+1)
	}
}

// Only repo-settings' own changes are left out; any other bot, and any
// person, can drift a setting.
func TestDrift_OnlyRepoSettingsOwnChangesAreLeftOut(t *testing.T) {
	tests := []struct {
		name, login, senderType, want string
	}{
		{name: "repo-settings itself", login: "repo-settings[bot]", senderType: "Bot", want: "own_change"},
		{name: "another App", login: "terraform-app[bot]", senderType: "Bot", want: "scheduled"},
		{name: "a workflow", login: "github-actions[bot]", senderType: "Bot", want: "scheduled"},
		{name: "a person", login: "octocat", senderType: "User", want: "scheduled"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			var logs bytes.Buffer
			s, timers := driftServer(t, gh, &logs, managed("from-main"))
			if got := postSettingsEvent(t, s, "repository", settingsEvent("edited", tt.login, tt.senderType, true)); got != tt.want {
				t.Fatalf("drift = %q, want %q", got, tt.want)
			}
			if want := map[bool]int{true: 1, false: 0}[tt.want == "scheduled"]; timers.scheduled() != want {
				t.Fatalf("checks scheduled = %d, want %d", timers.scheduled(), want)
			}
			if len(gh.requests()) != 0 {
				t.Fatalf("the delivery read GitHub: %v", gh.requests())
			}
		})
	}
}

// Five events for one repository and resource within the quiet period
// start one check, and once it ran the next event schedules another.
func TestDrift_BurstStartsOneCheck(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	var logs bytes.Buffer
	s, timers := driftServer(t, gh, &logs, managed("from-main"))
	coalesced := metricValue(t, metrics.DriftEventsTotal, eventsSeries("repository", "coalesced"))

	for i := range 5 {
		want := map[bool]string{true: "scheduled", false: "coalesced"}[i == 0]
		if got := postSettingsEvent(t, s, "repository", settingsEvent("edited", "octocat", "User", true)); got != want {
			t.Fatalf("event %d: drift = %q, want %q", i+1, got, want)
		}
	}
	if timers.scheduled() != 1 {
		t.Fatalf("checks scheduled = %d, want 1", timers.scheduled())
	}
	if got := metricValue(t, metrics.DriftEventsTotal, eventsSeries("repository", "coalesced")); got != coalesced+4 {
		t.Errorf("coalesced events = %v, want %v", got, coalesced+4)
	}
	timers.fireAll()
	if got := postSettingsEvent(t, s, "repository", settingsEvent("edited", "octocat", "User", true)); got != "scheduled" {
		t.Fatalf("after the check, drift = %q, want scheduled", got)
	}
}

// A check whose settings do not declare the resource, or load nothing,
// reads no live state.
func TestDrift_CheckThatCannotDriftReadsNoLiveState(t *testing.T) {
	tests := []struct {
		name     string
		settings func(context.Context, config.Repo, string) (*config.Resolution, error)
		event    string
		action   string
		want     string
	}{
		{name: "unmanaged resource", settings: managed("from-main"), event: "deploy_key", action: "created", want: "unmanaged"},
		{name: "settings do not load", settings: func(context.Context, config.Repo, string) (*config.Resolution, error) {
			return nil, errors.New("settings store unavailable")
		}, event: "deploy_key", action: "created", want: "failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			var logs bytes.Buffer
			s, timers := driftServer(t, gh, &logs, tt.settings)
			before := metricValue(t, metrics.DriftEventsTotal, eventsSeries(tt.event, tt.want))
			postSettingsEvent(t, s, tt.event, settingsEvent(tt.action, "octocat", "User", true))
			timers.fireAll()
			if len(gh.requests()) != 0 {
				t.Fatalf("the check read live state: %v", gh.requests())
			}
			if got := metricValue(t, metrics.DriftEventsTotal, eventsSeries(tt.event, tt.want)); got != before+1 {
				t.Errorf("%s events = %v, want %v", tt.want, got, before+1)
			}
		})
	}
}

// Live settings that match the YAML are checked and not reported.
func TestDrift_MatchingSettingsAreNotReported(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	var logs bytes.Buffer
	// The stub's live description is "live".
	s, timers := driftServer(t, gh, &logs, managed("live"))
	postSettingsEvent(t, s, "repository", settingsEvent("edited", "octocat", "User", true))
	timers.fireAll()
	onlyGets(t, gh)
	if strings.Contains(logs.String(), "settings drift") {
		t.Fatalf("matching settings were reported as drift:\n%s", logs.String())
	}
}

// Events that change no setting the service manages are counted and
// left alone.
func TestDrift_EventsThatChangeNoManagedSetting(t *testing.T) {
	tests := []struct {
		name, event, action string
		withRepository      bool
		want                string
	}{
		{name: "archived repository", event: "repository", action: "archived", withRepository: true, want: "ignored"},
		{name: "team created in the org", event: "team", action: "created", withRepository: true, want: "ignored"},
		{name: "team event naming no repository", event: "team", action: "added_to_repository", want: "no_repository"},
		{name: "security change with no action", event: "security_and_analysis", withRepository: true, want: "scheduled"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gh := newGHStub(t)
			defer gh.close()
			var logs bytes.Buffer
			s, _ := driftServer(t, gh, &logs, managed("from-main"))
			if got := postSettingsEvent(t, s, tt.event, settingsEvent(tt.action, "octocat", "User", tt.withRepository)); got != tt.want {
				t.Fatalf("drift = %q, want %q", got, tt.want)
			}
		})
	}
}

// Shutdown drops the pending checks, counts them, and schedules no more.
func TestDrift_StopDropsPendingChecks(t *testing.T) {
	gh := newGHStub(t)
	defer gh.close()
	var logs bytes.Buffer
	s, timers := driftServer(t, gh, &logs, managed("from-main"))
	dropped := metricValue(t, metrics.DriftEventsTotal, eventsSeries("member", "dropped"))

	postSettingsEvent(t, s, "member", settingsEvent("added", "octocat", "User", true))
	s.drift.stop()
	if timers.stopped != 1 {
		t.Fatalf("timers cancelled = %d, want 1", timers.stopped)
	}
	timers.fireAll()
	if len(gh.requests()) != 0 {
		t.Fatalf("a dropped check read GitHub: %v", gh.requests())
	}
	if got := postSettingsEvent(t, s, "member", settingsEvent("added", "octocat", "User", true)); got != "dropped" {
		t.Fatalf("after stop, drift = %q, want dropped", got)
	}
	if got := metricValue(t, metrics.DriftEventsTotal, eventsSeries("member", "dropped")); got != dropped+2 {
		t.Errorf("dropped events = %v, want %v", got, dropped+2)
	}
	if !strings.Contains(logs.String(), "drift check dropped at shutdown") {
		t.Errorf("the log does not name the dropped check:\n%s", logs.String())
	}
}
