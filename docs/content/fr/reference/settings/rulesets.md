---
title: rulesets.yml
description: "Les rulesets du dépôt, avec leurs règles écrites comme l'API de GitHub les prend."
translationKey: reference-settings-rulesets
weight: 3
---

`rulesets.yml` gère les rulesets du dépôt, associés par `name`. Un ruleset
présent sur GitHub que le fichier ne liste pas est supprimé.

Les règles partent vers GitHub telles qu'écrites : un `type` plus une table
`parameters` libre, exactement comme les documente
[l'API des rulesets de GitHub](https://docs.github.com/fr/rest/repos/rules).
Le service ne vérifie pas les paramètres des règles : un type de règle que
GitHub ajoutera demain fonctionne dès aujourd'hui.

## Exemple {#example}

```yaml
_version: 1
rulesets:
  - name: protect-default-branch
    target: branch
    enforcement: active
    conditions:
      ref_name:
        include: ["~DEFAULT_BRANCH"]
        exclude: []
    bypass_actors:
      - actor_type: OrganizationAdmin
        actor_id: 1
        bypass_mode: always
    rules:
      - type: deletion
      - type: non_fast_forward
      - type: pull_request
        parameters:
          required_approving_review_count: 1
          dismiss_stale_reviews_on_push: true
          require_code_owner_review: false
          require_last_push_approval: false
          required_review_thread_resolution: true
```

## Champs {#fields}

`rulesets` est une liste d'au moins un ruleset, chacun avec son propre `name`.

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `name` | chaîne, obligatoire | 100 caractères au plus ; la clé par laquelle un ruleset est associé |
| `target` | chaîne, obligatoire | `branch`, `tag` |
| `enforcement` | chaîne, obligatoire | `active`, `disabled`, `evaluate` |
| `conditions.ref_name.include` | liste de chaînes | Motifs de référence, comme `~DEFAULT_BRANCH` ou `refs/heads/release/*` |
| `conditions.ref_name.exclude` | liste de chaînes | |
| `bypass_actors[].actor_type` | chaîne, obligatoire | Tel que GitHub le prend, comme `Team`, `Integration`, `RepositoryRole`, `OrganizationAdmin` |
| `bypass_actors[].actor_id` | entier | L'identifiant de l'équipe, de l'App ou du rôle |
| `bypass_actors[].bypass_mode` | chaîne, obligatoire | Tel que GitHub le prend, comme `always` ou `pull_request` |
| `rules[].type` | chaîne, obligatoire | Un type de règle GitHub, comme `pull_request` ou `required_status_checks` |
| `rules[].parameters` | table | Les paramètres de la règle, gardés tels qu'écrits |

`rules` exige au moins une règle.

## Politique de l'organisation {#org-policy}

[`policy.yml`](../policy/) peut interdire les rulesets de dépôt avec
`rulesets.allow_repo_level: false`, et fixer un plancher au
`required_approving_review_count` de chaque règle `pull_request` avec
`rulesets.min_required_approvers`.

## Dérive {#drift}

Un événement `repository_ruleset` lance une [vérification de dérive](../../../concepts/drift/).
