---
title: Supervision
description: Ce que vérifie chaque sonde, comment exiger un jeton sur /metrics, et comment le collecter avec un ServiceMonitor ou un PodMonitor.
weight: 7
translationKey: helm-chart-monitoring
---

Le service expose son état sur `/healthz` et `/readyz` et ses métriques sur `/metrics`, sur le même port que `/webhook`. Cette page couvre ce que le chart relie pour chacun. Les séries elles-mêmes sont listées dans [Métriques]({{< relref "/reference/metrics" >}}), et les alertes de dérive dans [Supervision]({{< relref "/operations/monitoring#drift-alerts" >}}).

## Sondes {#probes}

| Sonde | Chemin | Rôle |
| --- | --- | --- |
| démarrage | `/readyz` | Retient les deux autres jusqu'à ce que le processus ait démarré, pour qu'un démarrage lent ne déclenche pas de boucle de redémarrages |
| vivacité | `/healthz` | Redémarre le conteneur quand le processus ne répond plus |
| disponibilité | `/readyz` | Retire le pod du Service pendant l'arrêt, quand `/readyz` commence à répondre `503` |

`/readyz` indique que le processus est prêt. Il ne vérifie ni GitHub ni le dépôt d'administration : un pod qui détient une clé d'App révoquée se dit donc prêt et échoue à la réconciliation. Surveillez `reconcile_total` par `status` pour ce cas.

## Exiger un jeton sur /metrics {#require-a-token-on-metrics}

Tout pod qui joint le Service peut lire `/metrics` tant qu'aucun jeton n'est défini. Définissez `app.metricsToken`, et le service répond `401` à toute collecte qui ne l'envoie pas :

```bash
openssl rand -hex 32
```

```yaml
app:
  metricsToken: 3f9c0a7e5b2d4c6f8a1b0e9d7c5a3f1e2b4d6c8a0f9e7d5c3b1a2f4e6d8c0b9a
```

Le chart écrit le jeton dans son Secret sous `METRICS_AUTH_TOKEN`, et le ServiceMonitor, le PodMonitor et le test des métriques l'envoient d'eux-mêmes. Avec `app.existingSecret`, ajoutez le jeton à ce Secret et nommez sa clé dans `app.existingSecretKeys.metricsToken`. Tant que cette clé n'est pas nommée, le chart ne lit aucun jeton dans le Secret : un Secret créé avant ce jeton continue donc de fonctionner.

Sans jeton, `/metrics` reste ouvert et le service journalise un avertissement au démarrage.

## Collecter avec le Prometheus Operator {#scrape-with-the-prometheus-operator}

Activez l'un des deux moniteurs. Les deux exigent les CRD du Prometheus Operator, et les deux collectent `/metrics` toutes les 30 secondes par défaut :

```yaml
serviceMonitor:
  enabled: true
  labels:
    release: kube-prometheus-stack
```

`labels` porte l'étiquette par laquelle votre Prometheus sélectionne les moniteurs. Un ServiceMonitor collecte au travers du Service ; un PodMonitor collecte chaque pod directement, sans lui.

Le Prometheus Operator lit le Secret du jeton dans l'espace de noms du moniteur. Quand `serviceMonitor.namespace` ou `podMonitor.namespace` éloigne le moniteur de la version, copiez-y le Secret et pointez `serviceMonitor.bearerTokenSecret` ou `podMonitor.bearerTokenSecret` vers la copie :

```yaml
serviceMonitor:
  enabled: true
  namespace: monitoring
  bearerTokenSecret:
    name: repo-settings-metrics
    key: METRICS_AUTH_TOKEN
```

## Vérifier avec helm test {#check-it-with-helm-test}

```bash
helm test repo-settings --namespace repo-settings
```

Avec un moniteur activé, `repo-settings-test-metrics` lit `/metrics` depuis l'intérieur de la grappe et échoue sur une erreur HTTP. Quand les pods exigent un jeton, il envoie le jeton, et échoue aussi si `/metrics` répond à une requête sans lui. Un pod qui n'a encore rien réconcilié répond avec un corps vide, ce qui réussit. Les deux autres tests lisent `/healthz` et `/readyz`.
