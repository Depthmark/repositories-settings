# repo-settings

![Type: application](https://img.shields.io/badge/Type-application-informational?style=flat-square)

A Kubernetes Helm chart for deploying [repo-settings](https://github.com/Depthmark/repositories-settings) — a GitHub App for declarative repository configuration-as-code.

The app exposes a webhook endpoint that GitHub calls when configured repositories change. It then reconciles repository settings (branch protection, rulesets, teams, collaborators, etc.) from `.github/settings/*.yml` in each repository, providing GitOps-style compliance for GitHub repositories.

**Homepage:** <https://github.com/Depthmark/repositories-settings>

## Source Code

* <https://github.com/Depthmark/repositories-settings>

## Prerequisites

- Kubernetes 1.19+
- Helm 3.0+
- A [GitHub App](https://docs.github.com/en/apps) registered with the permissions and events in the service's [`deploy/github-app/manifest.json`](https://github.com/Depthmark/repositories-settings/blob/main/deploy/github-app/manifest.json), including the 9 settings events that [Drift reports](#drift-reports) need, and the `checks: write` permission and `check_run` and `check_suite` events that the `repo-settings` check needs
- The GitHub App ID, webhook secret, and private key
- A credential for the privileged `/api` routes: an OIDC audience (recommended) or a static API token. The service refuses to start without one, even when nothing calls the API

## Installation

### From OCI Registry (recommended)

```bash
# Option A — let the chart create the credentials Secret
helm install repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --set app.appId="YOUR_APP_ID" \
  --set app.webhookSecret="YOUR_WEBHOOK_SECRET" \
  --set-file app.privateKey=/path/to/private-key.pem \
  --set oidc.audience="repo-settings"
```

```bash
# Option B — reference an existing Secret
kubectl create secret generic my-repo-settings-creds \
  --from-literal=APP_ID="YOUR_APP_ID" \
  --from-literal=WEBHOOK_SECRET="YOUR_WEBHOOK_SECRET" \
  --from-file=PRIVATE_KEY=/path/to/private-key.pem

helm install repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --set app.existingSecret="my-repo-settings-creds" \
  --set oidc.audience="repo-settings"
```

### From Source

```bash
git clone https://github.com/Depthmark/repositories-settings.git
cd repositories-settings

helm install repo-settings deploy/helm/repo-settings \
  --set app.appId="YOUR_APP_ID" \
  --set app.webhookSecret="YOUR_WEBHOOK_SECRET" \
  --set-file app.privateKey=/path/to/private-key.pem \
  --set oidc.audience="repo-settings"
```

> **Note:** When using `app.existingSecret`, the referenced Secret must contain
> keys `APP_ID`, `WEBHOOK_SECRET`, and `PRIVATE_KEY`. Rename them with
> `app.existingSecretKeys`. A key the Secret does **not** carry has to be listed
> in `app.existingSecretOptionalKeys` — a `secretKeyRef` to a missing key stops
> the pod with `CreateContainerConfigError` rather than leaving the variable unset.
> `API_TOKEN` is already treated as optional by default.

## Use it in a repository

A managed repository needs no workflow. The GitHub App does the work from its
webhooks:

1. Point the App's webhook URL at this release's `/webhook` path, and install
   the App on the repository or on every repository of the organization.
2. Open a pull request that adds or edits `.github/settings/*.yml`. The App
   dry-runs the pull request head and posts the planned changes, or the
   validation errors, as a sticky comment. On each pull request into the
   default branch it also reports the `repo-settings` check, which a ruleset
   can require: see
   [Require the check](https://depthmark.github.io/repositories-settings/get-started/manage-a-repository/#require-the-check).
3. Merge it. The push to the default branch applies the configuration. Comment
   `@<app.slug> recheck` to refresh the diff, or `@<app.slug> apply` to
   re-apply without a new commit.

Do not add a workflow that calls `/api/check` on pull requests: the App already
comments there, and both would post.

## Drift reports

A change to a managed setting made by anyone other than the App itself, in
the GitHub UI or through another tool, is reported as drift. Nothing is reverted: correcting it stays a merge or
`@<app.slug> apply`.

**Subscribe the App to the settings events.** The service learns of a change
only from these webhook events: `branch_protection_rule`,
`repository_ruleset`, `member`, `team_add`, `team`, `deploy_key`,
`custom_property_values`, `security_and_analysis` and `repository`. An App
that does not subscribe to them reports no drift, and logs no error. An App
registered from
[`deploy/github-app/manifest.json`](https://github.com/Depthmark/repositories-settings/blob/main/deploy/github-app/manifest.json)
already has them; for one registered by hand, tick the 9 events under
"Subscribe to events" in the App's settings.

**Read the report.** 30 seconds after the first event, the service dry-runs
only the resource that event names and logs a `settings drift` warning with
the repository, the event, the sender and each changed field path; values stay
out of the log. Two series count it, `repo_settings_drift_detected_total` by
resource and `repo_settings_drift_events_total` by event and result.
[Drift alerts](https://depthmark.github.io/repositories-settings/operations/monitoring/#drift-alerts)
gives example alerts; this chart ships no PrometheusRule.

**Expect up to one report per replica.** Each pod groups a burst of events in
its own memory, and the Service spreads GitHub's deliveries across pods, so
with the default `replicaCount: 2` one burst can be checked, and reported,
once per pod. A check still waiting when its pod receives `SIGTERM`, during a
rolling update or a node drain, is dropped and logged as
`drift check dropped at shutdown`; a longer `terminationGracePeriodSeconds`
does not save it.

## Bot language

The App writes its pull request comments in English. Set
`config.defaultLanguage=fr` to have it write them, and the `/api/check`
summaries, in French:

```bash
--set config.defaultLanguage=fr
```

Commands stay English in both languages, and resource names, fields and values
are never translated. An `/api` error answers in the language the request's
`Accept-Language` picks, and in this one when it picks neither. The chart
accepts only `en` and `fr`, in lowercase, because the service refuses anything
else at startup.

## API authentication

The privileged `/api` routes are for operators who script a run. They accept
two credentials, and the chart refuses to render without at least one (set
`config.allowUnauthenticated=true` to opt out for local development).

**OIDC — recommended.** Set `oidc.audience` and have the GitHub Actions job that
calls the API send the identity token GitHub mints for it. The token's signed
claims name the repository the job runs in, and the service will only act on
that repository; a request for any other returns `403`. Request the token for
the same audience in that job.

```bash
--set oidc.audience="repo-settings" \
--set oidc.requireImmutableSubject=true
```

`oidc.requireImmutableSubject` rejects an Actions token whose subject omits the
numeric owner and repository IDs. Numeric IDs survive a rename and names do not,
so a repository renamed into a victim's old name cannot inherit its authorization.

**Static token.** Set `app.apiToken` and send it as a bearer. It is not
repository-scoped: whoever holds it can reconcile every repository the App is
installed in. Use it only where OIDC is unavailable.

## Private key delivery

By default the PEM reaches the container through the `PRIVATE_KEY` environment
variable. Set `app.privateKeyFile.enabled=true` to mount it as a read-only file
and pass `PRIVATE_KEY_PATH` instead, which keeps the key out of the pod's
environment — where it is otherwise readable by anything that can reach
`/proc/1/environ` or a crash dump. The PEM still comes from the same Secret.

```bash
--set app.existingSecret="my-repo-settings-creds" \
--set app.privateKeyFile.enabled=true
```

## Rotate the webhook secret

`/webhook` refuses any delivery whose signature does not match, so changing
the secret on GitHub first would refuse every delivery until the pods catch
up. Accept both secrets for the change instead:

1. Set `app.webhookSecretNext` to the new secret and upgrade the release. The
   pods now accept deliveries signed with either secret.
2. Change the App's webhook secret on GitHub to the new one.
3. Move the new secret into `app.webhookSecret`, clear `app.webhookSecretNext`,
   and upgrade again.

With `app.existingSecret`, add the new secret to that Secret and name its key
in `app.existingSecretKeys.webhookSecretNext` for step 1; in step 3, write it
under the `WEBHOOK_SECRET` key and clear `existingSecretKeys.webhookSecretNext`.
A changed Secret value does not restart the pods on its own, so run
`kubectl rollout restart deployment/<release>-repo-settings` after editing an
existing Secret.

`app.webhookSecret` is required in every configuration, `config.allowUnauthenticated`
included: the service refuses to start without it.

## Org defaults and policy

Set `config.orgAdminRepo` to layer organization-wide defaults under every
repository's own configuration and enforce an admin policy on the result.
`owner/name` pins one repository; a bare `name` resolves inside each target's
own owner, which is what a multi-org install wants. The admin layer is cached
for five minutes, so policy edits take up to that long to take effect.

Use `app.disabledResources` to refuse whole lanes regardless of what a
repository's YAML asks for — the way to keep a shared deployment from letting
every consuming repository mutate Pages, Actions secrets, or deploy keys. The
chart rejects unknown keys at render time, because the binary would ignore a
typo and leave that lane enabled.

## Values

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| affinity | object | `{}` | Affinity rules |
| app.apiToken | string | `""` | Static bearer token for the privileged `/api` routes (`API_TOKEN`). NOT repository-scoped: whoever holds it can reconcile every repository the App is installed in. Prefer `oidc.audience`, which binds each request to the repository whose workflow minted the token. Set one or the other (or both) unless `config.allowUnauthenticated`. |
| app.appId | string | `""` | GitHub App ID (`APP_ID`). Required unless `config.allowUnauthenticated`. |
| app.disabledResources | list | `[]` | Operator-level deny-set: lanes whose key appears here are skipped during reconcile regardless of what the repo's YAML asks for. Use this to lock down high-blast-radius resources on a shared deployment (e.g. forbid every consuming repo from mutating Pages, Actions secrets, or deploy keys via repo-settings). Renders to the `DISABLED_RESOURCES` env var as a comma-separated list. Hyphens are normalized to underscores by the binary so `deploy-keys` and `deploy_keys` are equivalent. Accepted keys: repository, teams, rulesets, environments, webhooks, autolinks, actions, security, pages, secrets, variables, deploy_keys, custom_properties, collaborators, branches. Disabled sections still validate (`/api/validate` flags them as disabled but `valid: true`); they're surfaced in the dry-run PR comment under the Skipped section so users know why their config didn't apply. |
| app.existingSecret | string | `""` | Reference an existing Kubernetes Secret instead of rendering one from the values above. Required when the PEM is managed by External Secrets Operator, Vault Secrets Operator, or Sealed Secrets. Key names are mapped by `existingSecretKeys`. |
| app.existingSecretKeys | object | `{"apiToken":"API_TOKEN","appId":"APP_ID","metricsToken":"","privateKey":"PRIVATE_KEY","webhookSecret":"WEBHOOK_SECRET","webhookSecretNext":""}` | Secret keys the Deployment reads. Override when an existing Secret uses different key names; the chart never renames keys inside a Secret it does not own. `apiToken` is only read when `apiToken` or `oidc.audience` make it relevant — see `existingSecretOptionalKeys`. |
| app.existingSecretKeys.apiToken | string | `"API_TOKEN"` | Key holding the static API bearer token |
| app.existingSecretKeys.appId | string | `"APP_ID"` | Key holding the GitHub App ID |
| app.existingSecretKeys.metricsToken | string | `""` | Key holding the `/metrics` bearer token. Empty by default, which means `existingSecret` carries none: the token is read from that Secret, and the monitors and the metrics `helm test` send it, only once this names its key, such as `METRICS_AUTH_TOKEN`. A Secret made before the token existed keeps working on upgrade. Ignored for the chart-rendered Secret, which writes it as `METRICS_AUTH_TOKEN`. |
| app.existingSecretKeys.privateKey | string | `"PRIVATE_KEY"` | Key holding the private key PEM |
| app.existingSecretKeys.webhookSecret | string | `"WEBHOOK_SECRET"` | Key holding the webhook HMAC secret |
| app.existingSecretKeys.webhookSecretNext | string | `""` | Key holding the second webhook secret during a rotation. Empty by default, which means `existingSecret` carries none: the pod reads it only once this names its key, such as `WEBHOOK_SECRET_NEXT`. Clear it again when the rotation ends. Ignored for the chart-rendered Secret, which writes it as `WEBHOOK_SECRET_NEXT`. |
| app.existingSecretOptionalKeys | list | `["apiToken"]` | Keys the chart must NOT wire into the Deployment because the referenced Secret does not contain them. A `secretKeyRef` to a missing key blocks pod start with `CreateContainerConfigError`, so an existing Secret that carries no `API_TOKEN` must say so here. Accepted entries: appId, webhookSecret, privateKey, apiToken, metricsToken, webhookSecretNext (the last two are already off until `existingSecretKeys` names their key). With an inline (chart-rendered) Secret this is inferred from which values are set and does not need to be listed. |
| app.metricsToken | string | `""` | Bearer token `GET /metrics` requires (`METRICS_AUTH_TOKEN`). Empty leaves `/metrics` open, and the service logs a warning at start. The endpoint shares the port `/webhook` listens on and carries reconcile, policy-violation and drift counts, so set it whenever something other than Prometheus can reach the pods. The ServiceMonitor, the PodMonitor and the metrics `helm test` send it on their own. With `existingSecret`, set `existingSecretKeys.metricsToken` instead. |
| app.privateKey | string | `""` | The App's private key PEM (`PRIVATE_KEY`). Required unless `config.allowUnauthenticated`. Prefer `existingSecret` in production so the PEM never passes through `values.yaml`, CI logs, or `helm get values`. |
| app.privateKeyFile | object | `{"enabled":false,"mountPath":"/etc/repo-settings/secrets"}` | Mount the private key as a file and set `PRIVATE_KEY_PATH` instead of passing the PEM through `PRIVATE_KEY`. A file mount keeps the key out of the pod's environment, where it is otherwise visible to anything that can read `/proc/1/environ` or a crash dump. The PEM still comes from the same Secret; only the delivery mechanism changes. |
| app.privateKeyFile.enabled | bool | `false` | Project the PEM into the container as a file. |
| app.privateKeyFile.mountPath | string | `"/etc/repo-settings/secrets"` | Directory the Secret is mounted at. The file within it is named after the Secret key holding the PEM (`existingSecretKeys.privateKey`). |
| app.slug | string | `"repo-settings"` | The bot's @-name (`APP_SLUG`), used to recognise `@<slug> <verb>` PR comment commands. Must match the App's real slug or commands are ignored. |
| app.webhookSecret | string | `""` | Webhook HMAC secret (`WEBHOOK_SECRET`). `/webhook` rejects every payload without a valid `X-Hub-Signature-256`. Required, even with `config.allowUnauthenticated`: the service refuses to start without it. |
| app.webhookSecretNext | string | `""` | A second webhook secret (`WEBHOOK_SECRET_NEXT`), accepted beside `webhookSecret` while the App's secret rotates, so no delivery is refused in between. Set it only for the rotation; the README gives the 3 steps. With `existingSecret`, set `existingSecretKeys.webhookSecretNext` instead. |
| autoscaling.behavior | object | `{}` | HPA scaling behavior (autoscaling/v2 `behavior` block). Tune scale-up and scale-down stabilization windows / policies to add backpressure when a webhook flood would otherwise saturate the existing replicas. Empty by default; the example below is a conservative starting point. |
| autoscaling.enabled | bool | `false` | Enable Horizontal Pod Autoscaler |
| autoscaling.maxReplicas | int | `10` | Maximum number of replicas |
| autoscaling.minReplicas | int | `2` | Minimum number of replicas |
| autoscaling.targetCPUUtilizationPercentage | int | `80` | Target CPU utilization percentage |
| commonLabels | object | `{}` | Labels to add to all deployed objects |
| config.allowUnauthenticated | bool | `false` | Accept missing credentials (`ALLOW_UNAUTHENTICATED=1`). Privileged API calls are accepted and the GitHub client runs anonymously; `/webhook` still verifies every delivery, so `app.webhookSecret` stays required. This turns off the chart's other render-time credential checks as well. Local development and CI smoke tests only, never in a deployed environment. |
| config.defaultLanguage | string | `""` | Language of the bot (`DEFAULT_LANGUAGE`): `en` or `fr`, lowercase. Every PR comment and `/api/check` summary is written in it, and an `/api` error uses it when the request's `Accept-Language` picks no supported language. Commands such as `@<app.slug> apply` stay English in both. Empty leaves the variable unset, which the binary reads as `en`. Any other value is refused at render time, as the binary refuses it at startup. |
| config.extra | object | `{}` | Extra entries appended to the ConfigMap as environment variables. Use for configuration this chart does not model yet. Values are stringified. |
| config.githubApiUrl | string | `"https://api.github.com"` | GitHub API base URL (`GITHUB_API_URL`). Override for GitHub Enterprise Server, e.g. `https://ghe.example.com/api/v3`. |
| config.logLevel | string | `"info"` | Log level (`LOG_LEVEL`): debug, info, warn, or error. |
| config.orgAdminRepo | string | `""` | Org admin repository (`ORG_ADMIN_REPO`) supplying org-wide defaults and the admin policy layered under every repository's own configuration. `owner/name` pins one repository; a bare `name` resolves inside each target's own owner, which is what a multi-org install wants. Empty means no org defaults and no policy enforcement. The admin layer is cached for five minutes, so policy edits take up to that long to take effect. |
| extraEnv | list | `[]` | Extra environment variables |
| extraVolumeMounts | list | `[]` | Extra volume mounts for the container |
| extraVolumes | list | `[]` | Extra volumes for the pod |
| fullnameOverride | string | `""` | Override the full release name |
| httproute.annotations | object | `{}` | HTTPRoute annotations |
| httproute.enabled | bool | `false` | Enable HTTPRoute |
| httproute.hostnames | list | `[]` | Hostnames for routing |
| httproute.parentRefs | list | `[]` | Gateway parent references. Each entry supports name, kind, group, namespace, sectionName. |
| httproute.paths | list | `[{"path":"/webhook","type":"PathPrefix"}]` | Path matches routed to the Service, scoped the same way as `ingress.hosts`. Each entry takes a `path` and a `type` (`PathPrefix` or `Exact`). The list may not be empty: Gateway API reads a rule with no matches as matching every path, which would publish `/metrics`. |
| image.digest | string | `""` | Image digest in `sha256:<hex>` form. When set, the chart renders `repository@digest` and `tag` is ignored. Pin by digest in production so the deployed bytes are immutable and verifiable by cosign / Kyverno `verifyImages` / Sigstore policy-controller. Tag-based pulls can silently change underneath you when a tag is overwritten upstream; digest pulls cannot. Use `crane digest <image:tag>` (or `docker buildx imagetools inspect`) to resolve a tag to its digest before setting this. |
| image.pullPolicy | string | `"IfNotPresent"` | Image pull policy. With a tag pull, `IfNotPresent` is fine; with a digest pull, the kubelet treats the digest as immutable and skips re-pull regardless of policy. |
| image.registry | string | `"ghcr.io"` | Image registry |
| image.repository | string | `"depthmark/repositories-settings"` | Image repository |
| image.tag | string | `""` | Image tag (defaults to Chart.appVersion). Ignored when `digest` is set. |
| imagePullSecrets | list | `[]` | Secrets for pulling images from private registries |
| ingress.annotations | object | `{}` | Ingress annotations |
| ingress.className | string | `""` | Ingress class name |
| ingress.enabled | bool | `false` | Enable Ingress |
| ingress.hosts | list | `[{"host":"repo-settings.example.com","paths":[{"path":"/webhook","pathType":"Prefix"}]}]` | Ingress host rules. The default publishes only what has to be reachable from outside the cluster: `/webhook`, which GitHub calls. `/metrics` is unauthenticated unless `app.metricsToken` is set, and carries reconcile counts, policy-violation counts and GitHub rate-limit state; `/healthz` and `/readyz` are always unauthenticated. Widening a path to `/` puts all of them on the public hostname. Add `/api/` here only if operator scripts outside the cluster call `/api/reconcile` or `/api/check` — managed repositories need no workflow, since the App dry-runs pull requests from its webhooks — and set `oidc.audience` before you do. `/api/validate` is unauthenticated by design, and the other two are only as strong as the credential you configure. |
| ingress.tls | list | `[]` | TLS configuration |
| nameOverride | string | `""` | Override the chart name |
| networkPolicy.allowKubeDns | bool | `true` | Allow egress to kube-dns (UDP/TCP 53). Applies to whichever policy kinds are enabled. Required for any FQDN/external lookup to resolve. |
| networkPolicy.cilium.enabled | bool | `false` | Render a CiliumNetworkPolicy. |
| networkPolicy.cilium.extraEgress | list | `[]` | Free-form egress rules merged into the policy. |
| networkPolicy.cilium.extraIngress | list | `[]` | Free-form ingress rules merged into the policy. |
| networkPolicy.cilium.fqdns | list | `[]` | FQDNSelector entries allowed for egress on TCP 443. Each entry is a `matchName` or `matchPattern` map. Typical destinations for this app: api.github.com (GitHub REST API). |
| networkPolicy.cilium.fromEndpoints | list | `[]` | EndpointSelector entries allowed to reach the Service port. |
| networkPolicy.native.cidrs | list | `[]` | External CIDR ranges allowed for egress on TCP 443 (e.g. GitHub API). Operators must populate this for their environment. |
| networkPolicy.native.enabled | bool | `false` | Render a native NetworkPolicy. Sets policyTypes: [Ingress, Egress]; rules not listed are denied. |
| networkPolicy.native.extraEgress | list | `[]` | Free-form egress rules merged into the policy (NetworkPolicyEgressRule shape). |
| networkPolicy.native.extraIngress | list | `[]` | Free-form ingress rules merged into the policy (NetworkPolicyIngressRule shape). |
| networkPolicy.native.from | list | `[]` | NetworkPolicyPeer entries allowed to reach the Service port. Empty list means no in-cluster ingress is permitted. |
| nodeSelector | object | `{}` | Node selector |
| oidc.audience | string | `""` | Expected `aud` claim (`OIDC_AUDIENCE`). Setting it enables OIDC. It has no default on purpose: the audience is what stops a token minted for some other relying party on the same issuer from being replayed here, so choose a value and set the same one in the workflow requesting the token. |
| oidc.issuers | list | `[]` | Trusted issuers (`OIDC_ISSUERS`), rendered as a comma-separated list. Each must be `https`. Empty uses the binary's default, the GitHub Actions issuer. Setting issuers without `audience` is refused at render time, as it is by the binary at startup. |
| oidc.requireImmutableSubject | bool | `false` | Reject an Actions token whose `sub` omits the numeric owner and repository IDs (`OIDC_REQUIRE_IMMUTABLE_SUBJECT=1`). Numeric IDs survive a rename; names do not, so a repository renamed into a victim's old name cannot inherit its authorization. Requires workflows to mint tokens with immutable subject claims. |
| oidc.trustedJwksHosts | list | `[]` | Per-issuer JWKS host exceptions (`OIDC_TRUSTED_JWKS_HOSTS`), as `issuer=host[,host]` entries joined with spaces. The default pins JWKS discovery to the issuer's own host; add an entry only when an issuer genuinely serves its keys elsewhere. |
| pdb.enabled | bool | `true` | Create a PodDisruptionBudget. Recommended whenever replicaCount > 1 or autoscaling is enabled, so a node drain cannot evict every replica at once. |
| pdb.maxUnavailable | string | `nil` | Maximum number of pods that may be unavailable during a voluntary disruption. Set this OR minAvailable, not both. |
| pdb.minAvailable | int | `1` | Minimum number of pods that must remain available during a voluntary disruption. Mutually exclusive with maxUnavailable. Defaults to 1 when neither field is set. |
| podAnnotations | object | `{}` | Additional pod annotations |
| podLabels | object | `{}` | Additional pod labels |
| podMonitor.annotations | object | `{}` | Annotations for the PodMonitor |
| podMonitor.bearerTokenSecret | object | `{}` | Secret key selector (`name`, `key`) for the `/metrics` bearer token. Empty means automatic, as `serviceMonitor.bearerTokenSecret` describes; set it when the PodMonitor lives in another `namespace`. |
| podMonitor.enabled | bool | `false` | Whether to create a PodMonitor |
| podMonitor.honorLabels | bool | `false` | Honor labels |
| podMonitor.interval | string | `"30s"` | Scrape interval |
| podMonitor.labels | object | `{}` | Additional labels for the PodMonitor |
| podMonitor.metricRelabelings | list | `[]` | Metric relabeling configs |
| podMonitor.namespace | string | `""` | Namespace where the PodMonitor should be created (defaults to release namespace) |
| podMonitor.path | string | `"/metrics"` | Path to scrape metrics from |
| podMonitor.relabelings | list | `[]` | Relabeling configs |
| podMonitor.scrapeTimeout | string | `"10s"` | Scrape timeout |
| podSecurityContext.fsGroup | int | `10001` | Filesystem group |
| podSecurityContext.runAsGroup | int | `10001` | GID to run as |
| podSecurityContext.runAsNonRoot | bool | `true` | Require non-root user |
| podSecurityContext.runAsUser | int | `10001` | UID to run as |
| podSecurityContext.seccompProfile | object | `{"type":"RuntimeDefault"}` | Seccomp profile applied to all containers in the pod |
| probes.liveness.enabled | bool | `true` | Enable liveness probe |
| probes.liveness.failureThreshold | int | `3` | Failure threshold for liveness probe |
| probes.liveness.initialDelaySeconds | int | `10` | Initial delay before liveness probe starts |
| probes.liveness.periodSeconds | int | `30` | Period between liveness probes |
| probes.liveness.timeoutSeconds | int | `3` | Timeout for liveness probe |
| probes.readiness.enabled | bool | `true` | Enable readiness probe |
| probes.readiness.failureThreshold | int | `3` | Failure threshold for readiness probe |
| probes.readiness.initialDelaySeconds | int | `5` | Initial delay before readiness probe starts |
| probes.readiness.periodSeconds | int | `10` | Period between readiness probes |
| probes.readiness.timeoutSeconds | int | `3` | Timeout for readiness probe |
| probes.startup.enabled | bool | `true` | Enable startup probe |
| probes.startup.failureThreshold | int | `12` | Failure threshold for startup probe (12 × 5s = 60s window for boot) |
| probes.startup.initialDelaySeconds | int | `5` | Initial delay before startup probe starts |
| probes.startup.periodSeconds | int | `5` | Period between startup probes |
| probes.startup.timeoutSeconds | int | `3` | Timeout for startup probe |
| replicaCount | int | `2` | Number of replicas. Defaulted to 2 so a node drain or single-pod OOM does not drop the webhook receiver entirely. Override to 1 only for dev. Each replica groups drift checks in its own memory, so one burst of settings changes can be reported once per replica (README "Drift reports"). |
| resources | object | `{"limits":{"cpu":"200m","memory":"256Mi"},"requests":{"cpu":"50m","memory":"128Mi"}}` | Resource requests and limits |
| revisionHistoryLimit | int | `5` | Maximum number of old ReplicaSets retained for `kubectl rollout undo`. Higher = deeper rollback window but more etcd objects; lower = leaner cluster state but fewer rollback targets. Set to 0 to disable rollback entirely. The Kubernetes default is 10; 5 is a balance for this chart. |
| securityContext.allowPrivilegeEscalation | bool | `false` | Disallow privilege escalation |
| securityContext.capabilities.drop | list | `["ALL"]` | Linux capabilities to drop |
| securityContext.readOnlyRootFilesystem | bool | `true` | Read-only root filesystem |
| securityContext.seccompProfile | object | `{"type":"RuntimeDefault"}` | Seccomp profile for the container (overrides pod-level profile) |
| service.annotations | object | `{}` | Service annotations |
| service.port | int | `8080` | Service port |
| service.targetPort | int | `8080` | Container port the app listens on. The chart derives the binary's `ADDR` from this value, so the two cannot drift. |
| service.type | string | `"ClusterIP"` | Service type |
| serviceAccount.annotations | object | `{}` | Annotations to add to the service account |
| serviceAccount.automountServiceAccountToken | bool | `false` | Whether to automount the service account token |
| serviceAccount.create | bool | `true` | Whether to create a service account |
| serviceAccount.name | string | `""` | Name of the service account (defaults to fullname) |
| serviceMonitor.annotations | object | `{}` | Annotations for the ServiceMonitor |
| serviceMonitor.bearerTokenSecret | object | `{}` | Secret key selector (`name`, `key`) for the `/metrics` bearer token. Empty means automatic: the release's own Secret and token key whenever the pods require a token (`app.metricsToken`, or `app.existingSecretKeys.metricsToken`), and none otherwise. Set it when the monitor lives in another `namespace`: the Prometheus Operator reads the Secret from the monitor's namespace, so mirror it there and name it here. |
| serviceMonitor.enabled | bool | `false` | Whether to create a ServiceMonitor |
| serviceMonitor.honorLabels | bool | `false` | Honor labels |
| serviceMonitor.interval | string | `"30s"` | Scrape interval |
| serviceMonitor.labels | object | `{}` | Additional labels for the ServiceMonitor |
| serviceMonitor.metricRelabelings | list | `[]` | Metric relabeling configs |
| serviceMonitor.namespace | string | `""` | Namespace where the ServiceMonitor should be created (defaults to release namespace) |
| serviceMonitor.path | string | `"/metrics"` | Path to scrape metrics from |
| serviceMonitor.relabelings | list | `[]` | Relabeling configs |
| serviceMonitor.scrapeTimeout | string | `"10s"` | Scrape timeout |
| terminationGracePeriodSeconds | int | `30` | Pod terminationGracePeriodSeconds. Time the kubelet waits between SIGTERM and SIGKILL during pod shutdown. Must comfortably exceed in-flight webhook processing time so requests can complete before the container is killed. Setting this too low drops connections during rolling updates and node drains; setting it very high slows down voluntary disruptions but does not affect normal pod startup. A drift check still waiting for its 30-second quiet period when SIGTERM arrives is dropped, not finished, whatever this is. |
| tolerations | list | `[]` | Tolerations |
| topologySpreadConstraints | list | `[]` | Topology spread constraints |

## Ingress & Routing

GitHub must reach the webhook endpoint over the public internet. Expose the
service via Ingress or HTTPRoute.

Both default to publishing `/webhook` and nothing else. `/metrics` is
unauthenticated unless `app.metricsToken` is set (see
[Metrics authentication](#metrics-authentication)), and carries reconcile
counts, policy-violation counts and GitHub rate-limit state; `/healthz` and
`/readyz` are always unauthenticated. Widening a path to `/` puts all of them
on the public hostname. Add `/api/` only if operator scripts outside the
cluster call `/api/reconcile` or `/api/check`, and configure `oidc.audience`
before you do.

### Ingress (Traditional)

```bash
helm install repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --set app.existingSecret="my-repo-settings-creds" \
  --set ingress.enabled=true \
  --set ingress.className="nginx" \
  --set ingress.hosts[0].host="repo-settings.example.com"
```

### HTTPRoute (Gateway API)

Requires Gateway API CRDs.

```bash
helm install repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --set app.existingSecret="my-repo-settings-creds" \
  --set httproute.enabled=true \
  --set httproute.parentRefs[0].name="my-gateway" \
  --set httproute.hostnames[0]="repo-settings.example.com"
```

## Probes

Three probes work together:

| Probe | Path | Purpose |
| --- | --- | --- |
| startup | `/readyz` | Gates liveness and readiness until boot completes, so a slow start cannot trip a restart loop |
| liveness | `/healthz` | Restarts the pod if the process is wedged |
| readiness | `/readyz` | Drains the pod from the Service during shutdown, when `/readyz` starts returning 503 |

`/readyz` reports process readiness only. It does not check GitHub reachability
or policy availability, so a pod holding a revoked App credential still reports
ready and fails at reconcile time instead.

## Metrics authentication

`/metrics` listens on the same port as `/webhook`, so any pod that reaches the
Service can scrape it. Set `app.metricsToken` and the service answers `401`
to every scrape that does not send it as a Bearer token:

```bash
--set app.metricsToken="$(openssl rand -hex 32)"
```

The chart writes the token to its Secret as `METRICS_AUTH_TOKEN`, and the
ServiceMonitor, the PodMonitor and the metrics `helm test` send it on their
own. With `app.existingSecret`, add the token to that Secret and name its key
in `app.existingSecretKeys.metricsToken`; until that key is named, the chart
reads no token from it, so an existing Secret without that key keeps working.

The Prometheus Operator reads `bearerTokenSecret` from the monitor's own
namespace. When `serviceMonitor.namespace` or `podMonitor.namespace` is set,
copy the Secret there and point `serviceMonitor.bearerTokenSecret` or
`podMonitor.bearerTokenSecret` at the copy. Without a token, `/metrics` stays
open and the service logs a warning at start.

## Testing

After deploying, run the built-in Helm tests:

```bash
helm test repo-settings
```

The tests validate `/healthz`, `/readyz`, and (when monitoring is enabled)
`/metrics`, sending the metrics token when one is set.

## Upgrade

```bash
helm upgrade repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --set app.existingSecret="my-repo-settings-creds"
```

### To 0.1.0

Chart 0.1.0 runs repositories-settings 0.1.0. Two changes reach GitHub, not
the cluster:

- **The App needs a new permission.** The service reports the
  `repo-settings` check, which needs `checks: write` and the `check_run` and
  `check_suite` events. An App registered before 0.1.0 has neither: the pods
  start, pull requests keep the sticky comment but get no check, and the
  service logs `check run refused`. Add them before you upgrade, as
  [Upgrade an existing App](https://depthmark.github.io/repositories-settings/reference/github-app/#upgrade)
  shows.
- **Settings files are checked against stricter rules.** A file that 0.0.2
  accepted, such as one that lists the same team twice, now fails its pull
  request's check, and a push that carries it applies nothing. Point each
  file at its JSON Schema, as
  [Validate in your editor](https://depthmark.github.io/repositories-settings/get-started/validate-in-your-editor/)
  shows, to find most of these before you upgrade. The service's
  [changelog](https://github.com/Depthmark/repositories-settings/blob/main/CHANGELOG.md#010-2026-12-13)
  lists the change.

## Uninstall

```bash
helm uninstall repo-settings
```

## Features

- Multi-replica deployment with optional Horizontal Pod Autoscaling
- Startup, liveness, and readiness probes (`/healthz`, `/readyz`)
- Ingress support (Kubernetes API)
- HTTPRoute support (Gateway API)
- Hardened security context (non-root, read-only filesystem, dropped capabilities)
- Resource requests and limits with sensible defaults
- Prometheus metrics with ServiceMonitor / PodMonitor
- Supports either inline credentials or an existing Kubernetes Secret, with configurable key names
- Optional file-mounted private key (`PRIVATE_KEY_PATH`) instead of an environment variable
- OIDC or static-token authentication for the privileged `/api` routes
- Render-time validation mirroring the binary's startup checks, so a misconfiguration fails `helm install` instead of crash-looping
- ConfigMap checksum on the pod template, so a configuration change rolls the Deployment
- Optional NetworkPolicy and CiliumNetworkPolicy, and a PodDisruptionBudget
- Helm test hooks for deployment validation

## Security

The chart enforces security best practices:
- Runs as non-root user (UID 10001)
- Read-only root filesystem
- No privilege escalation
- Dropped Linux capabilities
- Probes for auto-recovery
- Credentials can be sourced from a pre-created Kubernetes Secret (no plaintext in values)
- Refuses to render without a webhook secret and an `/api` credential, rather than
  letting the service degrade to an anonymous GitHub client — an anonymous read of
  a private repository returns 404, which the loader treats as "unmanaged", so every
  PR check would pass with 0 diffs whether or not the settings actually match
- Ingress and HTTPRoute publish only `/webhook` by default, keeping `/metrics`
  off the public hostname
- Optional bearer token on `/metrics` (`app.metricsToken`), which the
  ServiceMonitor and PodMonitor send
