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
   App dry-runs the pull request head and posts the planned changes, or
   the validation errors, as a sticky comment.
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
