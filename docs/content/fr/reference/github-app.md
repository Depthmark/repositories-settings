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
| `pull_requests: write`              | dépôt  | le commentaire épinglé de simulation sur `pull_request.opened`/`synchronize`, la réponse à une commande de PR, la recherche de la tête de PR pour `recheck` et une relance de vérification, et la liste des fichiers qui dit si une demande de tirage modifie les paramètres |
| `checks: write`                     | dépôt  | la vérification `repo-settings` sur chaque demande de tirage vers la branche par défaut, qu'un ruleset peut exiger |
| `issues: read`                      | dépôt  | dépendance de la famille de permissions `pull_requests` dans le modèle de GitHub                       |
| `members: write`                    | org    | `PUT/DELETE /orgs/:org/teams/:slug/repos/...` pour rattacher ou détacher des équipes                   |
| `organization_administration: read` | org    | trouver l'installation par propriétaire via `/orgs/:org/installation`                                  |
| `organization_custom_properties: admin` | org | exigée pour lire les *définitions* de propriétés en plus des valeurs par dépôt                        |

## Événements de webhook {#webhook-events}

| Événement       | Action(s)                                | Effet                                                        |
| --------------- | ---------------------------------------- | ------------------------------------------------------------ |
| `push`          | (toutes)                                 | Réconcilie quand, et seulement quand, la référence poussée est la branche par défaut du dépôt |
| `pull_request`  | `opened`, `synchronize`, `reopened`      | Vers la branche par défaut seulement : la vérification `repo-settings`, et une simulation + le commentaire épinglé de diff ou d'erreurs quand elle modifie `.github/settings/`, si sa tête est une branche du dépôt et que son auteur a la permission write, maintain ou admin ; sinon une vérification en échec qui ne lit aucun paramètre en vigueur |
| `pull_request`  | `closed` (fusionnée seulement)           | Réconcilie la branche par défaut actuelle du dépôt           |
| `issue_comment` | `created` (PR seulement)                 | Analyse `@repo-settings <verb>` et lance la commande         |
| `check_run`     | `rerequested` (`repo-settings` seulement) | Examine de nouveau la demande de tirage, comme son événement `pull_request`, après l'avoir recherchée pour le contrôle de confiance |
| `check_suite`   | `rerequested`                            | La même chose, pour « Re-run all checks »                    |
| Événements de paramètres, voir [Dérive des paramètres](../../concepts/drift/) | voir cette page | Signalent la dérive ; n'appliquent jamais rien |

Tout autre événement est acquitté et ignoré. Un dépôt créé, archivé ou
transféré est pris en compte à la poussée suivante ou à la prochaine
exécution manuelle, pas par l'événement lui-même.

## Mettre à jour une App existante {#upgrade}

Une App enregistrée avant la vérification `repo-settings` n'a ni
`checks: write` ni les événements `check_run` et `check_suite`. Tant
qu'elle ne les a pas, les demandes de tirage gardent le commentaire épinglé,
n'ont aucune vérification, et le service journalise `check run refused`.
Pour les ajouter :

1. Dans les paramètres de l'App, ouvrez **Permissions & events**, réglez
   **Checks** sur **Read and write**, cochez **Check run** et
   **Check suite**, et enregistrez.
2. Dans chaque organisation qui a installé l'App, un propriétaire ouvre
   **Settings → GitHub Apps → Configure** et accepte les nouvelles
   permissions.

[Exiger la vérification](../../get-started/manage-a-repository/#require-the-check)
montre comment un ruleset bloque une fusion sur elle.
