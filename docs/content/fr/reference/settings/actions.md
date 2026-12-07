---
title: actions.yml
description: "Les permissions GitHub Actions, les actions permises et les permissions par défaut de GITHUB_TOKEN."
translationKey: reference-settings-actions
weight: 9
---

`actions.yml` règle si GitHub Actions s'exécute, quelles actions il peut
utiliser, et ce que `GITHUB_TOKEN` peut faire par défaut. Chaque champ que
vous écrivez est envoyé au point d'accès GitHub qui le possède ; un champ
que vous omettez n'est pas géré.

## Exemple {#example}

```yaml
_version: 1
actions:
  enabled: true
  allowed_actions: selected
  github_owned_allowed: true
  verified_allowed: false
  patterns_allowed:
    - "docker/*"
    - "Depthmark/reusable-workflows/.github/workflows/*"
  default_workflow_permissions: read
  can_approve_pull_request_reviews: false
```

## Champs {#fields}

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `enabled` | booléen | Exécuter GitHub Actions dans ce dépôt |
| `allowed_actions` | chaîne | `all`, `local_only`, `selected` |
| `github_owned_allowed` | booléen | Avec `selected` : permettre les actions que possède GitHub |
| `verified_allowed` | booléen | Avec `selected` : permettre les actions des créateurs vérifiés |
| `patterns_allowed` | liste de chaînes | Avec `selected` : les actions et workflows permis par motif de nom |
| `default_workflow_permissions` | chaîne | `read`, `write` : les permissions par défaut de `GITHUB_TOKEN` |
| `can_approve_pull_request_reviews` | booléen | Laisser `GITHUB_TOKEN` approuver des demandes de tirage |

La liste des actions permises n'existe qu'une fois `allowed_actions` à
`selected` ; le service écrit ce réglage en premier quand les deux changent.

## Politique de l'organisation {#org-policy}

[`policy.yml`](../policy/) peut interdire ce fichier dans les dépôts avec
`actions.allow_repo_level: false`.

GitHub n'envoie aucun événement quand ces paramètres changent : un
changement fait hors de l'App n'est donc pas signalé comme une
[dérive](../../../concepts/drift/).
