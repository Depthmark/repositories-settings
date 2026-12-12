---
title: collaborators.yml
description: "Les utilisateurs qui ont un accès direct au dépôt, et avec quelle permission."
translationKey: reference-settings-collaborators
weight: 5
---

`collaborators.yml` gère les accès directs, associés par `username`. Un
collaborateur direct sur GitHub que le fichier ne liste pas est retiré. Un
accès qu'un utilisateur tient de son appartenance à l'organisation ou d'une
équipe n'est pas un accès direct, et ce fichier n'y touche jamais.

## Exemple {#example}

```yaml
_version: 1
collaborators:
  - username: octocat
    permission: push
  - username: hubot
    permission: triage
```

## Champs {#fields}

`collaborators` est une liste d'au moins un collaborateur, chacun avec son propre `username`.

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `username` | chaîne, obligatoire | L'identifiant GitHub de l'utilisateur |
| `permission` | chaîne, obligatoire | `pull`, `triage`, `push`, `maintain`, `admin` |

## Dérive {#drift}

Un événement `member` lance une [vérification de dérive](../../../concepts/drift/).
