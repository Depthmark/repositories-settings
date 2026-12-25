---
title: Values reference
description: Every value the repo-settings chart accepts, with its default and what it changes.
weight: 4
translationKey: helm-chart-values
---

This page lists every value of the chart. It is checked against the chart's values on every pull request, so a value listed here exists in the chart, and a value the chart accepts is listed here.

Read the defaults of a released version with `helm show values oci://ghcr.io/depthmark/charts/repo-settings --version "$CHART_VERSION"`.

<!-- values:begin -->

## App credentials {#app}

Written into the release's Secret, or read from `app.existingSecret`. See [Installation]({{< relref "installation#use-an-existing-secret" >}}).

| Value | Default | Description |
| --- | --- | --- |
| `app.apiToken` | `""` | Static bearer token for the `/api` routes (`API_TOKEN`). Not scoped to a repository; prefer `oidc.audience`. |
| `app.appId` | `""` | GitHub App ID (`APP_ID`). Required unless `config.allowUnauthenticated`. |
| `app.disabledResources` | `[]` | Kinds of settings the service refuses whatever a repository asks (`DISABLED_RESOURCES`). See [Configuration]({{< relref "configuration#disabled-resources" >}}). |
| `app.existingSecret` | `""` | Name of an existing Secret to read the credentials from, instead of rendering one from `appId`, `webhookSecret` and `privateKey`. |
| `app.existingSecretKeys` | see the rows below | Key names the Deployment reads in `existingSecret`. |
| `app.existingSecretKeys.apiToken` | `"API_TOKEN"` | Key holding the static `/api` token. |
| `app.existingSecretKeys.appId` | `"APP_ID"` | Key holding the App ID. |
| `app.existingSecretKeys.metricsToken` | `""` | Key holding the `/metrics` token. Empty wires nothing, so a Secret made before the token existed keeps working. |
| `app.existingSecretKeys.privateKey` | `"PRIVATE_KEY"` | Key holding the private key PEM. |
| `app.existingSecretKeys.webhookSecret` | `"WEBHOOK_SECRET"` | Key holding the webhook secret. |
| `app.existingSecretKeys.webhookSecretNext` | `""` | Key holding the second webhook secret during a rotation. Empty wires nothing. |
| `app.existingSecretOptionalKeys` | `["apiToken"]` | Keys `existingSecret` does not hold, which the chart must not wire. A reference to a missing key stops the pod with `CreateContainerConfigError`. |
| `app.metricsToken` | `""` | Bearer token `GET /metrics` requires (`METRICS_AUTH_TOKEN`). Empty leaves `/metrics` open. The monitors and the metrics test send it. |
| `app.privateKey` | `""` | The App's private key PEM (`PRIVATE_KEY`). Required unless `config.allowUnauthenticated`. Prefer `existingSecret` in production. |
| `app.privateKeyFile` | see the rows below | Mount the private key as a file and pass `PRIVATE_KEY_PATH` instead of `PRIVATE_KEY`. |
| `app.privateKeyFile.enabled` | `false` | Project the PEM into the container as a read-only file. |
| `app.privateKeyFile.mountPath` | `"/etc/repo-settings/secrets"` | Directory the Secret is mounted at. The file is named after the Secret key holding the PEM. |
| `app.slug` | `"repo-settings"` | The App's slug (`APP_SLUG`), which pull request commands such as `@repo-settings apply` must mention. |
| `app.webhookSecret` | `""` | Webhook secret (`WEBHOOK_SECRET`). `/webhook` refuses every delivery without a valid signature. Required in every configuration. |
| `app.webhookSecretNext` | `""` | A second webhook secret (`WEBHOOK_SECRET_NEXT`), accepted beside `webhookSecret` while the secret rotates. See [Upgrade]({{< relref "upgrade#rotate-the-webhook-secret" >}}). |

## Service settings {#service-settings}

Written into the ConfigMap. Changing one rolls the pods. See [Configuration]({{< relref "configuration" >}}).

