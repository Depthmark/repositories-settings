---
title: repo.yml
description: "Paramètres du dépôt (description, fonctions, options de fusion, visibilité) et sujets."
translationKey: reference-settings-repo
weight: 1
---

`repo.yml` règle les paramètres propres du dépôt sous `repository`, et ses
sujets sous `topics`. Les deux s'exécutent en phase A, avant tous les
autres fichiers.

## Exemple {#example}

```yaml
_version: 1
repository:
  description: Payments API
  homepage: https://payments.example.com
  visibility: private
  has_issues: true
  has_projects: false
  has_wiki: false
  allow_squash_merge: true
  allow_merge_commit: false
  allow_rebase_merge: false
  allow_auto_merge: true
  delete_branch_on_merge: true
  squash_merge_commit_title: PR_TITLE
  squash_merge_commit_message: PR_BODY
topics: [payments, api, go]
```

## Champs de `repository` {#repository}

Chaque champ est facultatif. Un champ que vous omettez n'est pas géré.

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `description` | chaîne | Tout texte |
| `homepage` | chaîne | Une URL avec un schéma, comme `https://…`, ou `""` |
| `private` | booléen | |
| `visibility` | chaîne | `public`, `private`, `internal` |
| `has_issues` | booléen | |
| `has_projects` | booléen | |
| `has_wiki` | booléen | |
| `has_discussions` | booléen | |
| `is_template` | booléen | |
| `allow_squash_merge` | booléen | |
| `allow_merge_commit` | booléen | |
| `allow_rebase_merge` | booléen | |
| `allow_auto_merge` | booléen | |
| `allow_update_branch` | booléen | |
| `delete_branch_on_merge` | booléen | |
| `squash_merge_commit_title` | chaîne | `PR_TITLE`, `COMMIT_OR_PR_TITLE` |
| `squash_merge_commit_message` | chaîne | `PR_BODY`, `COMMIT_MESSAGES`, `BLANK` |
| `merge_commit_title` | chaîne | `PR_TITLE`, `MERGE_MESSAGE` |
| `merge_commit_message` | chaîne | `PR_BODY`, `PR_TITLE`, `BLANK` |
| `archived` | booléen | |
| `web_commit_signoff_required` | booléen | |

## `topics` {#topics}

Une liste d'au plus 20 sujets, chacun fait de lettres minuscules, de
chiffres et de traits d'union, commençant par une lettre ou un chiffre, de
50 caractères au plus. La liste remplace les sujets du dépôt ; omettez
`topics` pour les garder tels quels.

## Politique de l'organisation {#org-policy}

`policy.repo.locked` et `policy.repo.allowed_overrides` dans
[`policy.yml`](../policy/) nomment ces champs de `repository`, comme
`visibility`, pour empêcher un dépôt de les surcharger.
