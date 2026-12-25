{{/*
Expand the name of the chart.
*/}}
{{- define "repo-settings.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "repo-settings.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "repo-settings.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "repo-settings.labels" -}}
helm.sh/chart: {{ include "repo-settings.chart" . }}
{{ include "repo-settings.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- with .Values.commonLabels }}
{{ toYaml . }}
{{- end }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "repo-settings.selectorLabels" -}}
app.kubernetes.io/name: {{ include "repo-settings.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use.
*/}}
{{- define "repo-settings.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "repo-settings.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
App secret name
*/}}
{{- define "repo-settings.secretName" -}}
{{- if .Values.app.existingSecret }}
{{- .Values.app.existingSecret }}
{{- else }}
{{- include "repo-settings.fullname" . }}
{{- end }}
{{- end }}

{{/*
Return the proper image name.
When `image.digest` is set, pin by digest (`repo@sha256:...`) and ignore the
tag — digest pinning is required by tools like cosign / Kyverno verifyImages
and is what `kubectl describe` ends up resolving to anyway.
*/}}
{{- define "repo-settings.image" -}}
{{- $repo := .Values.image.repository -}}
{{- if .Values.image.registry -}}
{{- $repo = printf "%s/%s" .Values.image.registry .Values.image.repository -}}
{{- end -}}
{{- if .Values.image.digest -}}
{{- printf "%s@%s" $repo .Values.image.digest -}}
{{- else -}}
{{- $tag := .Values.image.tag | default .Chart.AppVersion -}}
{{- printf "%s:%s" $repo $tag -}}
{{- end -}}
{{- end }}

{{/*
Name of the ConfigMap holding non-secret configuration.
*/}}
{{- define "repo-settings.configMapName" -}}
{{- printf "%s-config" (include "repo-settings.fullname" .) }}
{{- end }}

{{/*
Resolve the Secret key name for a logical credential.
Usage: include "repo-settings.secretKey" (dict "ctx" $ "key" "privateKey")
*/}}
{{- define "repo-settings.secretKey" -}}
{{- $keys := .ctx.Values.app.existingSecretKeys | default dict -}}
{{- $default := dict "appId" "APP_ID" "webhookSecret" "WEBHOOK_SECRET" "webhookSecretNext" "WEBHOOK_SECRET_NEXT" "privateKey" "PRIVATE_KEY" "apiToken" "API_TOKEN" "metricsToken" "METRICS_AUTH_TOKEN" -}}
{{- get $keys .key | default (get $default .key) -}}
{{- end }}

{{/*
Whether a logical credential is available in the Secret the Deployment reads.

With an existing Secret the chart cannot introspect its contents, so a key
counts as present unless the operator lists it in `existingSecretOptionalKeys`.
Getting this wrong in the other direction is what produces a pod stuck in
CreateContainerConfigError: a secretKeyRef to a key the Secret does not carry
blocks container creation outright rather than leaving the variable unset.

Keys the service learned after Secrets were already in use are opt-in
instead: they count as present only once `existingSecretKeys` names them, so
upgrading the chart never points a pod at a key an older Secret lacks.

With a chart-rendered Secret, presence follows from whether the value is set.

Usage: include "repo-settings.hasSecret" (dict "ctx" $ "key" "apiToken")
Returns a non-empty string when present.
*/}}
{{- define "repo-settings.hasSecret" -}}
{{- $app := .ctx.Values.app -}}
{{- if $app.existingSecret -}}
{{- $optIn := list "metricsToken" "webhookSecretNext" -}}
{{- $named := get ($app.existingSecretKeys | default dict) .key -}}
{{- if and (not (has .key ($app.existingSecretOptionalKeys | default list))) (or (not (has .key $optIn)) $named) -}}
true
{{- end -}}
{{- else -}}
{{- if get $app .key -}}
true
{{- end -}}
{{- end -}}
{{- end }}

{{/*
Absolute path the private key PEM is mounted at when app.privateKeyFile is
enabled. The file is named after the Secret key holding it, because that is
what Kubernetes projects a secret volume item as by default.
*/}}
{{- define "repo-settings.privateKeyPath" -}}
{{- $dir := .Values.app.privateKeyFile.mountPath | default "/etc/repo-settings/secrets" -}}
{{- printf "%s/%s" (trimSuffix "/" $dir) (include "repo-settings.secretKey" (dict "ctx" . "key" "privateKey")) -}}
{{- end }}

{{/*
The `bearerTokenSecret` of a ServiceMonitor endpoint or PodMonitor
podMetricsEndpoint. An explicit selector wins, for a monitor in another
namespace; otherwise the release's Secret and token key whenever the pods
require a token, and nothing when /metrics is open.
Usage: include "repo-settings.metricsBearerTokenSecret" (dict "ctx" $ "override" .Values.serviceMonitor.bearerTokenSecret)
*/}}
{{- define "repo-settings.metricsBearerTokenSecret" -}}
{{- if .override -}}
bearerTokenSecret:
  {{- toYaml .override | nindent 2 }}
{{- else if include "repo-settings.hasSecret" (dict "ctx" .ctx "key" "metricsToken") -}}
bearerTokenSecret:
  name: {{ include "repo-settings.secretName" .ctx }}
  key: {{ include "repo-settings.secretKey" (dict "ctx" .ctx "key" "metricsToken") }}
{{- end -}}
{{- end }}

{{/*
Render-time configuration checks.

The binary exits 1 on a missing credential rather than degrading to an
anonymous GitHub client, because anonymous reads of a private repository
return 404, the loader reads that as "unmanaged", and every PR check would
then pass with 0 diffs. A chart that renders a Deployment doomed to CrashLoop
just moves that failure somewhere less visible, so the same checks run here
and fail the install instead.
*/}}
{{- define "repo-settings.validateConfig" -}}
{{- $app := .Values.app -}}
{{- $cfg := .Values.config -}}
{{- $oidc := .Values.oidc -}}

{{/* Log level must be one the binary understands. */}}
{{- $levels := list "debug" "info" "warn" "error" -}}
{{- if not (has ($cfg.logLevel | toString | lower) $levels) -}}
{{- fail (printf "config.logLevel must be one of debug, info, warn, error (got %q)" $cfg.logLevel) -}}
{{- end -}}

{{/* DEFAULT_LANGUAGE is "en" or "fr", compared as is: the binary exits 1 on
anything else, "FR" included (ParseLanguage in internal/catalog). Empty
leaves the variable unset. */}}
{{- with $cfg.defaultLanguage -}}
{{- if not (has (. | toString) (list "en" "fr")) -}}
{{- fail (printf "config.defaultLanguage must be \"en\" or \"fr\" (got %q)" (. | toString)) -}}
{{- end -}}
{{- end -}}

{{/* Unknown resource keys are ignored by the binary with a warning. Failing
here instead is deliberate: a typo in a deny-set silently leaves a
high-blast-radius lane enabled, which is the direction that hurts. */}}
{{- $known := list "repository" "teams" "rulesets" "environments" "webhooks" "autolinks" "actions" "security" "pages" "secrets" "variables" "deploy_keys" "custom_properties" "collaborators" "branches" -}}
{{- range $app.disabledResources -}}
{{- $norm := . | toString | replace "-" "_" | lower -}}
{{- if not (has $norm $known) -}}
{{- fail (printf "app.disabledResources contains unknown key %q — the binary would ignore it and leave that lane enabled. Valid keys: %s" . (join ", " $known)) -}}
{{- end -}}
{{- end -}}

{{/* Secret key overrides must name keys the chart knows how to wire. */}}
{{- $logical := list "appId" "webhookSecret" "privateKey" "apiToken" "metricsToken" "webhookSecretNext" -}}
{{- range $k, $v := ($app.existingSecretKeys | default dict) -}}
{{- if not (has $k $logical) -}}
{{- fail (printf "app.existingSecretKeys.%s is not a credential this chart wires. Valid entries: %s" $k (join ", " $logical)) -}}
{{- end -}}
{{- end -}}
{{- range ($app.existingSecretOptionalKeys | default list) -}}
{{- if not (has . $logical) -}}
{{- fail (printf "app.existingSecretOptionalKeys contains %q, which is not a credential this chart wires. Valid entries: %s" . (join ", " $logical)) -}}
{{- end -}}
{{- end -}}

{{/* OIDC issuers without an audience are refused by the binary at startup:
an issuer list alone would accept a token minted for any relying party. */}}
{{- if and $oidc.issuers (not $oidc.audience) -}}
{{- fail "oidc.issuers is set but oidc.audience is not — a token minted for any audience on those issuers would be accepted. Set oidc.audience." -}}
{{- end -}}
{{- range $oidc.issuers -}}
{{- if not (hasPrefix "https://" .) -}}
{{- fail (printf "oidc.issuers entry %q must use https — issuer identity is only as trustworthy as the transport its JWKS is fetched over" .) -}}
{{- end -}}
{{- end -}}
{{- range $oidc.trustedJwksHosts -}}
{{- if not (contains "=" (. | toString)) -}}
{{- fail (printf "oidc.trustedJwksHosts entry %q must be shaped \"issuer=host[,host]\"" .) -}}
{{- end -}}
{{- end -}}

{{/* ORG_ADMIN_REPO is "owner/name" or a bare "name"; the binary fails
startup on anything else. */}}
{{- if $cfg.orgAdminRepo -}}
{{- $parts := splitList "/" ($cfg.orgAdminRepo | toString) -}}
{{- if gt (len $parts) 2 -}}
{{- fail (printf "config.orgAdminRepo must be \"owner/name\" or a bare \"name\" (got %q)" $cfg.orgAdminRepo) -}}
{{- end -}}
{{- range $parts -}}
{{- if not . -}}
{{- fail (printf "config.orgAdminRepo has an empty path segment (got %q)" $cfg.orgAdminRepo) -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{/* Credential requirements, skipped only when the operator has explicitly
opted out via ALLOW_UNAUTHENTICATED. */}}
{{- if not $cfg.allowUnauthenticated -}}
{{- if not (include "repo-settings.hasSecret" (dict "ctx" . "key" "appId")) -}}
{{- fail "a GitHub App ID is required: set app.appId, or app.existingSecret holding the APP_ID key (config.allowUnauthenticated opts out for dev)" -}}
{{- end -}}
{{- if not (include "repo-settings.hasSecret" (dict "ctx" . "key" "privateKey")) -}}
{{- fail "a GitHub App private key is required: set app.privateKey, or app.existingSecret holding the PRIVATE_KEY key (config.allowUnauthenticated opts out for dev)" -}}
{{- end -}}
{{- if not (or $oidc.audience (include "repo-settings.hasSecret" (dict "ctx" . "key" "apiToken"))) -}}
{{- fail "a privileged API credential is required: set oidc.audience for repository-scoped workflow tokens (recommended), or app.apiToken for a static secret (config.allowUnauthenticated opts out for dev)" -}}
{{- end -}}
{{- end -}}

{{/* The webhook secret has no opt-out: the binary refuses to start without
WEBHOOK_SECRET even under ALLOW_UNAUTHENTICATED, because /webhook verifies
every delivery (buildWebhookVerifier in cmd/repo-settings/main.go). */}}
{{- if not (include "repo-settings.hasSecret" (dict "ctx" . "key" "webhookSecret")) -}}
{{- fail "a webhook secret is required, even with config.allowUnauthenticated, or the service refuses to start: set app.webhookSecret, or app.existingSecret holding the WEBHOOK_SECRET key" -}}
{{- end -}}

{{/* A Gateway API rule with no matches matches every path, which would
publish the unauthenticated /metrics endpoint on the Gateway. */}}
{{- if .Values.httproute.enabled -}}
{{- if not .Values.httproute.parentRefs -}}
{{- fail "httproute.enabled requires httproute.parentRefs — an HTTPRoute with no parent is never attached to a Gateway" -}}
{{- end -}}
{{- if not .Values.httproute.paths -}}
{{- fail "httproute.paths may not be empty — Gateway API reads a rule with no matches as matching every path, which would publish the unauthenticated /metrics endpoint" -}}
{{- end -}}
{{- end -}}

{{/* PodDisruptionBudget fields are mutually exclusive; the API server
rejects a PDB carrying both. */}}
{{- if .Values.pdb.enabled -}}
{{- $min := .Values.pdb.minAvailable -}}
{{- $max := .Values.pdb.maxUnavailable -}}
{{- if and (not (kindIs "invalid" $min)) (not (kindIs "invalid" $max)) -}}
{{- fail "pdb.minAvailable and pdb.maxUnavailable are mutually exclusive — set one and leave the other null" -}}
{{- end -}}
{{- end -}}
{{- end }}
