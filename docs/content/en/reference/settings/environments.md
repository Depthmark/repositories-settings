---
title: environments.yml
description: "Deployment environments with their wait timer, required reviewers and deployment branch policy."
translationKey: reference-settings-environments
weight: 6
---

`environments.yml` manages deployment environments, matched by `name`. An
environment on GitHub that the file does not list is deleted.

## Example {#example}

```yaml
_version: 1
environments:
  - name: staging
    deployment_branch_policy:
      protected_branches: true
      custom_branch_policies: false
  - name: production
    wait_timer: 30
    prevent_self_review: true
    reviewers:
      - type: Team
        id: "4567890"
    deployment_branch_policy:
      protected_branches: true
      custom_branch_policies: false
```

## Fields {#fields}

`environments` is a list of at least one environment, each with its own `name`.

| Field | Type | Values |
| ----- | ---- | ------ |
| `name` | string, required | The environment's name |
| `wait_timer` | integer | Minutes to wait before a deployment, `0` to `43200` |
| `prevent_self_review` | boolean | Stop the person who triggered a deployment from approving it |
| `reviewers[].type` | string, required | `User` or `Team` |
| `reviewers[].id` | string | The user's or team's numeric ID, quoted |
| `deployment_branch_policy.protected_branches` | boolean | Deploy only from protected branches |
| `deployment_branch_policy.custom_branch_policies` | boolean | Deploy from the branch patterns set in the GitHub UI |

At most 6 reviewers. GitHub takes exactly one of `protected_branches` and
`custom_branch_policies` as `true`; leave `deployment_branch_policy` out to
allow every branch.

## Not supported yet {#not-supported-yet}

These keys parse but are refused with an error that says what to do:

- `variables` and `secrets` under an environment: environment variables and
  secrets are not applied. Use [`variables.yml`](../variables/) for
  repository variables.
- `deployment_branch_policy.branch_policies`: named branch policies are not
  applied. Set `custom_branch_policies: true` and add the patterns in the
  GitHub UI.

## Org policy {#org-policy}

[`policy.yml`](../policy/) can forbid repository environments, and require
reviewers on an environment named `production`, under `policy.environments`.

GitHub sends no event when an environment changes, so one edited outside
the App is not reported as [drift](../../../concepts/drift/).
