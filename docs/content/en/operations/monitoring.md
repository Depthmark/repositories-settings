---
title: Monitoring
description: "Protect /metrics with a bearer token, scrape it with Prometheus, and alert on settings drift."
translationKey: operations-monitoring
weight: 2
---

`/metrics` shares `ADDR` with `/webhook` and `/api`, so any pod that
reaches the service can scrape it. Set `METRICS_AUTH_TOKEN` and the
endpoint answers only a scrape that sends it as a Bearer token, as
github-sts does; Prometheus reads the token from a file:

```yaml
scrape_configs:
  - job_name: repo-settings
    authorization:
      type: Bearer
      credentials_file: /etc/prometheus/secrets/repo-settings/metrics-auth-token
    static_configs:
      - targets: ["repo-settings.repo-settings.svc:8080"]
```

`/healthz` and `/readyz` stay open: they answer only `{"status":"ok"}` or
`{"status":"draining"}`, and the chart's Ingress does not route them.

[Metrics](../../reference/metrics/) lists every series the service exports.

## Drift alerts {#drift-alerts}

An alert on drift, and one on checks that cannot run:

```yaml
- alert: RepoSettingsDriftDetected
  expr: increase(repo_settings_drift_detected_total[15m]) > 0
  labels: {severity: warning}
  annotations:
    summary: "A {{ $labels.resource }} setting was changed outside repo-settings; the log line `settings drift` names the repository and the sender."
- alert: RepoSettingsDriftChecksFailing
  expr: increase(repo_settings_drift_events_total{result="failed"}[30m]) > 0
  labels: {severity: warning}
```

[Settings drift](../../concepts/drift/) explains when a check runs.
