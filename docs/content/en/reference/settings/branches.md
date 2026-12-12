---
title: branches.yml
description: "Branch protection for each branch you list, written as a whole record."
translationKey: reference-settings-branches
weight: 2
---

`branches.yml` protects the branches it lists through GitHub's branch
protection API. Branches you do not list keep their protection as it is.

{{< callout type="warning" >}}
Each listed branch's protection is written as a whole: a boolean you leave out is
set to `false`, and a section you leave out (`required_status_checks`,
`required_pull_request_reviews`, `restrictions`) is turned off. The dry run shows
every such change before the merge.
{{< /callout >}}

## Example {#example}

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

## Fields {#fields}

`branches` is a list of at least one entry, each with its own `pattern`.

| Field | Type | Values |
| ----- | ---- | ------ |
| `pattern` | string, required | The branch name, such as `main`. Use [`rulesets.yml`](../rulesets/) to match several branches. |
| `required_status_checks.strict` | boolean | Require the branch to be up to date before merging |
| `required_status_checks.contexts` | list of strings | Status check names that must pass |
| `enforce_admins` | boolean | Apply the rules to administrators too |
| `required_pull_request_reviews.required_approving_review_count` | integer | `0` to `6` |
| `required_pull_request_reviews.dismiss_stale_reviews` | boolean | |
| `required_pull_request_reviews.require_code_owner_reviews` | boolean | |
| `required_pull_request_reviews.require_last_push_approval` | boolean | |
| `restrictions.users` | list of logins | Who may push |
| `restrictions.teams` | list of team slugs | |
| `restrictions.apps` | list of App slugs | |
| `required_linear_history` | boolean | |
| `allow_force_pushes` | boolean | |
| `allow_deletions` | boolean | |
| `required_conversation_resolution` | boolean | |
| `block_creations` | boolean | |
| `lock_branch` | boolean | Make the branch read-only |
| `allow_fork_syncing` | boolean | |
| `required_signatures` | boolean | Written through its own endpoint, and only when you set it |

## Drift {#drift}

A `branch_protection_rule` event for a listed branch starts a
[drift check](../../../concepts/drift/).
