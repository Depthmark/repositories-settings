---
title: Metrics
description: "Every Prometheus series repositories-settings exports on /metrics, with its type and labels."
translationKey: reference-metrics
weight: 6
---

The service exports the following metrics on `/metrics`. Validate existing
dashboards against these names and labels: no parity harness compared them
with the TypeScript service. [Monitoring](../../operations/monitoring/)
shows how to scrape them.

| Metric                       | Type      | Labels                       |
| ---------------------------- | --------- | ---------------------------- |
| `reconcile_total`            | counter   | `trigger`, `status`          |
| `reconcile_duration_seconds` | histogram | `trigger`                    |
| `applier_total`              | counter   | `resource`, `action`, `status` |
| `rate_limit_remaining`       | gauge     | `pool`                       |
| `queue_size`                 | gauge     | `priority`                   |
| `api_calls_total`            | counter   | `method`, `route`, `status` |
| `webhook_events_total`       | counter   | `event`, `action`            |
| `policy_violations_total`    | counter   | `severity`, `field`          |
| `pr_check_total`             | counter   | `result`: `success`, `neutral`, `failure`, one per `/api/check` call or completed `repo-settings` check run |
| `oidc_validations_total`     | counter   | `issuer`, `result`           |
| `api_authorizations_total`   | counter   | `kind`, `result`             |
| `repo_settings_drift_events_total` | counter | `event`, `result`: `checked`, `own_change`, `coalesced`, `unmanaged`, `ignored`, `no_repository`, `policy_blocked`, `failed`, `dropped` |
| `repo_settings_drift_detected_total` | counter | `resource`, the resource group |
