---
title: Enregistrer l'App
description: "Créez la GitHub App sous laquelle repositories-settings s'exécute, à partir du manifeste ou à la main, et conservez son identifiant, sa clé privée et son secret de webhook."
translationKey: get-started-register-the-app
weight: 1
---

repositories-settings s'exécute en tant que GitHub App que chaque organisation enregistre pour elle-même.
[`deploy/github-app/manifest.json`](https://github.com/Depthmark/repositories-settings/blob/main/deploy/github-app/manifest.json)
contient chaque permission et chaque événement dont le service a besoin, et
[GitHub App](../../reference/github-app/) explique chacun d'eux.

## Enregistrer à partir du manifeste {#register-from-the-manifest}

Copiez [`deploy/github-app/manifest.json`](https://github.com/Depthmark/repositories-settings/blob/main/deploy/github-app/manifest.json) et modifiez :

| Champ                 | Valeur                                                  |
| --------------------- | ------------------------------------------------------- |
| `name`                | Un nom qu'aucune autre GitHub App n'utilise, par exemple `acme-repo-settings` |
| `hook_attributes.url` | L'URL publique `/webhook` du service                    |
| `redirect_url`        | Une page que vous contrôlez, qui reçoit le `code` à usage unique de GitHub |
| `url`, `description`  | Facultatif : votre propre lien et votre propre texte    |

Enregistrez-la ensuite par le
[flux de manifeste](https://docs.github.com/fr/apps/sharing-github-apps/registering-a-github-app-from-a-manifest)
de GitHub :

1. Depuis un navigateur, envoyez le JSON en POST dans le champ de formulaire
   `manifest`, avec un `state` aléatoire, à `https://github.com/organizations/<org>/settings/apps/new`.
2. Après votre confirmation, GitHub redirige vers `redirect_url` avec `code` et
   `state`. Vérifiez que `state` est celui que vous avez envoyé.
3. Dans l'heure qui suit, échangez le code :
   `curl -X POST -H "Accept: application/vnd.github+json" https://api.github.com/app-manifests/<code>/conversions`.
   La réponse contient les valeurs `id`, `pem` et `webhook_secret` de l'App :
   conservez-les dans `APP_ID`, `PRIVATE_KEY` et `WEBHOOK_SECRET`.

Ce service n'a pas de route de rappel pour le manifeste, donc `redirect_url`
doit être une page que vous contrôlez. La faire pointer vers la page de
paramètres de GitHub n'effectue pas l'échange. Un test garde le fichier
cohérent avec le [tableau des permissions](../../reference/github-app/#permissions)
et avec les événements que le service traite.

## Enregistrer à la main {#register-by-hand}

Enregistrez l'App à la main pour un déploiement qui n'a pas de service
distinct d'enregistrement par manifeste :

1. Dans **Settings > Developer settings > GitHub Apps** de l'organisation
   propriétaire, créez une App. Réglez son URL de webhook sur
   `https://repo-settings.example.com/webhook` et choisissez un secret de webhook.
   Réglez les permissions et les abonnements aux événements indiqués dans
   [`deploy/github-app/manifest.json`](https://github.com/Depthmark/repositories-settings/blob/main/deploy/github-app/manifest.json),
   expliqués dans [GitHub App](../../reference/github-app/). Voir les
   [instructions d'enregistrement de GitHub](https://docs.github.com/fr/apps/creating-github-apps/registering-a-github-app).
2. Notez l'identifiant de l'App et générez une clé privée sur la page de
   paramètres de l'App. Rangez le PEM téléchargé dans le magasin de secrets
   du déploiement. Voir les
   [instructions de GitHub sur les clés privées](https://docs.github.com/fr/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps).
3. Configurez `APP_ID`, `PRIVATE_KEY_PATH` ou `PRIVATE_KEY`, et
   `WEBHOOK_SECRET` sur le service, ainsi qu'un identifiant d'API comme le
   décrit [Authentification de l'API](../../reference/api/#api-authentication).
   Installez l'App sur les dépôts cibles et sur le dépôt d'administration configuré.

## Où vont les secrets {#where-the-secrets-land}

Après l'échange du manifeste, GitHub renvoie l'identifiant de l'App, le PEM
et le secret de webhook. Branchez-les par les variables décrites dans
[Configuration](../../reference/configuration/) :

| Issu de l'échange du manifeste | Variable d'environnement                    |
| ------------------------------ | ------------------------------------------- |
| `id`                           | `APP_ID`                                    |
| `pem`                          | `PRIVATE_KEY` en ligne, ou écrit dans `PRIVATE_KEY_PATH` |
| `webhook_secret`               | `WEBHOOK_SECRET`                            |

Ensuite : [Lancer le service](../run-the-service/).
