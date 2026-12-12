---
title: policy.yml
description: "La politique d'administration que les paramètres fusionnés de chaque dépôt doivent respecter, lue uniquement dans le dépôt d'administration."
translationKey: reference-settings-policy
weight: 16
---

`policy.yml` se trouve dans le [dépôt d'administration](../../../concepts/org-layering-and-policy/),
à `.github/settings/policy.yml`, et contraint ce que chaque autre dépôt
peut configurer. Le `policy.yml` propre d'un dépôt n'est pas lu.

Chaque règle ci-dessous signale une **erreur** qui refuse la réconciliation
avant toute lecture ou écriture d'un paramètre réel, nomme le champ dans le
commentaire de demande de tirage, et compte dans `policy_violations_total`.
Les règles sur ce qu'un dépôt peut surcharger regardent les fichiers
propres du dépôt ; les règles de minimum regardent le résultat fusionné.

## Exemple {#example}

```yaml
_version: 1
policy:
  repo:
    locked: [visibility, archived]
  rulesets:
    min_required_approvers: 1
  teams:
    max_permission: maintain
    required_teams:
      - slug: security
        min_permission: pull
    permission_by_pattern:
      - pattern: "contractors-*"
        allowed_permissions: [pull, triage]
  security:
    locked: true
  actions:
    allow_repo_level: false
  environments:
    production_requires_reviewers: true
    production_min_reviewers: 2
```

## Champs {#fields}

Chaque section et chaque champ est facultatif. Ce que vous omettez ne
contraint rien.

| Champ | Type | Refuse |
| ----- | ---- | ------ |
| `repo.locked` | liste de [champs `repository`](../repo/#repository) | Un dépôt qui règle l'un de ces champs |
| `repo.allowed_overrides` | liste de champs `repository` | Un dépôt qui règle un champ absent de la liste |
| `rulesets.allow_repo_level` | booléen | Avec `false` : un `rulesets.yml` de dépôt |
| `rulesets.min_required_approvers` | entier | Une règle `pull_request` dont le `required_approving_review_count` est plus bas |
| `teams.allow_repo_level` | booléen | Avec `false` : un `teams.yml` de dépôt |
| `teams.max_permission` | permission | Une équipe au-dessus : `pull` < `triage` < `push` < `maintain` < `admin` |
| `teams.required_teams[]` | `slug`, `min_permission` | Une liste d'équipes fusionnée sans l'équipe, ou avec elle sous `min_permission` |
| `teams.permission_by_pattern[]` | `pattern`, `allowed_permissions` | Une équipe dont le slug correspond à `pattern` avec une permission non listée |
| `security.locked` | booléen | Avec `true` : un dépôt qui règle un champ de [`security.yml`](../security/) à `false` |
| `actions.allow_repo_level` | booléen | Avec `false` : un `actions.yml` de dépôt |
| `environments.allow_repo_level` | booléen | Avec `false` : un `environments.yml` de dépôt |
| `environments.production_requires_reviewers` | booléen | Avec `true` : un environnement nommé `production` qui a moins de réviseurs que `production_min_reviewers` |
| `environments.production_min_reviewers` | entier | Par défaut `1` |

`pattern` s'applique aux slugs d'équipe : `*` correspond à tout caractère
sauf `/`, `**` à tout caractère, `?` à un seul, et la casse est ignorée. Chaque
`slug` de `teams.required_teams` et chaque `pattern` de
`teams.permission_by_pattern` n'apparaît qu'une fois.

`/api/validate` ne vérifie pas ce fichier : un fichier invalide arrête
chaque réconciliation jusqu'à sa correction, alors fusionnez-le par une
demande de tirage revue.
