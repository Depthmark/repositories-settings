package server

import (
	"context"
	"log/slog"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Depthmark/repositories-settings/internal/config"
	"github.com/Depthmark/repositories-settings/internal/diff"
	"github.com/Depthmark/repositories-settings/internal/metrics"
)

// driftQuietPeriod is how long the drift watch waits after the first
// settings event for a repository and resource before it checks. A person
// editing branch protection sends one event per save; one dry run after
// the burst reads the final state once.
const driftQuietPeriod = 30 * time.Second

// driftResources maps each settings event GitHub sends to the resources
// its change can touch, as the keys config.Filter keeps. An event missing
// from the map is not a settings change.
var driftResources = map[string][]string{
	"branch_protection_rule": {"branches"},
	"repository_ruleset":     {"rulesets"},
	"member":                 {"collaborators"},
	"team_add":               {"teams"},
	"team":                   {"teams"},
	"deploy_key":             {"deployKeys"},
	"custom_property_values": {"customProperties"},
	"security_and_analysis":  {"security"},
	"repository":             {"repo", "topics"},
}

// driftActions narrows an event to the actions that change a managed
// setting. An event without an entry counts every action: the others
// either have one action or none, as security_and_analysis does.
var driftActions = map[string]map[string]bool{
	// edited changes topics, the default branch, the description or the
	// homepage; privatized and publicized change visibility.
	"repository": {"edited": true, "privatized": true, "publicized": true},
	// created and deleted concern the organization, not a repository.
	"team": {"added_to_repository": true, "removed_from_repository": true, "edited": true},
}

// The results a settings event gets, the result label of
// repo_settings_drift_events_total.
const (
	driftChecked       = "checked"
	driftOwnChange     = "own_change"
	driftCoalesced     = "coalesced"
	driftUnmanaged     = "unmanaged"
	driftIgnored       = "ignored"
	driftNoRepository  = "no_repository"
	driftPolicyBlocked = "policy_blocked"
	driftFailed        = "failed"
	driftDropped       = "dropped"
	// driftScheduled is returned to the delivery but never counted: the
	// event is counted once its check ends.
	driftScheduled = "scheduled"
)

// driftKey is one pending check: a repository and the resources an event
// touched.
type driftKey struct {
	repo      config.Repo
	resources string
}

// driftEvent is the first event of a burst, which the check reports.
type driftEvent struct {
	event     string
	sender    string
	resources []string
}

// driftWatch reports drift: a change to a managed setting that
// repo-settings did not make. It dry-runs only the touched resources, once
// per burst, and never writes; reverting is out of scope by decision
// (task 0026).
type driftWatch struct {
	deps Deps
	// after runs fn once d has passed and returns a function that cancels
	// it, as time.AfterFunc does. Tests replace it to fire checks at will.
	after func(d time.Duration, fn func()) (stop func() bool)

	// ctx lives as long as the server, so a check is not cancelled when
	// the delivery that scheduled it ends.
	ctx    context.Context
	cancel context.CancelFunc

	mu      sync.Mutex
	pending map[driftKey]*driftEvent
	timers  map[driftKey]func() bool
	stopped bool
	running sync.WaitGroup
}

func newDriftWatch(d Deps) *driftWatch {
	ctx, cancel := context.WithCancel(context.Background())
	return &driftWatch{
		deps: d,
		after: func(d time.Duration, fn func()) func() bool {
			return time.AfterFunc(d, fn).Stop
		},
		ctx:     ctx,
		cancel:  cancel,
		pending: map[driftKey]*driftEvent{},
		timers:  map[driftKey]func() bool{},
	}
}

// ownLogin is the login GitHub gives repo-settings' own changes, so an
// apply never reads as drift.
func (w *driftWatch) ownLogin() string {
	slug := w.deps.AppSlug
	if slug == "" {
		slug = "repo-settings"
	}
	return slug + "[bot]"
}

func (w *driftWatch) logger() *slog.Logger {
	if w.deps.Logger == nil {
		return slog.New(slog.DiscardHandler)
	}
	return w.deps.Logger
}

// observe takes a settings event and schedules one check per repository
// and resource after driftQuietPeriod. Only repo-settings' own changes are
// left out: another App's bot, github-actions[bot] or a person can all
// drift a setting. It returns what became of the event.
func (w *driftWatch) observe(event, action, sender string, repo config.Repo) string {
	result := w.schedule(event, action, sender, repo)
	if result != driftScheduled {
		metrics.DriftEventsTotal.WithLabelValues(event, result).Inc()
	}
	return result
}

