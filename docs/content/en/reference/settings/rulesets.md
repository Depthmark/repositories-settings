---
title: rulesets.yml
description: "Repository rulesets, with their rules written as GitHub's API takes them."
translationKey: reference-settings-rulesets
weight: 3
---

`rulesets.yml` manages the repository's rulesets, matched by `name`. A
ruleset on GitHub that the file does not list is deleted.

Rules go to GitHub as written: `type` plus a free-form `parameters` map,
exactly as [GitHub's rulesets API](https://docs.github.com/en/rest/repos/rules)
documents them. The service does not check rule parameters, so a rule kind
GitHub adds tomorrow works today.

## Example {#example}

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

## Fields {#fields}

`rulesets` is a list of at least one ruleset, each with its own `name`.

| Field | Type | Values |
| ----- | ---- | ------ |
| `name` | string, required | At most 100 characters; the key a ruleset is matched by |
| `target` | string, required | `branch`, `tag` |
| `enforcement` | string, required | `active`, `disabled`, `evaluate` |
| `conditions.ref_name.include` | list of strings | Ref patterns, such as `~DEFAULT_BRANCH` or `refs/heads/release/*` |
| `conditions.ref_name.exclude` | list of strings | |
| `bypass_actors[].actor_type` | string, required | As GitHub takes it, such as `Team`, `Integration`, `RepositoryRole`, `OrganizationAdmin` |
| `bypass_actors[].actor_id` | integer | The team, App or role ID |
| `bypass_actors[].bypass_mode` | string, required | As GitHub takes it, such as `always` or `pull_request` |
| `rules[].type` | string, required | A GitHub rule type, such as `pull_request` or `required_status_checks` |
| `rules[].parameters` | map | The rule's parameters, kept as written |

`rules` needs at least one rule.

## Org policy {#org-policy}

[`policy.yml`](../policy/) can forbid repository rulesets with
`rulesets.allow_repo_level: false`, and set a floor on the
`required_approving_review_count` of every `pull_request` rule with
`rulesets.min_required_approvers`.

## Drift {#drift}

A `repository_ruleset` event starts a [drift check](../../../concepts/drift/).
