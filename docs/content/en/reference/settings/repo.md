---
title: repo.yml
description: "Repository settings (description, features, merge options, visibility) and topics."
translationKey: reference-settings-repo
weight: 1
---

`repo.yml` sets the repository's own settings under `repository`, and its
topics under `topics`. Both run in Phase A, before every other file.

## Example {#example}

```yaml
_version: 1
repository:
  description: Payments API
  homepage: https://payments.example.com
  visibility: private
  has_issues: true
  has_projects: false
  has_wiki: false
  allow_squash_merge: true
  allow_merge_commit: false
  allow_rebase_merge: false
  allow_auto_merge: true
  delete_branch_on_merge: true
  squash_merge_commit_title: PR_TITLE
  squash_merge_commit_message: PR_BODY
topics: [payments, api, go]
```

## `repository` fields {#repository}

Every field is optional. One you leave out is not managed.

| Field | Type | Values |
| ----- | ---- | ------ |
| `description` | string | Any text |
| `homepage` | string | A URL with a scheme, such as `https://…`, or `""` |
| `private` | boolean | |
| `visibility` | string | `public`, `private`, `internal` |
| `has_issues` | boolean | |
| `has_projects` | boolean | |
| `has_wiki` | boolean | |
| `has_discussions` | boolean | |
| `is_template` | boolean | |
| `allow_squash_merge` | boolean | |
| `allow_merge_commit` | boolean | |
| `allow_rebase_merge` | boolean | |
| `allow_auto_merge` | boolean | |
| `allow_update_branch` | boolean | |
| `delete_branch_on_merge` | boolean | |
| `squash_merge_commit_title` | string | `PR_TITLE`, `COMMIT_OR_PR_TITLE` |
| `squash_merge_commit_message` | string | `PR_BODY`, `COMMIT_MESSAGES`, `BLANK` |
| `merge_commit_title` | string | `PR_TITLE`, `MERGE_MESSAGE` |
| `merge_commit_message` | string | `PR_BODY`, `PR_TITLE`, `BLANK` |
| `archived` | boolean | |
| `web_commit_signoff_required` | boolean | |

## `topics` {#topics}

A list of at most 20 topics, each lowercase letters, digits and hyphens,
starting with a letter or digit, at most 50 characters. The list replaces
the repository's topics; leave `topics` out to keep them as they are.

## Org policy {#org-policy}

`policy.repo.locked` and `policy.repo.allowed_overrides` in
[`policy.yml`](../policy/) name these `repository` fields, such as
`visibility`, to stop a repository from overriding them.
