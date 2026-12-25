---
title: Ressources produites
description: Chaque objet Kubernetes que produit le chart, la valeur qui l'active et le groupe d'API qu'il exige.
weight: 5
translationKey: helm-chart-resources
---

Cette page associe chaque gabarit du chart à l'objet qu'il produit. Elle est vérifiée par rapport au répertoire `templates/` du chart à chaque demande de tirage : chaque gabarit y figure.

Produisez les objets pour votre fichier de valeurs avant de les appliquer :

```bash
helm template repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --version "$CHART_VERSION" --values values.yaml
```

Une installation par défaut produit un Deployment, un Service, un ConfigMap, un Secret, un ServiceAccount et un PodDisruptionBudget.

<!-- resources:begin -->

## Toujours produits {#always-rendered}

| Gabarit | Type | API | Notes |
| --- | --- | --- | --- |
| `deployment.yaml` | Deployment | `apps/v1` | Le service. Son modèle de pod porte l'empreinte du ConfigMap : un changement de paramètres le redéploie. |
| `service.yaml` | Service | `v1` | Expose `service.port`, qui renvoie vers le `service.targetPort` du conteneur. |
| `configmap.yaml` | ConfigMap | `v1` | Les paramètres du service, comme variables d'environnement. Nommé `<release>-config`. |

## Produits selon une valeur {#rendered-by-a-value}

| Gabarit | Type | API | Produit quand |
| --- | --- | --- | --- |
| `secret.yaml` | Secret | `v1` | `app.existingSecret` est vide. Porte les identifiants définis sous `app`. |
| `serviceaccount.yaml` | ServiceAccount | `v1` | `serviceAccount.create`, `true` par défaut. |
| `poddisruptionbudget.yaml` | PodDisruptionBudget | `policy/v1` | `pdb.enabled`, `true` par défaut. |
| `hpa.yaml` | HorizontalPodAutoscaler | `autoscaling/v2` | `autoscaling.enabled`. |
| `ingress.yaml` | Ingress | `networking.k8s.io/v1` | `ingress.enabled`. |
| `httproute.yaml` | HTTPRoute | `gateway.networking.k8s.io/v1` | `httproute.enabled`. Exige les CRD de Gateway API. |
| `networkpolicy.yaml` | NetworkPolicy | `networking.k8s.io/v1` | `networkPolicy.native.enabled`. |
| `ciliumnetworkpolicy.yaml` | CiliumNetworkPolicy | `cilium.io/v2` | `networkPolicy.cilium.enabled`. Exige Cilium. |
| `servicemonitor.yaml` | ServiceMonitor | `monitoring.coreos.com/v1` | `serviceMonitor.enabled`. Exige les CRD du Prometheus Operator. |
| `podmonitor.yaml` | PodMonitor | `monitoring.coreos.com/v1` | `podMonitor.enabled`. Exige les CRD du Prometheus Operator. |

## Pods de test {#test-pods}

`helm test` crée ces pods, et Helm supprime chacun d'eux quand il réussit. `helm install` ne les produit pas.

| Gabarit | Pod | Vérifie | Produit quand |
| --- | --- | --- | --- |
| `tests/test-connection.yaml` | `<release>-test-health` | `/healthz` répond sans erreur HTTP | Toujours |
| `tests/test-readiness.yaml` | `<release>-test-ready` | `/readyz` répond sans erreur HTTP | Toujours |
| `tests/test-metrics.yaml` | `<release>-test-metrics` | `/metrics` répond sans erreur HTTP. Quand les pods exigent un jeton, il accepte le jeton et refuse une requête sans lui | `serviceMonitor.enabled` ou `podMonitor.enabled` |

<!-- resources:end -->

Les noms d'objets reprennent le nom complet de la version : `repo-settings` pour une version nommée `repo-settings`, et `<release>-repo-settings` pour tout autre nom. `fullnameOverride` le remplace.
