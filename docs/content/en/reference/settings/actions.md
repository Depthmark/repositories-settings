---
title: actions.yml
description: "GitHub Actions permissions, the allowed actions, and the default GITHUB_TOKEN permissions."
translationKey: reference-settings-actions
weight: 9
---

`actions.yml` sets whether GitHub Actions runs, which actions it may use,
and what the `GITHUB_TOKEN` may do by default. Each field you write is sent
to the GitHub endpoint that owns it; one you leave out is not managed.

## Example {#example}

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

## Fields {#fields}

| Field | Type | Values |
| ----- | ---- | ------ |
| `enabled` | boolean | Run GitHub Actions in this repository |
| `allowed_actions` | string | `all`, `local_only`, `selected` |
| `github_owned_allowed` | boolean | With `selected`: allow actions GitHub owns |
| `verified_allowed` | boolean | With `selected`: allow actions from verified creators |
| `patterns_allowed` | list of strings | With `selected`: the actions and workflows allowed by name pattern |
| `default_workflow_permissions` | string | `read`, `write`: the default `GITHUB_TOKEN` permissions |
| `can_approve_pull_request_reviews` | boolean | Let `GITHUB_TOKEN` approve pull requests |

The allow-list exists only once `allowed_actions` is `selected`; the
service writes that first when both change.

## Org policy {#org-policy}

[`policy.yml`](../policy/) can forbid this file in repositories with
`actions.allow_repo_level: false`.

GitHub sends no event when these settings change, so a change made outside
the App is not reported as [drift](../../../concepts/drift/).
