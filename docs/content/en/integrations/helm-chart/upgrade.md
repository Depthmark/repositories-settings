---
title: Upgrade
description: Roll a new chart or image version, know what restarts the pods, rotate the webhook secret without refusing a delivery, and roll back.
weight: 8
translationKey: helm-chart-upgrade
---

## Upgrade the chart {#upgrade-the-chart}

Read the [changelog](https://github.com/Depthmark/repositories-settings/blob/main/CHANGELOG.md) for every version between yours and the target, then:

```bash
helm upgrade repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --namespace repo-settings \
  --version "$CHART_VERSION" \
  --values values.yaml
```

Pass the same values file you installed with. `--reuse-values` carries over the previous release's values, but it also keeps the defaults of the previous chart version, so a new default never reaches you.

## Upgrade to 0.1.0 {#upgrade-to-0-1-0}

Chart 0.1.0 runs repositories-settings 0.1.0. Two of its changes reach GitHub, not the cluster:

- **The App needs `checks: write` and the `check_run` and `check_suite` events** for the `repo-settings` check that the service now reports on each pull request. An App registered before 0.1.0 has neither: the pods start, pull requests keep the sticky comment but get no check, and the service logs `check run refused`. Add them before you upgrade, as [Upgrade an existing App]({{< relref "/reference/github-app#upgrade" >}}) shows.
- **Settings files are checked against stricter rules.** A file that 0.0.2 accepted, such as one that lists the same team twice, now fails its pull request's check, and a push that carries it applies nothing. Point each file at its JSON Schema, as [Validate in your editor]({{< relref "/get-started/validate-in-your-editor" >}}) shows, to find most of these before you upgrade.

## What restarts the pods {#what-restarts-the-pods}

| Change | Pods roll |
| --- | --- |
| A new image, from `image.tag`, `image.digest` or the chart's `appVersion` | Yes |
| Any value written into the ConfigMap: `config`, `oidc`, `app.slug`, `app.disabledResources` | Yes, through the ConfigMap's checksum on the pod template |
| A value written into the Secret: `app.appId`, `app.webhookSecret`, `app.privateKey`, `app.apiToken`, `app.metricsToken` | No |
| A key edited in `app.existingSecret` | No |

After a Secret change, restart the pods yourself:

```bash
kubectl rollout restart deployment/repo-settings --namespace repo-settings
```

## Drift checks during a rollout {#drift-checks-during-a-rollout}

Each pod waits 30 seconds after the first event of a burst before it checks drift, and keeps that wait in memory. A pod that stops while a check is waiting drops it and logs `drift check dropped at shutdown`, so a rollout or a node drain can lose a report. The next event on that resource checks it again. With 2 replicas, a burst split across both pods is checked once by each. See [Settings drift]({{< relref "/concepts/drift" >}}).

## Rotate the webhook secret {#rotate-the-webhook-secret}

`/webhook` refuses every delivery whose signature does not match. Changing the secret on GitHub first would refuse every delivery until the pods catch up, so accept both secrets during the change:

1. Set `app.webhookSecretNext` to the new secret and upgrade the release. The pods accept deliveries signed with either secret.
2. Change the App's webhook secret on GitHub to the new one.
3. Move the new secret into `app.webhookSecret`, clear `app.webhookSecretNext`, and upgrade again.

With `app.existingSecret`, add the new secret to that Secret and name its key in `app.existingSecretKeys.webhookSecretNext` for step 1. In step 3, write it under the `WEBHOOK_SECRET` key and clear `existingSecretKeys.webhookSecretNext`. Restart the pods after each edit of the Secret, as above.

## Roll back {#roll-back}

```bash
helm history repo-settings --namespace repo-settings
helm rollback repo-settings <revision> --namespace repo-settings
```

A rollback restores the values and the chart of that revision. It does not restore a Secret you edited yourself.

## Uninstall {#uninstall}

```bash
helm uninstall repo-settings --namespace repo-settings
```

Helm deletes the Secret it rendered, and keeps a Secret named in `app.existingSecret`. The App keeps sending webhooks, which now fail: turn the App's webhook off, or uninstall the App, on GitHub.
