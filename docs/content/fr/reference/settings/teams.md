---
title: teams.yml
description: "Les équipes de l'organisation qui ont accès au dépôt, et avec quelle permission."
translationKey: reference-settings-teams
weight: 4
---

`teams.yml` rattache des équipes de l'organisation au dépôt, associées par
`slug`. Une équipe rattachée sur GitHub que le fichier ne liste pas est
détachée.

## Exemple {#example}

```yaml
_version: 1
teams:
  - slug: payments-maintainers
    permission: maintain
  - slug: payments
    permission: push
  - slug: security
    permission: pull
```

## Champs {#fields}

`teams` est une liste d'au moins une équipe, chacune avec son propre `slug`.

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `slug` | chaîne, obligatoire | Le slug de l'équipe dans l'organisation |
| `permission` | chaîne, obligatoire | `pull`, `triage`, `push`, `maintain`, `admin` |

## Politique de l'organisation {#org-policy}

[`policy.yml`](../policy/) peut interdire les listes d'équipes de dépôt,
plafonner la permission, exiger des équipes, et permettre des permissions
par motif de slug, sous `policy.teams`.

## Dérive {#drift}

Un événement `team_add`, et un événement `team` d'action
`added_to_repository`, `removed_from_repository` ou `edited`, lance une
[vérification de dérive](../../../concepts/drift/).
