---
title: Monitoring
description: What each probe checks, how to require a token on /metrics, and how to scrape it with a ServiceMonitor or a PodMonitor.
weight: 7
translationKey: helm-chart-monitoring
---

The service exposes its health on `/healthz` and `/readyz` and its metrics on `/metrics`, on the same port as `/webhook`. This page covers what the chart wires for each. The series themselves are listed in [Metrics]({{< relref "/reference/metrics" >}}), and the drift alerts in [Monitoring]({{< relref "/operations/monitoring#drift-alerts" >}}).

## Probes {#probes}

| Probe | Path | Purpose |
| --- | --- | --- |
| startup | `/readyz` | Holds the other two until the process has started, so a slow start cannot trigger a restart loop |
| liveness | `/healthz` | Restarts the container when the process stops answering |
| readiness | `/readyz` | Removes the pod from the Service during shutdown, when `/readyz` starts answering `503` |

`/readyz` reports that the process is ready. It does not check GitHub or the admin repository, so a pod holding a revoked App key still reports ready and fails when it reconciles. Watch `reconcile_total` by `status` for that.

## Require a token on /metrics {#require-a-token-on-metrics}

Any pod that reaches the Service can read `/metrics` until you set a token. Set `app.metricsToken`, and the service answers `401` to every scrape without it:

```bash
openssl rand -hex 32
```

```yaml
app:
  metricsToken: 3f9c0a7e5b2d4c6f8a1b0e9d7c5a3f1e2b4d6c8a0f9e7d5c3b1a2f4e6d8c0b9a
```

The chart writes the token into its Secret as `METRICS_AUTH_TOKEN`, and the ServiceMonitor, the PodMonitor and the metrics test send it on their own. With `app.existingSecret`, add the token to that Secret and name its key in `app.existingSecretKeys.metricsToken`. Until that key is named, the chart reads no token from the Secret, so a Secret made before the token existed keeps working.

Without a token, `/metrics` stays open and the service logs a warning when it starts.

## Scrape with the Prometheus Operator {#scrape-with-the-prometheus-operator}

Enable one of the two monitors. Both need the Prometheus Operator CRDs, and both scrape `/metrics` every 30 seconds by default:

```yaml
serviceMonitor:
  enabled: true
  labels:
    release: kube-prometheus-stack
```

`labels` carries the label your Prometheus selects monitors by. A ServiceMonitor scrapes through the Service; a PodMonitor scrapes each pod directly, without one.

The Prometheus Operator reads the token's Secret from the monitor's own namespace. When `serviceMonitor.namespace` or `podMonitor.namespace` moves the monitor away from the release, copy the Secret there and point `serviceMonitor.bearerTokenSecret` or `podMonitor.bearerTokenSecret` at the copy:

```yaml
serviceMonitor:
  enabled: true
  namespace: monitoring
  bearerTokenSecret:
    name: repo-settings-metrics
    key: METRICS_AUTH_TOKEN
```

## Check it with helm test {#check-it-with-helm-test}

```bash
helm test repo-settings --namespace repo-settings
```

With a monitor enabled, `repo-settings-test-metrics` reads `/metrics` from inside the cluster and fails on an HTTP error. When the pods require a token, it sends the token, and also fails if `/metrics` answers a request without it. A pod that has not reconciled anything yet answers with an empty body, which passes. The two other tests read `/healthz` and `/readyz`.
