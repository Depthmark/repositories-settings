---
title: Architecture
description: "What starts a reconcile, the phases it runs through, the invariants it keeps, and where each part lives in the code."
translationKey: concepts-architecture
weight: 1
---

A GitHub App that owns repository settings declaratively. You write
`.github/settings/*.yml` files in each managed repository (or org-wide
defaults); the app keeps GitHub in sync with those files. It is a Go port of
[`repository-settings`](https://github.com/Depthmark/repository-settings)
(TypeScript / Probot); [Differences from the TypeScript service](../../reference/differences-from-typescript/)
lists what changed.

## Triggers {#triggers}

- **Webhooks**: push and merged-PR events drive a reconcile; PR `opened`/
  `synchronize` into the default branch runs a dry-run, updates a sticky
  PR comment with the diff (or with validation errors when the YAML can't
  be parsed), and reports the `repo-settings` check. A PR that changes
  nothing under `.github/settings/` passes the check with no dry-run.
  Settings events sent when someone changes a setting outside the App
  start a [drift check](../drift/).
- **PR comment commands**: mention the bot (`@repo-settings recheck`,
  `@repo-settings apply`) to refresh the diff or apply the configuration
  without leaving the PR. See [PR commands](../../reference/pr-commands/).
- **HTTP API**: `POST /api/reconcile` for ad-hoc or selective runs;
  `POST /api/validate` to check a YAML file before committing;
  `POST /api/check` to dry-run a commit, such as a pull request head.
- **Cron worker**: periodic batch reconcile across many repos with
  GraphQL prefetch. The package is implemented and tested, but
  `cmd/repo-settings` does not construct it: nothing schedules a batch
  run today. Wire it in `main.go` when you want one.

## Reconcile pipeline {#reconcile-pipeline}

```
Trigger (webhook / API)
        │
        ▼
 Settings resolution           org layer → suborg tiers → repo layer
        │
        ▼
 Reconciler.Reconcile          per-repo, one unit of work, under the
        │                       per-repository lock
        ▼
 Org policy gate               error-severity violations refuse the run
        │                       before applier live-state reads or writes
        ▼
 Phase A: repo + topics         runs before the remaining lanes
        │
        ▼
 Phase B — 14 lanes in parallel, joined by a sync.WaitGroup
   teams · rulesets · environments · webhooks · autolinks ·
   actions · security · pages · secrets · variables · deploy_keys ·
   custom_properties · collaborators · branches
        │
        └─ each lane: GetLive → Plan → Apply (bounded fan-out, n=5)
```

Concurrency is bounded at three independent levels, and the innermost
limit is not a global one: Phase B runs up to 14 lanes at once, each
named-list lane fans out at most 5 mutations, and the shared HTTP
scheduler caps in-flight wire requests at 10.

## Key invariants {#key-invariants}

- **Per-lane error isolation.** A lane failure produces a single
  synthetic `applier.Result` with `Success: false`; the rest of the
  reconcile completes.
- **One-sided diffs.** Fields present in live GitHub state but absent in
  desired config are *not* clobbered: that's how unmanaged settings
  remain unmanaged.
- **Bounded per-applier concurrency.** A 100-item diff doesn't fire 100
  simultaneous requests; capped at 5.
- **Two-pool rate limiter.** Separate REST/GraphQL budgets, priority
  queue, exponential backoff with 25% jitter when both pools are
  exhausted.
- **Conditional GETs.** Stable read endpoints flow through an
  `http.RoundTripper` that adds `If-None-Match` and substitutes a cached
  body on `304 Not Modified`. A successful write drops every cached read
  on a related path (the write target, anything beneath it, and the
  collection a written item belongs to), so creating a ruleset
  invalidates the ruleset list.
- **Policy gates the appliers.** When an org admin repository is
  configured, an error-severity violation stops the reconcile before
  Phase A. A partial apply of the parts that happened to be legal is
  exactly what the policy exists to prevent. Configuration loading and
  API authorization can read GitHub before this gate.
- **Typed drift survives comparison.** The diff widens numbers (a JSON
  round-trip makes every number a float64) and coerces nothing else, so
  a live `"true"` is drift from a desired `true` rather than a match.

## Concurrency between runs {#concurrency-between-runs}

All reconciles, including dry runs, serialize per repository through
`Reconciler.Reconcile`. The lock is shared by callers using the same
GitHub client in one process. It does not coordinate separate replicas
or deduplicate webhook deliveries. Intake still runs synchronously in
the HTTP request. `/readyz` reports process readiness, not GitHub access
or policy availability.

## Code layout {#code-layout}

```
cmd/repo-settings/        entry point (DI wiring, signal handling)
internal/
  config/                 schema, validation, loader, Normalize, org/suborg
                          resolution, admin policy, selective-reconcile mapping
  oidc/                   OIDC verification: JWKS discovery and caching,
                          GitHub Actions repository identity
  yamlstrict/             single-document, known-field YAML decoding
  diff/                   pure-logic deep-compare + named-list / single-
                          resource diff + markdown formatting
  conc/                   bounded fan-out helper
  ghclient/               transport chain (rate limit -> conditional GET ->
                          App auth -> metrics) with go-github mounted on it
  ghapi/                  typed boundary: route templates + per-resource
                          encode/decode between our model and the SDK
  applier/                repository/topics plus 14 Phase B lane factories
  reconciler/             phased orchestrator
  worker/                 cron batch with GraphQL prefetch
  server/                 HTTP server (webhook, /api/*, /healthz, /readyz,
                          /metrics) + middleware
  metrics/                Prometheus registry
  logger/                 slog construction + helpers
docs/                     this site: Hugo, English and French
deploy/github-app/        the App manifest a consumer registers from
```

The [architecture decision](https://github.com/Depthmark/repositories-settings/blob/16d76e3/docs/adr/0001-reconciliation-boundaries.md)
records the trust boundaries and the migration from the TypeScript service.
