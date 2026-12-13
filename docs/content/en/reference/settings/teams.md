---
title: teams.yml
description: "The organization teams that have access to the repository, and at which permission."
translationKey: reference-settings-teams
weight: 4
---

`teams.yml` binds organization teams to the repository, matched by `slug`.
A team bound on GitHub that the file does not list is unbound.

## Example {#example}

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

## Fields {#fields}

`teams` is a list of at least one team, each with its own `slug`.

| Field | Type | Values |
| ----- | ---- | ------ |
| `slug` | string, required | The team's slug in the organization |
| `permission` | string, required | `pull`, `triage`, `push`, `maintain`, `admin` |

## Org policy {#org-policy}

[`policy.yml`](../policy/) can forbid repository team lists, cap the
permission, require teams, and allow permissions per slug pattern, under
`policy.teams`.

## Drift {#drift}

A `team_add` event, and a `team` event with the action
`added_to_repository`, `removed_from_repository` or `edited`, starts a
[drift check](../../../concepts/drift/).
