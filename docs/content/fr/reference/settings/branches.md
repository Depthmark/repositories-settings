---
title: branches.yml
description: "La protection de chaque branche listée, écrite comme un enregistrement complet."
translationKey: reference-settings-branches
weight: 2
---

`branches.yml` protège les branches qu'il liste par l'API de protection de
branche de GitHub. Les branches que vous ne listez pas gardent leur
protection telle quelle.

{{< callout type="warning" >}}
La protection de chaque branche listée est écrite en entier : un booléen que vous
omettez passe à `false`, et une section que vous omettez (`required_status_checks`,
`required_pull_request_reviews`, `restrictions`) est désactivée. La simulation
montre chacun de ces changements avant la fusion.
{{< /callout >}}

## Exemple {#example}

```yaml
_version: 1
branches:
  - pattern: main
    required_status_checks:
      strict: true
      contexts: [ci, lint]
    enforce_admins: true
    required_pull_request_reviews:
      required_approving_review_count: 2
      dismiss_stale_reviews: true
      require_code_owner_reviews: true
      require_last_push_approval: false
    required_linear_history: true
    required_conversation_resolution: true
    required_signatures: false
```

## Champs {#fields}

`branches` est une liste d'au moins une entrée, chacune avec son propre `pattern`.

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `pattern` | chaîne, obligatoire | Le nom de la branche, comme `main`. Utilisez [`rulesets.yml`](../rulesets/) pour viser plusieurs branches. |
| `required_status_checks.strict` | booléen | Exiger que la branche soit à jour avant la fusion |
| `required_status_checks.contexts` | liste de chaînes | Noms des vérifications d'état qui doivent réussir |
| `enforce_admins` | booléen | Appliquer aussi les règles aux administrateurs |
| `required_pull_request_reviews.required_approving_review_count` | entier | `0` à `6` |
| `required_pull_request_reviews.dismiss_stale_reviews` | booléen | |
| `required_pull_request_reviews.require_code_owner_reviews` | booléen | |
| `required_pull_request_reviews.require_last_push_approval` | booléen | |
| `restrictions.users` | liste d'identifiants | Qui peut pousser |
| `restrictions.teams` | liste de slugs d'équipe | |
| `restrictions.apps` | liste de slugs d'App | |
| `required_linear_history` | booléen | |
| `allow_force_pushes` | booléen | |
| `allow_deletions` | booléen | |
| `required_conversation_resolution` | booléen | |
| `block_creations` | booléen | |
| `lock_branch` | booléen | Rendre la branche en lecture seule |
| `allow_fork_syncing` | booléen | |
| `required_signatures` | booléen | Écrit par son propre point d'accès, et seulement si vous le réglez |

## Dérive {#drift}

Un événement `branch_protection_rule` pour une branche listée lance une
[vérification de dérive](../../../concepts/drift/).