| Value | Default | Description |
| --- | --- | --- |
| `config.allowUnauthenticated` | `false` | Accept missing credentials (`ALLOW_UNAUTHENTICATED=1`), for local development only. `app.webhookSecret` stays required. |
| `config.defaultLanguage` | `""` | Language of the bot (`DEFAULT_LANGUAGE`): `en` or `fr`, lowercase. Empty leaves the service's default, `en`. |
| `config.extra` | `{}` | Extra ConfigMap entries, passed to the pod as environment variables. Values are stringified. |
| `config.githubApiUrl` | `"https://api.github.com"` | GitHub REST API base URL (`GITHUB_API_URL`). Override for GitHub Enterprise Server. |
| `config.logLevel` | `"info"` | Log level (`LOG_LEVEL`): `debug`, `info`, `warn` or `error`. |
| `config.orgAdminRepo` | `""` | Admin repository (`ORG_ADMIN_REPO`) holding org defaults and the admin policy. `owner/name`, or a bare `name` resolved in each target's owner. |
| `oidc.audience` | `""` | Expected `aud` claim (`OIDC_AUDIENCE`). Setting it turns OIDC on. Use the same value in the workflow that requests the token. |
| `oidc.issuers` | `[]` | Trusted issuers (`OIDC_ISSUERS`), each `https`. Empty uses the GitHub Actions issuer. Requires `audience`. |
| `oidc.requireImmutableSubject` | `false` | Refuse a token whose subject lacks the numeric owner and repository IDs (`OIDC_REQUIRE_IMMUTABLE_SUBJECT=1`). |
| `oidc.trustedJwksHosts` | `[]` | Per-issuer JWKS host exceptions (`OIDC_TRUSTED_JWKS_HOSTS`), as `issuer=host[,host]` entries. |

## Image and names {#image}

See [Installation]({{< relref "installation#pin-the-image" >}}) to pin the digest.

| Value | Default | Description |
| --- | --- | --- |
| `fullnameOverride` | `""` | Replace the full object name. |
| `image.digest` | `""` | Image digest, `sha256:<hex>`. When set, the chart renders `repository@digest`. Pin it in production. |
| `image.pullPolicy` | `"IfNotPresent"` | Image pull policy. |
| `image.registry` | `"ghcr.io"` | Image registry. |
| `image.repository` | `"depthmark/repositories-settings"` | Image repository. |
| `image.tag` | `""` | Image tag. Empty uses the chart's `appVersion`. Ignored when `digest` is set. |
| `imagePullSecrets` | `[]` | Secrets for pulling the image from a private registry. |
| `nameOverride` | `""` | Replace the chart name in object names. |

## Workload {#workload}

The Deployment, its scaling and its disruption budget.

| Value | Default | Description |
| --- | --- | --- |
| `affinity` | `{}` | Affinity rules. |
| `autoscaling.behavior` | `{}` | The autoscaling/v2 `behavior` block, to slow scaling during a webhook burst. |
| `autoscaling.enabled` | `false` | Render a HorizontalPodAutoscaler. |
| `autoscaling.maxReplicas` | `10` | Maximum replicas. |
| `autoscaling.minReplicas` | `2` | Minimum replicas. |
| `autoscaling.targetCPUUtilizationPercentage` | `80` | Target CPU use, in percent. |
| `commonLabels` | `{}` | Labels added to every object. |
| `extraEnv` | `[]` | Extra container environment variables. |
| `extraVolumeMounts` | `[]` | Extra container volume mounts. |
| `extraVolumes` | `[]` | Extra pod volumes. |
| `nodeSelector` | `{}` | Node selector. |
| `pdb.enabled` | `true` | Render a PodDisruptionBudget, so a node drain cannot evict every replica at once. |
| `pdb.maxUnavailable` | `nil` | Pods that may be unavailable during a voluntary disruption. Set this or `minAvailable`. |
| `pdb.minAvailable` | `1` | Pods that must stay available during a voluntary disruption. Set this or `maxUnavailable`. |
| `podAnnotations` | `{}` | Extra pod annotations. |
| `podLabels` | `{}` | Extra pod labels. |
| `replicaCount` | `2` | Number of replicas. Two keep the webhook receiver up through a node drain. Each replica checks drift on its own. |
| `resources` | `{"limits":{"cpu":"200m","memory":"256Mi"},"requests":{"cpu":"50m","memory":"128Mi"}}` | Container resource requests and limits. |
| `revisionHistoryLimit` | `5` | Old ReplicaSets kept for `kubectl rollout undo`. |
| `terminationGracePeriodSeconds` | `30` | Seconds between `SIGTERM` and `SIGKILL`. Must exceed the time an in-flight webhook takes. |
| `tolerations` | `[]` | Tolerations. |
| `topologySpreadConstraints` | `[]` | Topology spread constraints. |

