---
title: Installation
description: Install from the OCI package or from source, read the credentials from an existing Secret, mount the private key as a file, and pin the image by digest.
weight: 2
translationKey: helm-chart-installation
---

Each pattern below starts from the prerequisites of the [Quickstart]({{< relref "quickstart" >}}): a namespace, a registered GitHub App, and its App ID, webhook secret and private key.

## Install from the OCI package {#install-from-the-oci-package}

The chart is an OCI artifact. There is no chart repository to add and no `helm repo update` step.

```bash
helm install repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --namespace repo-settings \
  --version "$CHART_VERSION" \
  --values values.yaml
```

Read a version's defaults, or render it against your values, without installing it:

```bash
helm show values oci://ghcr.io/depthmark/charts/repo-settings --version "$CHART_VERSION"
helm template repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --version "$CHART_VERSION" --values values.yaml
```

## Install from source {#install-from-source}

Install from a clone to test an unreleased change:

```bash
git clone https://github.com/Depthmark/repositories-settings.git
helm install repo-settings repositories-settings/deploy/helm/repo-settings \
  --namespace repo-settings \
  --values values.yaml
```

## Use an existing Secret {#use-an-existing-secret}

By default the chart renders a Secret from `app.appId`, `app.webhookSecret` and `app.privateKey`, so the PEM passes through your values, your CI logs and `helm get values`. Create the Secret yourself instead, or have External Secrets Operator, Vault Secrets Operator or Sealed Secrets create it, and name it in `app.existingSecret`:

```bash
kubectl create secret generic repo-settings-credentials \
  --namespace repo-settings \
  --from-literal=APP_ID="123456" \
  --from-literal=WEBHOOK_SECRET="$WEBHOOK_SECRET" \
  --from-file=PRIVATE_KEY=./repo-settings.private-key.pem
```

```yaml
# values.yaml
app:
  existingSecret: repo-settings-credentials
oidc:
  audience: repo-settings
```

The chart reads the keys `APP_ID`, `WEBHOOK_SECRET` and `PRIVATE_KEY`. When your Secret uses other names, map them in `app.existingSecretKeys`; the chart never renames a key inside a Secret it does not own.

A `secretKeyRef` to a key the Secret lacks stops the pod with `CreateContainerConfigError`. The chart therefore wires only the keys it expects to find:

| Key | Wired when |
| --- | --- |
| `appId`, `webhookSecret`, `privateKey` | Always, unless listed in `app.existingSecretOptionalKeys` |
| `apiToken` | Only once you remove it from `app.existingSecretOptionalKeys`, which lists it by default |
| `metricsToken`, `webhookSecretNext` | Only once `app.existingSecretKeys` names their key, so a Secret made before these keys existed keeps working |

To use a static `/api` token from the Secret, add an `API_TOKEN` key and set `existingSecretOptionalKeys: []` in your values file.

## Mount the private key as a file {#mount-the-private-key-as-a-file}

By default the PEM reaches the container in the `PRIVATE_KEY` environment variable, which anything that can read `/proc/1/environ` or a crash dump can also read. Set `app.privateKeyFile.enabled` to mount it read-only instead:

```yaml
app:
  existingSecret: repo-settings-credentials
  privateKeyFile:
    enabled: true
```

The pod then gets `PRIVATE_KEY_PATH=/etc/repo-settings/secrets/PRIVATE_KEY` and no `PRIVATE_KEY`. The file is named after the Secret key that holds the PEM, and `app.privateKeyFile.mountPath` moves its directory.

## Pin the image {#pin-the-image}

The image tag defaults to the chart's `appVersion`. A tag can be pushed again; a digest cannot. Pin the digest in production, and the kubelet, cosign and admission policies all see the same bytes:

```bash
crane digest "ghcr.io/depthmark/repositories-settings:$CHART_VERSION"
```

```yaml
image:
  digest: sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
```

With `image.digest` set, the chart renders `repository@digest` and ignores `image.tag`.

To pull from a mirror, set `image.registry` and `image.repository`, and list the pull Secret in `imagePullSecrets`:

```yaml
image:
  registry: registry.example.com
  repository: mirror/repositories-settings
imagePullSecrets:
  - name: registry-example-com
```
