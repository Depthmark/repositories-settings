---
title: Quickstart
description: Install the chart into an empty namespace with the credentials of one GitHub App, and check that the release is ready for webhooks.
weight: 1
translationKey: helm-chart-quickstart
---

This page takes an empty namespace to a running repositories-settings release that GitHub can deliver webhooks to once you publish it.

**Audience:** a cluster operator with `helm` and `kubectl` access to a namespace.

**Goal:** two `Ready` pods that pass `helm test`.

## Prerequisites {#prerequisites}

1. Kubernetes 1.21 or later, which serves the `policy/v1` PodDisruptionBudget the chart renders by default, and Helm 3 or later.
2. A GitHub App registered from the service's manifest, with its App ID, its webhook secret and its private key as a PEM file. See [Register the App]({{< relref "/get-started/register-the-app" >}}).
3. A version from the [changelog](https://github.com/Depthmark/repositories-settings/blob/main/CHANGELOG.md), set as `CHART_VERSION` in your shell.

## Install {#install}

### 1. Create the namespace {#create-the-namespace}

```bash
kubectl create namespace repo-settings
```

### 2. Install the chart {#install-the-chart}

```bash
helm install repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --namespace repo-settings \
  --version "$CHART_VERSION" \
  --set app.appId="123456" \
  --set app.webhookSecret="$WEBHOOK_SECRET" \
  --set-file app.privateKey=./repo-settings.private-key.pem \
  --set oidc.audience="repo-settings"
```

The chart writes the three credentials into a Secret named after the release. Production installs keep the PEM out of Helm values with an existing Secret instead: see [Installation]({{< relref "installation#use-an-existing-secret" >}}).

`oidc.audience` is there because the service refuses to start without a credential for its `/api` routes, even when nothing calls them, and the chart refuses to render without one for the same reason. [Configuration]({{< relref "configuration#api-credentials" >}}) explains the choice between OIDC and a static token.

Always pass `--version`. Without it, Helm installs the newest published chart, and what you deploy depends on the day you ran the command.

## Check the release {#check-the-release}

Two pods reach `Running`, because `replicaCount` defaults to `2`:

```bash
kubectl get pods --namespace repo-settings
```

```text
NAME                             READY   STATUS    RESTARTS   AGE
repo-settings-7c9d8f6b5d-2xk4p   1/1     Running   0          40s
repo-settings-7c9d8f6b5d-q8m7z   1/1     Running   0          40s
```

Run the chart's tests. They start short-lived pods that call the Service from inside the cluster, and Helm deletes them when they pass:

```bash
helm test repo-settings --namespace repo-settings
```

`repo-settings-test-health` reads `/healthz` and `repo-settings-test-ready` reads `/readyz`. With a ServiceMonitor or PodMonitor enabled, `repo-settings-test-metrics` also reads `/metrics`.

## Limits {#limits}

- The chart never calls GitHub. A wrong App ID or a wrong private key shows up on the first webhook delivery, in the pod logs, not at install time.
- `/readyz` reports that the process is ready. It does not check that GitHub is reachable.
- The Service is `ClusterIP`, and no Ingress or HTTPRoute is rendered by default. GitHub cannot reach `/webhook` until you publish it.

## Next {#next}

- [Networking]({{< relref "networking" >}}) to publish `/webhook` and point the App's webhook URL at it.
- [Manage a repository]({{< relref "/get-started/manage-a-repository" >}}) to open the first settings pull request.
- [Values reference]({{< relref "values" >}}) for every value the chart accepts.
