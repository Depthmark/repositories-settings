---
title: Métriques
description: "Chaque série Prometheus que repositories-settings exporte sur /metrics, avec son type et ses étiquettes."
translationKey: reference-metrics
weight: 6
---

Le service exporte les métriques suivantes sur `/metrics`. Validez les
tableaux de bord existants contre ces noms et ces étiquettes : aucun banc de
parité ne les a comparés à ceux du service TypeScript.
[Supervision](../../operations/monitoring/) montre comment les collecter.

| Métrique                     | Type      | Étiquettes                   |
| ---------------------------- | --------- | ---------------------------- |
| `reconcile_total`            | counter   | `trigger`, `status`          |
| `reconcile_duration_seconds` | histogram | `trigger`                    |
| `applier_total`              | counter   | `resource`, `action`, `status` |
| `rate_limit_remaining`       | gauge     | `pool`                       |
| `queue_size`                 | gauge     | `priority`                   |
| `api_calls_total`            | counter   | `method`, `route`, `status` |
| `webhook_events_total`       | counter   | `event`, `action`            |
| `policy_violations_total`    | counter   | `severity`, `field`          |
| `pr_check_total`             | counter   | `result` : `success`, `neutral`, `failure`, un par appel à `/api/check` ou par vérification `repo-settings` terminée |
| `oidc_validations_total`     | counter   | `issuer`, `result`           |
| `api_authorizations_total`   | counter   | `kind`, `result`             |
| `repo_settings_drift_events_total` | counter | `event`, `result` : `checked`, `own_change`, `coalesced`, `unmanaged`, `ignored`, `no_repository`, `policy_blocked`, `failed`, `dropped` |
| `repo_settings_drift_detected_total` | counter | `resource`, le groupe de ressources |
