---
title: Differences from the TypeScript service
description: "What the Go port changed from repository-settings, the TypeScript and Probot service, and why."
translationKey: reference-differences-from-typescript
weight: 7
---

repositories-settings is a Go port of
[`repository-settings`](https://github.com/Depthmark/repository-settings).
It differs in these ways:

- **No Probot.** Plain `net/http.ServeMux`. Webhook verification and the
  App's JWT and installation tokens come from
  [`go-ghkit`](https://github.com/depthmark/go-ghkit): HMAC-SHA256 only,
  a current and a next secret, and each token asks for the permissions
  the installation holds.
- **GitHub calls go through [`google/go-github`](https://github.com/google/go-github).**
  The SDK is mounted on our own `http.Client`, so it inherits the
  two-pool rate limiter, the conditional-GET cache, installation-token
  auth and metrics without knowing they exist. Per-call priority, owner
  and route template travel in the request context (`ghclient.WithCall`),
  which is the only channel the SDK forwards untouched.

  Two resources stay on the raw REST path deliberately. **Rulesets**,
  because the SDK models rules as a typed union (one field per rule kind
  it knows about) while GitHub documents them as a `type` plus a
  free-form `parameters` map. Round-tripping through the union would
  silently drop any rule the installed SDK version has not learned yet,
  which for a policy tool is the worst case: the dry-run reports the rule
  as absent and the apply deletes it. And **private vulnerability
  reporting**, which the SDK can enable and disable but not read.
- **No standalone ETag cache.** Conditional requests live inside an
  `http.RoundTripper` middleware so every cacheable GET benefits without
  per-call boilerplate.
- **Strict config parsing.** `.github/settings/*.yml` is decoded with
  `KnownFields(true)`, so a misspelled key is an error naming the field
  and its line rather than a setting that silently does nothing. A
  boolean setting accepts only `true` or `false` (`True` and `TRUE`
  too): `lock_branch: yes`, `on`, `"true"` or `1` is an error naming
  the field and its line, such as `branches.yml: line 4:
  branches[0].lock_branch: must be true or false`, rather than a value
  you did not write. A null leaves the setting unset, as for any key.
  Free-form values, ruleset `parameters` and `custom_properties`, keep
  what you wrote: `yes` there stays the string `"yes"`.
- **Org/suborg layering and admin policy are enforced**, not merely
  present. Set `ORG_ADMIN_REPO` to turn them on; see
  [Org layering and policy](../../concepts/org-layering-and-policy/). With it unset, a
  repository's own configuration stands alone and no policy applies.
- **API callers in Actions authenticate with their own GitHub
  identity.** A job sends the short-lived OIDC token GitHub mints for
  the run, which names the repository it runs in, so the service
  refuses a request for any other. See
  [API authentication](../api/#api-authentication).
- **The cron worker is not scheduled.** `internal/worker` is implemented
  and tested but `cmd/repo-settings/main.go` never constructs it.
- **Stress tooling** is out of scope for this port.

See the [architecture decision](https://github.com/Depthmark/repositories-settings/blob/16d76e3/docs/adr/0001-reconciliation-boundaries.md)
for current boundaries.
