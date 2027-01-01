---
title: Manage a repository
description: "Install the App, open a pull request that adds .github/settings/*.yml, read the planned changes, and merge to apply them."
translationKey: get-started-manage-a-repository
weight: 3
---

A managed repository needs no workflow. The GitHub App does the work
from its webhooks:

1. Install the App on the repository, or on every repository of the
   organization. See [Register the App](../register-the-app/).
2. Open a pull request that adds or edits `.github/settings/*.yml`. The
   App dry-runs the pull request head, posts the planned changes, or the
   validation errors, as a sticky comment, and reports the verdict as the
   `repo-settings` check. A pull request from a fork, or opened by a user
   below write permission, never changes settings: it gets no dry run and
   no comment, and its check fails. To take such a change, open it again
   from a branch of the repository.
3. Merge it. The push to the default branch applies the configuration.
   Use the [PR commands](../../reference/pr-commands/) to refresh the diff
   or re-apply without a new commit.

## A first pull request {#a-first-pull-request}

Each file manages one part of the repository, and a file you leave out
leaves that part as it is. These two set the merge options and protect
`main`:

```yaml
# .github/settings/repo.yml
_version: 1
repository:
  description: Payments API
  has_wiki: false
  allow_squash_merge: true
  allow_merge_commit: false
  allow_rebase_merge: false
  delete_branch_on_merge: true
topics: [payments, api]
```

```yaml
# .github/settings/branches.yml
_version: 1
branches:
  - pattern: main
    required_pull_request_reviews:
      required_approving_review_count: 1
      dismiss_stale_reviews: true
    required_linear_history: true
```

{{< callout type="warning" >}}
`branches.yml` owns the whole protection of each branch it lists. A protection
setting you leave out of a listed branch is turned off, and the dry run shows it.
{{< /callout >}}

[Settings files](../../reference/settings/) documents every file and field.

## Require the check {#require-the-check}

The App reports one check, `repo-settings`, on each pull request into the
default branch:

| Conclusion | When |
| ---------- | ---- |
| `success`  | The pull request changes nothing under `.github/settings/`, or its settings already match GitHub |
| `neutral`  | Its settings apply changes on merge |
| `failure`  | Its settings are invalid, a section cannot apply, org policy refuses them, or the dry run could not finish; or it changes settings from a fork, or its author has less than write permission, which no re-run or command changes |

A ruleset that requires the check lets a pull request merge on `success`
and `neutral`. Pin the check to the App's ID, shown on the App's settings
page, so no workflow or other App can report it, and give the rule no
bypass actor: the check is what stops a fork from changing your settings,
since once its commits are merged, the App applies them as any other.
GitHub accepts the App as the source once it has reported the check, so
open one pull request first.

For one repository, add the ruleset to `.github/settings/rulesets.yml`,
beside the rulesets the file already lists:

```yaml
# .github/settings/rulesets.yml
_version: 1
rulesets:
  - name: require-repo-settings
    target: branch
    enforcement: active
    conditions:
      ref_name:
        include: ["~DEFAULT_BRANCH"]
        exclude: []
    rules:
      - type: required_status_checks
        parameters:
          strict_required_status_checks_policy: false
          required_status_checks:
            - context: repo-settings
              integration_id: 123456
```

For every repository of an organization, an owner creates an organization
ruleset instead, which no repository can remove:

```bash
gh api orgs/ORG/rulesets --method POST --input - <<'EOF'
{
  "name": "require-repo-settings",
  "target": "branch",
  "enforcement": "active",
  "conditions": {
    "ref_name": {"include": ["~DEFAULT_BRANCH"], "exclude": []},
    "repository_name": {"include": ["~ALL"], "exclude": []}
  },
  "rules": [{
    "type": "required_status_checks",
    "parameters": {
      "strict_required_status_checks_policy": false,
      "required_status_checks": [{"context": "repo-settings", "integration_id": 123456}]
    }
  }]
}
EOF
```

{{< callout type="warning" >}}
Target only repositories where the App is installed. A pull request in any
other targeted repository never gets the check, so it cannot merge.
{{< /callout >}}

## Check a file before you commit {#check-a-file}

`POST /api/validate` parses files without reading GitHub and needs no
credential:

```bash
jq -n --rawfile repo .github/settings/repo.yml \
  '{files: [{name: "repo.yml", content: $repo}]}' |
  curl -s -X POST http://localhost:8080/api/validate \
    -H 'Content-Type: application/json' -d @-
```

It answers `200` when every file is valid and `422` with each issue when one
is not. It does not resolve org policy or inspect live GitHub state.

## The HTTP API {#the-http-api}

The [HTTP API](../../reference/api/) is for operators who script a run,
for example from a GitHub Actions job that sends its OIDC token (see
[API authentication](../../reference/api/#api-authentication)). Do not add
a workflow that calls `/api/check` on pull requests: the App already
comments there, and both would post.
