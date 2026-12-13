---
title: environments.yml
description: "Les environnements de déploiement, avec leur délai d'attente, leurs réviseurs obligatoires et leur politique de branche de déploiement."
translationKey: reference-settings-environments
weight: 6
---

`environments.yml` gère les environnements de déploiement, associés par
`name`. Un environnement présent sur GitHub que le fichier ne liste pas est
supprimé.

## Exemple {#example}

```yaml
_version: 1
environments:
  - name: staging
    deployment_branch_policy:
      protected_branches: true
      custom_branch_policies: false
  - name: production
    wait_timer: 30
    prevent_self_review: true
    reviewers:
      - type: Team
        id: "4567890"
    deployment_branch_policy:
      protected_branches: true
      custom_branch_policies: false
```

## Champs {#fields}

`environments` est une liste d'au moins un environnement, chacun avec son propre `name`.

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `name` | chaîne, obligatoire | Le nom de l'environnement |
| `wait_timer` | entier | Minutes d'attente avant un déploiement, de `0` à `43200` |
| `prevent_self_review` | booléen | Empêcher la personne qui a lancé un déploiement de l'approuver |
| `reviewers[].type` | chaîne, obligatoire | `User` ou `Team` |
| `reviewers[].id` | chaîne | L'identifiant numérique de l'utilisateur ou de l'équipe, entre guillemets |
| `deployment_branch_policy.protected_branches` | booléen | Déployer seulement depuis des branches protégées |
| `deployment_branch_policy.custom_branch_policies` | booléen | Déployer depuis les motifs de branche réglés dans l'interface de GitHub |

Au plus 6 réviseurs. GitHub prend exactement un seul de
`protected_branches` et `custom_branch_policies` à `true` ; omettez
`deployment_branch_policy` pour permettre toutes les branches.

## Pas encore pris en charge {#not-supported-yet}

Ces clés sont analysées mais refusées par une erreur qui dit quoi faire :

- `variables` et `secrets` sous un environnement : les variables et secrets
  d'environnement ne sont pas appliqués. Utilisez
  [`variables.yml`](../variables/) pour les variables de dépôt.
- `deployment_branch_policy.branch_policies` : les politiques de branche
  nommées ne sont pas appliquées. Réglez `custom_branch_policies: true` et
  ajoutez les motifs dans l'interface de GitHub.

## Politique de l'organisation {#org-policy}

[`policy.yml`](../policy/) peut interdire les environnements de dépôt, et
exiger des réviseurs sur un environnement nommé `production`, sous
`policy.environments`.

GitHub n'envoie aucun événement quand un environnement change : un
environnement modifié hors de l'App n'est donc pas signalé comme une
[dérive](../../../concepts/drift/).