## Probes {#probes}

See [Monitoring]({{< relref "monitoring#probes" >}}) for what each probe checks.

| Value | Default | Description |
| --- | --- | --- |
| `probes.liveness.enabled` | `true` | Enable the liveness probe. |
| `probes.liveness.failureThreshold` | `3` | Failures in a row before the probe fails. |
| `probes.liveness.initialDelaySeconds` | `10` | Seconds before the first probe. |
| `probes.liveness.periodSeconds` | `30` | Seconds between probes. |
| `probes.liveness.timeoutSeconds` | `3` | Seconds before a probe times out. |
| `probes.readiness.enabled` | `true` | Enable the readiness probe. |
| `probes.readiness.failureThreshold` | `3` | Failures in a row before the probe fails. |
| `probes.readiness.initialDelaySeconds` | `5` | Seconds before the first probe. |
| `probes.readiness.periodSeconds` | `10` | Seconds between probes. |
| `probes.readiness.timeoutSeconds` | `3` | Seconds before a probe times out. |
| `probes.startup.enabled` | `true` | Enable the startup probe. |
| `probes.startup.failureThreshold` | `12` | Failures in a row before the probe fails: 12 times 5 seconds gives the process 60 seconds to start. |
| `probes.startup.initialDelaySeconds` | `5` | Seconds before the first probe. |
| `probes.startup.periodSeconds` | `5` | Seconds between probes. |
| `probes.startup.timeoutSeconds` | `3` | Seconds before a probe times out. |

## Security {#security}

The defaults run the container as UID 10001, read-only, with every capability dropped.

| Value | Default | Description |
| --- | --- | --- |
| `podSecurityContext.fsGroup` | `10001` | Group that owns mounted volumes. |
| `podSecurityContext.runAsGroup` | `10001` | GID the pod runs as. |
| `podSecurityContext.runAsNonRoot` | `true` | Refuse to run as root. |
| `podSecurityContext.runAsUser` | `10001` | UID the pod runs as. |
| `podSecurityContext.seccompProfile` | `{"type":"RuntimeDefault"}` | Seccomp profile for every container of the pod. |
| `securityContext.allowPrivilegeEscalation` | `false` | Allow privilege escalation. |
| `securityContext.capabilities.drop` | `["ALL"]` | Linux capabilities to drop. |
| `securityContext.readOnlyRootFilesystem` | `true` | Mount the root filesystem read-only. |
| `securityContext.seccompProfile` | `{"type":"RuntimeDefault"}` | Seccomp profile for the container, over the pod's. |
| `serviceAccount.annotations` | `{}` | ServiceAccount annotations. |
| `serviceAccount.automountServiceAccountToken` | `false` | Mount a Kubernetes API token. The service never calls the Kubernetes API. |
| `serviceAccount.create` | `true` | Render a ServiceAccount. |
| `serviceAccount.name` | `""` | ServiceAccount name. Empty uses the release's full name. |

## Networking {#networking}

See [Networking]({{< relref "networking" >}}) to publish `/webhook` and restrict traffic.

