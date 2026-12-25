---
title: Configuration
description: Choose the credential for the /api routes, set the bot's language and slug, layer org defaults, and turn off whole kinds of settings.
weight: 3
translationKey: helm-chart-configuration
---

The chart writes the service's settings into a ConfigMap and its credentials into a Secret, and the pod reads both as environment variables. The ConfigMap's checksum is stamped on the pod template, so changing any value on this page rolls the Deployment. Every variable is described in [Configuration]({{< relref "/reference/configuration" >}}).

## API credentials {#api-credentials}

The `/api` routes let an operator script a reconcile or a dry run. The service refuses to start without a credential for them, even when nothing calls them, and the chart refuses to render without one.

**OIDC, recommended.** Set `oidc.audience`, and have the GitHub Actions job that calls the API send the identity token GitHub mints for that audience. The token names the repository the job runs in, and the service acts on that repository only; a request for any other gets `403`.

```yaml
oidc:
  audience: repo-settings
  requireImmutableSubject: true
```

`oidc.requireImmutableSubject` refuses a token whose subject lacks the numeric owner and repository IDs. IDs survive a rename and names do not, so a repository renamed into another one's old name cannot inherit its access. `oidc.issuers` and `oidc.trustedJwksHosts` are for issuers other than GitHub Actions.

**Static token.** Set `app.apiToken` and send it as a bearer token. It is not scoped to a repository: whoever holds it can reconcile every repository the App is installed on. Use it only where OIDC is not available.

`config.allowUnauthenticated` turns off both checks for local development. `/webhook` still verifies every delivery, so `app.webhookSecret` stays required. See [HTTP API]({{< relref "/reference/api#api-authentication" >}}) for how each credential is checked.

## Bot language {#bot-language}

The App writes its pull request comments and `/api/check` summaries in English. Set `config.defaultLanguage` to `fr` to have them written in French:

```yaml
config:
  defaultLanguage: fr
```

Commands such as `@repo-settings apply` stay English in both languages, and resource names, fields and values are never translated. The chart accepts `en` and `fr` in lowercase only, because the service refuses anything else at startup. See [Errors and languages]({{< relref "/reference/api#errors-and-languages" >}}).

## App slug {#app-slug}

`app.slug` is the App's name as GitHub shows it in `@` mentions, `repo-settings` by default. The service answers a pull request comment such as `@repo-settings recheck` only when the slug matches, so set it to your App's slug when you registered it under another name.

## Org defaults and policy {#org-defaults-and-policy}

Set `config.orgAdminRepo` to layer organization-wide defaults under each repository's own settings and enforce an admin policy on the result:

```yaml
config:
  orgAdminRepo: admin
```

`owner/name` pins one repository. A bare `name` resolves inside each target repository's own owner, which is what an install serving several organizations wants. The service caches the admin layer for five minutes, so a policy change takes up to five minutes to apply. See [Org layering and policy]({{< relref "/concepts/org-layering-and-policy" >}}).

## Disabled resources {#disabled-resources}

`app.disabledResources` refuses whole kinds of settings, whatever a repository's YAML asks for. Use it on a shared deployment to keep every repository from changing Pages, Actions secrets or deploy keys:

```yaml
app:
  disabledResources:
    - pages
    - secrets
    - deploy_keys
```

The accepted keys are `repository`, `teams`, `rulesets`, `environments`, `webhooks`, `autolinks`, `actions`, `security`, `pages`, `secrets`, `variables`, `deploy_keys`, `custom_properties`, `collaborators` and `branches`. The chart refuses any other key at render time, because the service would ignore a typo and leave that kind of setting enabled. See [Disabling resources]({{< relref "/operations/disabling-resources" >}}) for what repository owners see.

## GitHub Enterprise Server {#github-enterprise-server}

Point `config.githubApiUrl` at your server's REST API:

```yaml
config:
  githubApiUrl: https://ghe.example.com/api/v3
```

## Settings the chart does not model {#settings-the-chart-does-not-model}

`config.extra` adds entries to the ConfigMap, so they roll the pods like any other setting. `extraEnv` adds variables to the container directly, including ones read from another Secret with `valueFrom`:

```yaml
config:
  extra:
    SOME_FUTURE_FLAG: "1"
extraEnv:
  - name: HTTPS_PROXY
    value: http://proxy.example.com:3128
```
