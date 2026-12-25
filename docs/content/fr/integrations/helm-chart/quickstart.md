---
title: Démarrage rapide
description: Installez le chart dans un espace de noms vide avec les identifiants d'une GitHub App, et vérifiez que la version est prête à recevoir des webhooks.
weight: 1
translationKey: helm-chart-quickstart
---

Cette page part d'un espace de noms vide et aboutit à une version de repositories-settings en marche, à laquelle GitHub pourra livrer des webhooks une fois publiée.

**Public :** un opérateur de grappe qui dispose de `helm` et de `kubectl` sur un espace de noms.

**Objectif :** deux pods `Ready` qui réussissent `helm test`.

## Prérequis {#prerequisites}

1. Kubernetes 1.21 ou plus récent, qui sert le PodDisruptionBudget `policy/v1` que le chart produit par défaut, et Helm 3 ou plus récent.
2. Une GitHub App enregistrée à partir du manifeste du service, avec son ID d'App, son secret de webhook et sa clé privée dans un fichier PEM. Voir [Enregistrer l'App]({{< relref "/get-started/register-the-app" >}}).
3. Une version tirée du [journal des modifications](https://github.com/Depthmark/repositories-settings/blob/main/CHANGELOG.md), placée dans la variable `CHART_VERSION` de votre shell.

## Installer {#install}

### 1. Créer l'espace de noms {#create-the-namespace}

```bash
kubectl create namespace repo-settings
```

### 2. Installer le chart {#install-the-chart}

```bash
helm install repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --namespace repo-settings \
  --version "$CHART_VERSION" \
  --set app.appId="123456" \
  --set app.webhookSecret="$WEBHOOK_SECRET" \
  --set-file app.privateKey=./repo-settings.private-key.pem \
  --set oidc.audience="repo-settings"
```

Le chart écrit les trois identifiants dans un Secret qui porte le nom de la version. En production, gardez le PEM hors des valeurs Helm avec un Secret existant : voir [Installation]({{< relref "installation#use-an-existing-secret" >}}).

`oidc.audience` est là parce que le service refuse de démarrer sans un identifiant pour ses routes `/api`, même quand rien ne les appelle, et que le chart refuse de produire ses objets sans lui pour la même raison. [Configuration]({{< relref "configuration#api-credentials" >}}) explique le choix entre OIDC et un jeton statique.

Passez toujours `--version`. Sans lui, Helm installe le chart publié le plus récent, et ce que vous déployez dépend du jour où vous lancez la commande.

## Vérifier la version {#check-the-release}

Deux pods atteignent `Running`, car `replicaCount` vaut `2` par défaut :

```bash
kubectl get pods --namespace repo-settings
```

```text
NAME                             READY   STATUS    RESTARTS   AGE
repo-settings-7c9d8f6b5d-2xk4p   1/1     Running   0          40s
repo-settings-7c9d8f6b5d-q8m7z   1/1     Running   0          40s
```

Lancez les tests du chart. Ils démarrent des pods éphémères qui appellent le Service depuis l'intérieur de la grappe, et Helm les supprime quand ils réussissent :

```bash
helm test repo-settings --namespace repo-settings
```

`repo-settings-test-health` lit `/healthz` et `repo-settings-test-ready` lit `/readyz`. Avec un ServiceMonitor ou un PodMonitor activé, `repo-settings-test-metrics` lit aussi `/metrics`.

## Limites {#limits}

- Le chart n'appelle jamais GitHub. Un mauvais ID d'App ou une mauvaise clé privée apparaît à la première livraison de webhook, dans les journaux du pod, et non à l'installation.
- `/readyz` indique que le processus est prêt. Il ne vérifie pas que GitHub est joignable.
- Le Service est de type `ClusterIP`, et aucun Ingress ni aucune HTTPRoute n'est produit par défaut. GitHub ne peut pas joindre `/webhook` tant que vous ne l'avez pas publié.

## Ensuite {#next}

- [Réseau]({{< relref "networking" >}}) pour publier `/webhook` et y pointer l'URL du webhook de l'App.
- [Gérer un dépôt]({{< relref "/get-started/manage-a-repository" >}}) pour ouvrir la première demande de tirage de paramètres.
- [Référence des valeurs]({{< relref "values" >}}) pour chaque valeur qu'accepte le chart.
