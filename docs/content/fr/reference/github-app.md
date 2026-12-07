---
title: GitHub App
description: "Pourquoi l'App a besoin de chaque permission de deploy/github-app/manifest.json, et ce que fait le service de chaque événement de webhook."
translationKey: reference-github-app
weight: 5
---

[`deploy/github-app/manifest.json`](https://github.com/Depthmark/repositories-settings/blob/main/deploy/github-app/manifest.json)
demande les permissions et les événements ci-dessous. [Enregistrer l'App](../../get-started/register-the-app/)
montre comment créer l'App à partir de ce fichier.

## Pourquoi chaque permission est requise {#permissions}

| Permission                          | Niveau | Sert à                                                                                                 |
| ----------------------------------- | ------ | ------------------------------------------------------------------------------------------------------ |
| `administration: write`             | dépôt  | `PATCH /repos/:o/:r` (paramètres), sujets, autoliens, protection de branche, clés de déploiement, rulesets, ajout et retrait de collaborateurs |
| `actions: write`                    | dépôt  | `PUT /repos/:o/:r/actions/permissions`                                                                 |
| `secrets: write`                    | dépôt  | secrets Actions du dépôt (suppression seulement : les valeurs viennent d'un magasin distinct)          |
| `actions_variables: write`          | dépôt  | variables Actions du dépôt (création, mise à jour, suppression)                                        |
| `environments: write`               | dépôt  | cycle de vie des environnements et règles de protection                                                |
| `deployments: write`                | dépôt  | exigée par GitHub pour écrire les environnements                                                       |
| `pages: write`                      | dépôt  | paramètres GitHub Pages                                                                                |
| `repository_hooks: write`           | dépôt  | webhooks de dépôt (`/repos/:o/:r/hooks`)                                                               |
| `repository_custom_properties: write` | dépôt | lecture et écriture des valeurs de propriétés personnalisées des dépôts                               |
| `contents: read`                    | dépôt  | lecture de `.github/settings/*.yml` sur la branche par défaut et la tête de PR                         |
| `metadata: read`                    | dépôt  | obligatoire pour toute installation d'App ; aussi exigée par le préchargement GraphQL et par la recherche de permission du commentateur pour `apply` |
| `pull_requests: write`              | dépôt  | le commentaire épinglé de simulation sur `pull_request.opened`/`synchronize`, la réponse à une commande de PR, et la recherche de la tête de PR pour `recheck` |
| `issues: read`                      | dépôt  | dépendance de la famille de permissions `pull_requests` dans le modèle de GitHub                       |
| `members: write`                    | org    | `PUT/DELETE /orgs/:org/teams/:slug/repos/...` pour rattacher ou détacher des équipes                   |
| `organization_administration: read` | org    | trouver l'installation par propriétaire via `/orgs/:org/installation`                                  |
| `organization_custom_properties: admin` | org | exigée pour lire les *définitions* de propriétés en plus des valeurs par dépôt                        |

## Événements de webhook {#webhook-events}

| Événement       | Action(s)                                | Effet                                                        |
| --------------- | ---------------------------------------- | ------------------------------------------------------------ |
| `push`          | (toutes)                                 | Réconcilie quand, et seulement quand, la référence poussée est la branche par défaut du dépôt |
| `pull_request`  | `opened`, `synchronize`, `reopened`      | Simulation + création ou mise à jour du commentaire épinglé de diff ou d'erreurs |
| `pull_request`  | `closed` (fusionnée seulement)           | Réconcilie la branche par défaut actuelle du dépôt           |
| `issue_comment` | `created` (PR seulement)                 | Analyse `@repo-settings <verb>` et lance la commande         |
| Événements de paramètres, voir [Dérive des paramètres](../../concepts/drift/) | voir cette page | Signalent la dérive ; n'appliquent jamais rien |

Tout autre événement est acquitté et ignoré. Un dépôt créé, archivé ou
transféré est pris en compte à la poussée suivante ou à la prochaine
exécution manuelle, pas par l'événement lui-même.
