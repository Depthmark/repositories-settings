---
title: Configuration
description: "Every environment variable repositories-settings reads, which ones it refuses to start without, and their defaults."
translationKey: reference-configuration
weight: 2
---

Environment variables. The service **fails to start** when a required
one is missing rather than degrading to an insecure default: an
unauthenticated ingress and an anonymous GitHub client both fail in ways
that look like success (a private repo returns 404, the loader reads that
as "unmanaged", and every PR check passes with 0 diffs).

## Required {#required}

| Var               | Purpose                                                                 |
| ----------------- | ----------------------------------------------------------------------- |
| `APP_ID`          | GitHub App ID                                                            |
| `PRIVATE_KEY` or `PRIVATE_KEY_PATH` | The App's PEM, inline or as a file path. `PRIVATE_KEY` wins when both are set. |
| `WEBHOOK_SECRET`  | HMAC secret. `/webhook` refuses every delivery without a valid `X-Hub-Signature-256` (HMAC-SHA256 only), whatever `ALLOW_UNAUTHENTICATED` says. |
| `OIDC_AUDIENCE` or `API_TOKEN` | At least one privileged-API credential. See [API authentication](../api/#api-authentication). |

`ALLOW_UNAUTHENTICATED=1` permits missing credentials for local development.
With no API credential, privileged API calls are accepted; with no
`APP_ID`, the GitHub client runs anonymously. It never opens `/webhook`:
`WEBHOOK_SECRET` stays required, since a delivery can trigger a reconcile.
Supplied static tokens are still checked, and a supplied App ID still
requires a valid private key. Leave this switch unset in deployed
environments.

## Optional {#optional}

| Var                    | Default                  | Purpose                                                    |
| ---------------------- | ------------------------ | ---------------------------------------------------------- |
| `ADDR`                 | `:8080`                  | HTTP listen address                                        |
| `LOG_LEVEL`            | `info`                   | `debug` / `info` / `warn` / `error`                        |
| `GITHUB_API_URL`       | `https://api.github.com` | GitHub Enterprise Server users override                    |
| `WEBHOOK_SECRET_NEXT`  | (none)                   | The secret a rotation brings in. `/webhook` accepts a delivery signed with either secret, so GitHub's change and the rollout need not happen at once; move it to `WEBHOOK_SECRET` and unset it afterwards. |
| `APP_SLUG`             | `repo-settings`          | The bot's @-name; used to recognise PR-comment commands    |
| `ORG_ADMIN_REPO`       | (none)                   | Org admin repository. `owner/name` pins one; a bare `name` resolves inside each target's own owner. Unset means no org defaults and no policy enforcement. See [Org layering and policy](../../concepts/org-layering-and-policy/). |
| `DISABLED_RESOURCES`   | (none)                   | CSV of resource keys the deployment refuses to manage (see [Disabling resources](../../operations/disabling-resources/)) |
| `METRICS_AUTH_TOKEN`   | (none)                   | Bearer token `GET /metrics` requires. Unset leaves `/metrics` open and logs a warning at start. Give Prometheus the same token: see [Monitoring](../../operations/monitoring/). |
| `DEFAULT_LANGUAGE`     | `en`                     | `en` or `fr`: the language of every PR comment and `/api/check` summary, and of `/api` error help when the request's `Accept-Language` picks no supported language. Any other value stops the service at start. See [Errors and languages](../api/#errors-and-languages). |
| `OIDC_ISSUERS`         | `https://token.actions.githubusercontent.com` | CSV of trusted OIDC issuers. Must be `https`. |
| `OIDC_TRUSTED_JWKS_HOSTS` | (none)                | Whitespace-separated `issuer=host[,host]` exceptions; commas separate hosts within one entry. The default pins JWKS to the issuer host. |
| `OIDC_REQUIRE_IMMUTABLE_SUBJECT` | `0`            | `1` rejects an Actions token whose subject omits the numeric owner and repository IDs. |
