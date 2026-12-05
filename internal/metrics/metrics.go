// Package metrics owns Prometheus metric registration. Names match the
// TS service so existing dashboards and alerts continue to work.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"net/http"
)

var (
	ReconcileTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "reconcile_total",
			Help: "Reconcile attempts grouped by trigger and status.",
		},
		[]string{"trigger", "status"},
	)
	ReconcileDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "reconcile_duration_seconds",
			Help:    "Reconcile wall-clock duration.",
			Buckets: []float64{0.5, 1, 2, 5, 10, 30, 60, 120},
		},
		[]string{"trigger"},
	)
	ApplierTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "applier_total",
			Help: "Applier mutations grouped by resource, action and status.",
		},
		[]string{"resource", "action", "status"},
	)
	RateLimitRemaining = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "rate_limit_remaining",
			Help: "GitHub API rate limit remaining per pool.",
		},
		[]string{"pool"},
	)
	QueueSize = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "queue_size",
			Help: "Rate-limiter queue depth grouped by priority+pool.",
		},
		[]string{"priority"},
	)
	APICallsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "api_calls_total",
			Help: "GitHub API calls grouped by method, route template and status.",
		},
		[]string{"method", "route", "status"},
	)
	WebhookEventsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "webhook_events_total",
			Help: "Inbound webhook events grouped by event and action.",
		},
		[]string{"event", "action"},
	)
	PRCheckTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "pr_check_total",
			Help: "PR check runs grouped by result.",
		},
		[]string{"result"},
	)
	PolicyViolationsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "policy_violations_total",
			Help: "Admin policy violations grouped by severity and resource group.",
		},
		// The label is the resource group ("teams", "rulesets"), never
		// the full field path: that carries user-chosen team slugs and
		// ruleset names, and one repository could otherwise blow up the
		// cardinality of this series for the whole deployment.
		[]string{"severity", "field"},
	)
	OIDCValidationsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "oidc_validations_total",
			Help: "OIDC bearer token validations grouped by issuer and result.",
		},
		// Both labels are bounded: issuer by the configured allowlist
		// (with "unknown"/"untrusted" for tokens that never reached it),
		// result by a fixed set of failure classes.
		[]string{"issuer", "result"},
	)
	AuthorizationsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "api_authorizations_total",
			Help: "Privileged API authorization outcomes grouped by credential kind and result.",
		},
		[]string{"kind", "result"},
	)
)

// Register adds all metrics to the given registry. Call once at startup.
// Using a dedicated registry (rather than prometheus.DefaultRegisterer)
// keeps the test surface clean and lets multiple test cases register
// without panicking on duplicates.
func Register(r prometheus.Registerer) {
	r.MustRegister(
		DriftEventsTotal,
		DriftDetectedTotal,
		ReconcileTotal,
		ReconcileDuration,
		ApplierTotal,
		RateLimitRemaining,
		QueueSize,
		APICallsTotal,
		WebhookEventsTotal,
		PRCheckTotal,
		PolicyViolationsTotal,
		OIDCValidationsTotal,
		AuthorizationsTotal,
	)
}

// The drift series. Both labels of DriftEventsTotal come from fixed sets:
// the settings events the App subscribes to, and the results the drift
// watch gives them. DriftDetectedTotal's resource is the resource group
// ("branches", "repository"), never a branch or ruleset name.
var (
	DriftEventsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "repo_settings_drift_events_total",
			Help: "Settings change events by event and result: checked, own_change, coalesced, unmanaged, ignored, no_repository, policy_blocked, failed or dropped.",
		},
		[]string{"event", "result"},
	)
	DriftDetectedTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "repo_settings_drift_detected_total",
			Help: "Drift checks that found live settings differing from the YAML, by resource group.",
		},
		[]string{"resource"},
	)
)

// Handler exposes /metrics for the given gatherer.
func Handler(g prometheus.Gatherer) http.Handler {
	return promhttp.HandlerFor(g, promhttp.HandlerOpts{})
}
