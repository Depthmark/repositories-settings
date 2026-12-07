---
title: Supervision
description: "Protégez /metrics par un jeton Bearer, collectez-le avec Prometheus, et alertez sur la dérive des paramètres."
translationKey: operations-monitoring
weight: 2
---

`/metrics` partage `ADDR` avec `/webhook` et `/api` : tout pod qui atteint
le service peut donc le collecter. Réglez `METRICS_AUTH_TOKEN` et le point
d'accès ne répond qu'à une collecte qui l'envoie comme jeton Bearer, comme
le fait github-sts ; Prometheus lit le jeton dans un fichier :

```yaml
scrape_configs:
  - job_name: repo-settings
    authorization:
      type: Bearer
      credentials_file: /etc/prometheus/secrets/repo-settings/metrics-auth-token
    static_configs:
      - targets: ["repo-settings.repo-settings.svc:8080"]
```

`/healthz` et `/readyz` restent ouverts : ils ne répondent que
`{"status":"ok"}` ou `{"status":"draining"}`, et l'Ingress du chart ne les
route pas.

[Métriques](../../reference/metrics/) liste chaque série que le service exporte.

## Alertes de dérive {#drift-alerts}

Une alerte sur la dérive, et une sur les vérifications qui ne peuvent pas s'exécuter :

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

[Dérive des paramètres](../../concepts/drift/) explique quand une vérification s'exécute.
