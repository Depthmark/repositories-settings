---
title: HTTP API
description: "The endpoints repositories-settings serves, how each authenticates a caller, and the error codes and languages of every /api answer."
translationKey: reference-api
weight: 3
---

## Endpoints {#endpoints}

| Path                  | Auth                                | Purpose                                       |
| --------------------- | ----------------------------------- | --------------------------------------------- |
| `POST /webhook`       | `X-Hub-Signature-256` (HMAC SHA256) | GitHub event intake: see [Webhook events](../github-app/#webhook-events) |
| `POST /api/reconcile` | Bearer; OIDC applies also require a trusted event and the current default branch | Manual reconcile (`{owner, repo, dry_run, changed_files}`) |
| `POST /api/check`     | Bearer, repository-scoped under OIDC | Dry-run a commit (`{owner, repo, head_sha, pr_number}`), returns a conclusion |
| `POST /api/validate`  | none                                | Validate YAML files (`{files: [{name, content}]}`). `200` when valid, `422` when not. |
| `GET /healthz`        | none                                | Liveness                                      |
| `GET /readyz`         | none                                | Readiness (returns 503 during shutdown)       |
| `GET /metrics`        | Bearer `METRICS_AUTH_TOKEN` when set, none otherwise | Prometheus metrics                            |

`/webhook` handles the events [GitHub App](../github-app/#webhook-events)
lists. A `push` reconciles only when the
pushed ref is the repository's own default branch, as reported by
GitHub in the event payload; a push to any other branch is acknowledged
and ignored, so a contributor cannot apply settings by pushing a branch.
Feature-branch configuration is evaluated through the pull-request
dry-run path instead.

`/api/reconcile` always loads the default branch; omitting `dry_run`
requests a real apply. `/api/check` uses `head_sha` when supplied and
returns `success` for no drift, `neutral` for actionable drift, or
`failure` for a lane error or blocking policy violation. Reconcile reports
can return HTTP `200` with failed results: inspect `blocked` and
`applied[].success`, not only the HTTP status. `/api/validate` checks file
structure and supported fields; it does not resolve org policy or inspect
live GitHub state.

Each file `/api/validate` refuses lists its problems twice. `issues` holds one
line per problem, as the pull request comment shows it. `problems` holds the
same problems as objects: `code` names the rule broken, such as `required`,
`enum` or `unique`, and stays stable; `line` and `path` say where, such as
line `4` and `teams[0].permission`; `message` says what to do. Both are
written in the language `Accept-Language` picks, which `Content-Language`
names.

## API authentication {#api-authentication}

The privileged `/api` routes accept two credentials. `/api/validate` is
unauthenticated: it parses YAML it is handed and reads nothing.

**OIDC (recommended).** Set `OIDC_AUDIENCE` and have workflows call with
the identity token GitHub mints for them. The token's claims name the
repository the workflow runs in, and the service will only act on that
repository; a request for any other returns `403`. `/api/check` and
`/api/reconcile` with `dry_run: true` accept repository-scoped workflow
identities. A real apply additionally requires a `push`,
`workflow_dispatch`, or `schedule` event, a token `ref` naming the current
default branch, and numeric repository and owner IDs matching metadata
fetched from GitHub. Pull request and feature-branch tokens cannot apply.
Metadata lookup failures refuse the apply with `502`.

The token's signature is checked against the issuer's JWKS, discovered
over HTTPS with redirects refused and the `jwks_uri` pinned to the
issuer's own host. `RS256` and an expiry are required; the audience must
match; a key is selected only by `kid`. The repository is then
established from three independent signed claims (`repository`,
`repository_owner`, and `sub`), which all have to agree. Signed numeric
`repository_id` and `repository_owner_id` claims are required too; real
applies additionally compare them with current GitHub metadata.

**Static token.** Set `API_TOKEN` and send it as a bearer. It is not
repository-scoped: whoever holds it can reconcile every repository the
App is installed in. Use it only where OIDC is unavailable.

Both may be configured at once. When OIDC is configured, a bearer shaped
like a JWT is checked by the OIDC verifier and never falls back to
`API_TOKEN` after rejection. Static tokens use a constant-time comparison.

## Errors and languages {#errors-and-languages}

Every `/api` refusal or failure answers JSON with the same status as
before and a stable `code` to branch on:

```json
{"error":"Forbidden","code":"repository_out_of_scope","trace_id":"4f1c9a2b7d3e8f60",
 "help":{"en":"This credential is scoped to `acme/app` and cannot act on another repository. ...",
         "fr":"Cet identifiant est limité à `acme/app` et ne peut pas agir sur un autre dépôt. ..."}}
```

`error` is the HTTP status text; the reason stays in the server log under
`trace_id`. `help` says what to do, in the languages the request's
`Accept-Language` picks: `fr-CA` gives French, `en, fr` gives both, and no
header or an unsupported language gives `DEFAULT_LANGUAGE`. Responses set
`Content-Language` and `Vary: Accept-Language`.

| Code                      | Status | Means |
| ------------------------- | ------ | ----- |
| `body_malformed`          | 400    | The body is not JSON this endpoint accepts, or is over 1 MiB |
| `repository_required`     | 400    | `owner` or `repo` is missing |
| `unauthenticated`         | 401    | No credential this server accepts |
| `repository_out_of_scope` | 403    | The OIDC token names another repository; `help` names the token's |
| `apply_event_not_allowed` | 403    | An OIDC apply from an event that may only dry-run |
| `apply_ref_not_allowed`   | 403    | An OIDC apply not from the current default branch, or whose IDs no longer match GitHub's |
| `repository_unverifiable` | 502    | GitHub did not confirm the repository for an OIDC apply |
| `settings_invalid`        | 500    | The repository's `.github/settings/` files do not load; `POST /api/validate` lists each issue |
| `internal_error`          | 500    | Anything else; give the operator the `trace_id` |
| `metrics_unauthenticated` | 401    | `GET /metrics` without the `METRICS_AUTH_TOKEN` Bearer token; the response also carries `WWW-Authenticate: Bearer realm="metrics"` |
