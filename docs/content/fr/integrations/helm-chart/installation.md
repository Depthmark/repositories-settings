---
title: Installation
description: Installez depuis le paquet OCI ou depuis les sources, lisez les identifiants dans un Secret existant, montez la clé privée comme un fichier et fixez l'empreinte de l'image.
weight: 2
translationKey: helm-chart-installation
---

Chaque cas ci-dessous part des prérequis du [Démarrage rapide]({{< relref "quickstart" >}}) : un espace de noms, une GitHub App enregistrée, et son ID d'App, son secret de webhook et sa clé privée.

## Installer depuis le paquet OCI {#install-from-the-oci-package}

Le chart est un artefact OCI. Il n'y a ni dépôt de charts à ajouter ni `helm repo update` à lancer.

```bash
helm install repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --namespace repo-settings \
  --version "$CHART_VERSION" \
  --values values.yaml
```

Lisez les valeurs par défaut d'une version, ou produisez ses objets avec vos valeurs, sans l'installer :

```bash
helm show values oci://ghcr.io/depthmark/charts/repo-settings --version "$CHART_VERSION"
helm template repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --version "$CHART_VERSION" --values values.yaml
```

## Installer depuis les sources {#install-from-source}

Installez depuis un clone pour essayer un changement qui n'est pas encore publié :

```bash
git clone https://github.com/Depthmark/repositories-settings.git
helm install repo-settings repositories-settings/deploy/helm/repo-settings \
  --namespace repo-settings \
  --values values.yaml
```

## Utiliser un Secret existant {#use-an-existing-secret}

Par défaut, le chart produit un Secret à partir de `app.appId`, `app.webhookSecret` et `app.privateKey` : le PEM passe alors par vos valeurs, vos journaux de CI et `helm get values`. Créez plutôt le Secret vous-même, ou confiez-le à External Secrets Operator, Vault Secrets Operator ou Sealed Secrets, et nommez-le dans `app.existingSecret` :

```bash
kubectl create secret generic repo-settings-credentials \
  --namespace repo-settings \
  --from-literal=APP_ID="123456" \
  --from-literal=WEBHOOK_SECRET="$WEBHOOK_SECRET" \
  --from-file=PRIVATE_KEY=./repo-settings.private-key.pem
```

```yaml
# values.yaml
app:
  existingSecret: repo-settings-credentials
oidc:
  audience: repo-settings
```

Le chart lit les clés `APP_ID`, `WEBHOOK_SECRET` et `PRIVATE_KEY`. Quand votre Secret utilise d'autres noms, associez-les dans `app.existingSecretKeys` ; le chart ne renomme jamais une clé dans un Secret qui ne lui appartient pas.

Un `secretKeyRef` vers une clé absente du Secret bloque le pod avec `CreateContainerConfigError`. Le chart ne relie donc que les clés qu'il s'attend à trouver :

| Clé | Reliée quand |
| --- | --- |
| `appId`, `webhookSecret`, `privateKey` | Toujours, sauf si elle figure dans `app.existingSecretOptionalKeys` |
| `apiToken` | Seulement une fois retirée de `app.existingSecretOptionalKeys`, qui la contient par défaut |
| `metricsToken`, `webhookSecretNext` | Seulement une fois leur clé nommée dans `app.existingSecretKeys`, pour qu'un Secret créé avant elles continue de fonctionner |

Pour utiliser un jeton `/api` statique tiré du Secret, ajoutez-y une clé `API_TOKEN` et définissez `existingSecretOptionalKeys: []` dans votre fichier de valeurs.

## Monter la clé privée comme un fichier {#mount-the-private-key-as-a-file}

Par défaut, le PEM parvient au conteneur dans la variable d'environnement `PRIVATE_KEY`, que peut aussi lire tout ce qui accède à `/proc/1/environ` ou à un vidage mémoire. Définissez `app.privateKeyFile.enabled` pour le monter plutôt en lecture seule :

```yaml
app:
  existingSecret: repo-settings-credentials
  privateKeyFile:
    enabled: true
```

Le pod reçoit alors `PRIVATE_KEY_PATH=/etc/repo-settings/secrets/PRIVATE_KEY` et aucune variable `PRIVATE_KEY`. Le fichier porte le nom de la clé du Secret qui contient le PEM, et `app.privateKeyFile.mountPath` déplace son répertoire.

## Fixer l'image {#pin-the-image}

L'étiquette de l'image vaut par défaut le `appVersion` du chart. Une étiquette peut être poussée de nouveau ; une empreinte ne le peut pas. Fixez l'empreinte en production, et le kubelet, cosign et les politiques d'admission voient tous les mêmes octets :

```bash
crane digest "ghcr.io/depthmark/repositories-settings:$CHART_VERSION"
```

```yaml
image:
  digest: sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
```

Avec `image.digest`, le chart produit `repository@digest` et ignore `image.tag`.

Pour récupérer l'image depuis un miroir, définissez `image.registry` et `image.repository`, et listez le Secret de récupération dans `imagePullSecrets` :

```yaml
image:
  registry: registry.example.com
  repository: mirror/repositories-settings
imagePullSecrets:
  - name: registry-example-com
```
