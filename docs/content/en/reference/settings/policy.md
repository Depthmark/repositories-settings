---
title: policy.yml
description: "The org admin policy every repository's merged settings must meet, read from the admin repository only."
translationKey: reference-settings-policy
weight: 16
---

`policy.yml` lives in the [org admin repository](../../../concepts/org-layering-and-policy/),
at `.github/settings/policy.yml`, and constrains what every other
repository may configure. A repository's own `policy.yml` is not read.

Every rule below reports an **error** that refuses the reconcile before any
live setting is read or written, names the field in the pull request comment,
and counts in `policy_violations_total`. Rules about what a repository may
override look at the repository's own files; rules about minimums look at
the merged result.

## Example {#example}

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

## Fields {#fields}

Every section and field is optional. One you leave out does not constrain.

| Field | Type | Refuses |
| ----- | ---- | ------- |
| `repo.locked` | list of [`repository` fields](../repo/#repository) | A repository that sets one of these fields |
| `repo.allowed_overrides` | list of `repository` fields | A repository that sets a field not in the list |
| `rulesets.allow_repo_level` | boolean | With `false`: a repository `rulesets.yml` |
| `rulesets.min_required_approvers` | integer | A `pull_request` rule whose `required_approving_review_count` is lower |
| `teams.allow_repo_level` | boolean | With `false`: a repository `teams.yml` |
| `teams.max_permission` | permission | A team above it: `pull` < `triage` < `push` < `maintain` < `admin` |
| `teams.required_teams[]` | `slug`, `min_permission` | A merged team list without the team, or with it below `min_permission` |
| `teams.permission_by_pattern[]` | `pattern`, `allowed_permissions` | A team whose slug matches `pattern` with a permission not listed |
| `security.locked` | boolean | With `true`: a repository that sets any [`security.yml`](../security/) field to `false` |
| `actions.allow_repo_level` | boolean | With `false`: a repository `actions.yml` |
| `environments.allow_repo_level` | boolean | With `false`: a repository `environments.yml` |
| `environments.production_requires_reviewers` | boolean | With `true`: an environment named `production` with fewer reviewers than `production_min_reviewers` |
| `environments.production_min_reviewers` | integer | Default `1` |

`pattern` matches team slugs: `*` matches any characters except `/`, `**`
matches any characters, `?` matches one, and case is ignored. Each `slug` of
`teams.required_teams` and each `pattern` of `teams.permission_by_pattern`
appears once.

`/api/validate` does not check this file: an invalid one stops every
reconcile until it is fixed, so merge it through a reviewed pull request.