func (w *driftWatch) schedule(event, action, sender string, repo config.Repo) string {
	if actions, ok := driftActions[event]; ok && !actions[action] {
		return driftIgnored
	}
	if strings.EqualFold(sender, w.ownLogin()) {
		return driftOwnChange
	}
	if repo.Owner == "" || repo.Name == "" {
		return driftNoRepository
	}
	resources := driftResources[event]
	key := driftKey{repo: repo, resources: strings.Join(resources, ",")}

	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stopped {
		return driftDropped
	}
	if _, ok := w.pending[key]; ok {
		return driftCoalesced
	}
	w.pending[key] = &driftEvent{event: event, sender: sender, resources: resources}
	w.timers[key] = w.after(driftQuietPeriod, func() { w.fire(key) })
	return driftScheduled
}

// fire runs the check for key, once its quiet period has passed.
func (w *driftWatch) fire(key driftKey) {
	w.mu.Lock()
	ev, ok := w.pending[key]
	delete(w.pending, key)
	delete(w.timers, key)
	if !ok || w.stopped {
		w.mu.Unlock()
		return
	}
	w.running.Add(1)
	w.mu.Unlock()
	defer w.running.Done()

	metrics.DriftEventsTotal.WithLabelValues(ev.event, w.check(key.repo, ev)).Inc()
}

// check dry-runs the resources ev touched against the default branch's
// settings and logs each field that differs. It never applies.
func (w *driftWatch) check(repo config.Repo, ev *driftEvent) string {
	log := w.logger()
	res, err := w.deps.Settings(w.ctx, repo, "")
	if err != nil {
		log.Warn("drift check could not load settings", "repo", repo.String(), "event", ev.event, "error", err)
		return driftFailed
	}
	keys := make(map[string]struct{}, len(ev.resources))
	for _, k := range ev.resources {
		keys[k] = struct{}{}
	}
	if res == nil || declaresNone(config.Filter(res.Settings, keys)) {
		return driftUnmanaged
	}
	rep, err := reconcile(w.ctx, w.deps, repo, res.Filtering(keys), config.TriggerDrift, true)
	if err != nil {
		log.Warn("drift check failed", "repo", repo.String(), "event", ev.event, "error", err)
		return driftFailed
	}
	if rep.Blocked {
		return driftPolicyBlocked
	}

	var changes []string
	groups := map[string]bool{}
	for _, d := range rep.Diffs {
		if d.Action == diff.Noop {
			continue
		}
		group, _, _ := strings.Cut(d.Resource, ".")
		groups[group] = true
		if len(d.Changes) == 0 {
			changes = append(changes, d.Resource+" ("+string(d.Action)+")")
			continue
		}
		for _, c := range d.Changes {
			changes = append(changes, d.Resource+"."+c.Path)
		}
	}
	if len(changes) == 0 {
		return driftChecked
	}
	sort.Strings(changes)
	// Field paths only: the values stay out of the log, as they stay out
	// of the PR comment.
	log.Warn("settings drift", "repo", repo.String(), "event", ev.event,
		"sender", ev.sender, "changes", changes)
	for group := range groups {
		metrics.DriftDetectedTotal.WithLabelValues(group).Inc()
	}
	return driftChecked
}

// declaresNone reports whether s, already narrowed to a check's
// resources, manages none of them: an unmanaged resource cannot drift.
func declaresNone(s *config.Settings) bool {
	return s == nil || reflect.DeepEqual(*s, config.Settings{})
}

// stop drops every pending check, cancels the running ones and waits for
// them, so shutdown leaves no dry run behind. A dropped check is logged.
func (w *driftWatch) stop() {
	w.mu.Lock()
	w.stopped = true
	for key, cancelTimer := range w.timers {
		if cancelTimer() {
			ev := w.pending[key]
			w.logger().Info("drift check dropped at shutdown", "repo", key.repo.String(), "event", ev.event)
			metrics.DriftEventsTotal.WithLabelValues(ev.event, driftDropped).Inc()
		}
	}
	clear(w.pending)
	clear(w.timers)
	w.mu.Unlock()

	w.cancel()
	w.running.Wait()
}
