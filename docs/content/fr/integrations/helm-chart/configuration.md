---
title: Configuration
description: Choisissez l'identifiant des routes /api, définissez la langue et le slug du bot, superposez les valeurs par défaut de l'organisation et désactivez des types de paramètres entiers.
weight: 3
translationKey: helm-chart-configuration
---

Le chart écrit les paramètres du service dans un ConfigMap et ses identifiants dans un Secret, et le pod lit les deux comme variables d'environnement. L'empreinte du ConfigMap est apposée sur le modèle de pod : changer une valeur de cette page redéploie donc le Deployment. Chaque variable est décrite dans [Configuration]({{< relref "/reference/configuration" >}}).

## Identifiants de l'API {#api-credentials}

Les routes `/api` permettent à un opérateur de lancer une réconciliation ou une simulation par script. Le service refuse de démarrer sans un identifiant pour elles, même quand rien ne les appelle, et le chart refuse de produire ses objets sans lui.

**OIDC, recommandé.** Définissez `oidc.audience`, et faites envoyer par la tâche GitHub Actions qui appelle l'API le jeton d'identité que GitHub émet pour cette audience. Le jeton nomme le dépôt dans lequel la tâche s'exécute, et le service n'agit que sur ce dépôt ; une requête pour un autre reçoit `403`.

```yaml
oidc:
  audience: repo-settings
  requireImmutableSubject: true
```

`oidc.requireImmutableSubject` refuse un jeton dont le sujet ne contient pas les ID numériques du propriétaire et du dépôt. Les ID survivent à un renommage et les noms non : un dépôt renommé avec l'ancien nom d'un autre ne peut donc pas hériter de ses accès. `oidc.issuers` et `oidc.trustedJwksHosts` servent aux émetteurs autres que GitHub Actions.

**Jeton statique.** Définissez `app.apiToken` et envoyez-le comme jeton Bearer. Il n'est pas limité à un dépôt : qui le détient peut réconcilier chaque dépôt où l'App est installée. Ne l'utilisez que là où OIDC n'est pas disponible.

`config.allowUnauthenticated` désactive les deux contrôles pour le développement local. `/webhook` vérifie toujours chaque livraison : `app.webhookSecret` reste donc obligatoire. Voir [API HTTP]({{< relref "/reference/api#api-authentication" >}}) pour la vérification de chaque identifiant.

## Langue du bot {#bot-language}

L'App écrit ses commentaires de demande de tirage et ses résumés `/api/check` en anglais. Définissez `config.defaultLanguage` à `fr` pour qu'elle les écrive en français :

```yaml
config:
  defaultLanguage: fr
```

Les commandes comme `@repo-settings apply` restent en anglais dans les deux langues, et les noms de ressources, les champs et les valeurs ne sont jamais traduits. Le chart n'accepte que `en` et `fr`, en minuscules, car le service refuse toute autre valeur au démarrage. Voir [Erreurs et langues]({{< relref "/reference/api#errors-and-languages" >}}).

## Slug de l'App {#app-slug}

`app.slug` est le nom de l'App tel que GitHub l'affiche dans les mentions `@`, `repo-settings` par défaut. Le service ne répond à un commentaire de demande de tirage comme `@repo-settings recheck` que si le slug correspond : définissez-le au slug de votre App si vous l'avez enregistrée sous un autre nom.

## Valeurs par défaut et politique de l'organisation {#org-defaults-and-policy}

Définissez `config.orgAdminRepo` pour superposer des valeurs par défaut à l'échelle de l'organisation sous les paramètres propres à chaque dépôt, et appliquer une politique de l'organisation au résultat :

```yaml
config:
  orgAdminRepo: admin
```

`owner/name` désigne un seul dépôt. Un `name` seul se résout chez le propriétaire de chaque dépôt cible, ce que veut une installation qui sert plusieurs organisations. Le service garde le dépôt d'administration en cache cinq minutes : un changement de politique met jusqu'à cinq minutes à s'appliquer. Voir [Couches et politique de l'organisation]({{< relref "/concepts/org-layering-and-policy" >}}).

## Ressources désactivées {#disabled-resources}

`app.disabledResources` refuse des types de paramètres entiers, quoi que demande le YAML d'un dépôt. Utilisez-le sur un déploiement partagé pour empêcher chaque dépôt de changer Pages, les secrets d'Actions ou les clés de déploiement :

```yaml
app:
  disabledResources:
    - pages
    - secrets
    - deploy_keys
```

Les clés acceptées sont `repository`, `teams`, `rulesets`, `environments`, `webhooks`, `autolinks`, `actions`, `security`, `pages`, `secrets`, `variables`, `deploy_keys`, `custom_properties`, `collaborators` et `branches`. Le chart refuse toute autre clé à la production des objets, car le service ignorerait une faute de frappe et laisserait ce type de paramètre actif. Voir [Désactiver des ressources]({{< relref "/operations/disabling-resources" >}}) pour ce que voient les responsables des dépôts.

## GitHub Enterprise Server {#github-enterprise-server}

Pointez `config.githubApiUrl` vers l'API REST de votre serveur :

```yaml
config:
  githubApiUrl: https://ghe.example.com/api/v3
```

## Paramètres que le chart ne modélise pas {#settings-the-chart-does-not-model}

`config.extra` ajoute des entrées au ConfigMap : elles redéploient les pods comme tout autre paramètre. `extraEnv` ajoute des variables directement au conteneur, y compris des variables lues dans un autre Secret avec `valueFrom` :

```yaml
config:
  extra:
    SOME_FUTURE_FLAG: "1"
extraEnv:
  - name: HTTPS_PROXY
    value: http://proxy.example.com:3128
```