| Value | Default | Description |
| --- | --- | --- |
| `httproute.annotations` | `{}` | HTTPRoute annotations. |
| `httproute.enabled` | `false` | Render a Gateway API HTTPRoute. |
| `httproute.hostnames` | `[]` | Hostnames to route. |
| `httproute.parentRefs` | `[]` | Gateways to attach to: `name`, `kind`, `group`, `namespace`, `sectionName`. |
| `httproute.paths` | `[{"path":"/webhook","type":"PathPrefix"}]` | Path matches. May not be empty, because a rule without matches routes every path. |
| `ingress.annotations` | `{}` | Ingress annotations. |
| `ingress.className` | `""` | Ingress class name. |
| `ingress.enabled` | `false` | Render an Ingress. |
| `ingress.hosts` | `[{"host":"repo-settings.example.com","paths":[{"path":"/webhook","pathType":"Prefix"}]}]` | Host rules. The default publishes `/webhook` only. |
| `ingress.tls` | `[]` | TLS configuration. |
| `networkPolicy.allowKubeDns` | `true` | Allow egress to kube-dns on port 53, in whichever policy is enabled. |
| `networkPolicy.cilium.enabled` | `false` | Render a CiliumNetworkPolicy. |
| `networkPolicy.cilium.extraEgress` | `[]` | Extra egress rules, merged into the policy. |
| `networkPolicy.cilium.extraIngress` | `[]` | Extra ingress rules, merged into the policy. |
| `networkPolicy.cilium.fqdns` | `[]` | Names allowed on TCP 443, as `matchName` or `matchPattern`, such as `api.github.com`. |
| `networkPolicy.cilium.fromEndpoints` | `[]` | Endpoints allowed to reach the Service port. |
| `networkPolicy.native.cidrs` | `[]` | CIDR ranges allowed on TCP 443, such as GitHub's. |
| `networkPolicy.native.enabled` | `false` | Render a NetworkPolicy for ingress and egress. Traffic it does not list is denied. |
| `networkPolicy.native.extraEgress` | `[]` | Extra egress rules, merged into the policy. |
| `networkPolicy.native.extraIngress` | `[]` | Extra ingress rules, merged into the policy. |
| `networkPolicy.native.from` | `[]` | Peers allowed to reach the Service port. Empty allows none. |
| `service.annotations` | `{}` | Service annotations. |
| `service.port` | `8080` | Service port. |
| `service.targetPort` | `8080` | Container port. The chart derives the service's `ADDR` from it. |
| `service.type` | `"ClusterIP"` | Service type. |

## Monitoring {#monitoring}

Both need the Prometheus Operator CRDs. See [Monitoring]({{< relref "monitoring" >}}).

| Value | Default | Description |
| --- | --- | --- |
| `podMonitor.annotations` | `{}` | PodMonitor annotations. |
| `podMonitor.bearerTokenSecret` | `{}` | Secret and key of the `/metrics` token. Empty uses the release's own whenever the pods require one; set it when the PodMonitor lives in another namespace. |
| `podMonitor.enabled` | `false` | Render a PodMonitor. |
| `podMonitor.honorLabels` | `false` | Keep the scraped labels when they clash with the target's. |
| `podMonitor.interval` | `"30s"` | Scrape interval. |
| `podMonitor.labels` | `{}` | Extra labels on the PodMonitor, such as the one your Prometheus selects. |
| `podMonitor.metricRelabelings` | `[]` | Relabeling rules applied to the scraped series. |
| `podMonitor.namespace` | `""` | Namespace of the PodMonitor. Empty uses the release's. |
| `podMonitor.path` | `"/metrics"` | Path to scrape. |
| `podMonitor.relabelings` | `[]` | Relabeling rules applied before the scrape. |
| `podMonitor.scrapeTimeout` | `"10s"` | Scrape timeout. |
| `serviceMonitor.annotations` | `{}` | ServiceMonitor annotations. |
| `serviceMonitor.bearerTokenSecret` | `{}` | Secret and key of the `/metrics` token. Empty uses the release's own whenever the pods require one; set it when the ServiceMonitor lives in another namespace. |
| `serviceMonitor.enabled` | `false` | Render a ServiceMonitor. |
| `serviceMonitor.honorLabels` | `false` | Keep the scraped labels when they clash with the target's. |
| `serviceMonitor.interval` | `"30s"` | Scrape interval. |
| `serviceMonitor.labels` | `{}` | Extra labels on the ServiceMonitor, such as the one your Prometheus selects. |
| `serviceMonitor.metricRelabelings` | `[]` | Relabeling rules applied to the scraped series. |
| `serviceMonitor.namespace` | `""` | Namespace of the ServiceMonitor. Empty uses the release's. |
| `serviceMonitor.path` | `"/metrics"` | Path to scrape. |
| `serviceMonitor.relabelings` | `[]` | Relabeling rules applied before the scrape. |
| `serviceMonitor.scrapeTimeout` | `"10s"` | Scrape timeout. |

<!-- values:end -->
