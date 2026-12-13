---
title: collaborators.yml
description: "The users granted access to the repository directly, and at which permission."
translationKey: reference-settings-collaborators
weight: 5
---

`collaborators.yml` manages direct grants, matched by `username`. A direct
collaborator on GitHub that the file does not list is removed. Access a
user has through organization membership or a team is not a direct grant,
and this file never touches it.

## Example {#example}

```yaml
_version: 1
collaborators:
  - username: octocat
    permission: push
  - username: hubot
    permission: triage
```

## Fields {#fields}

`collaborators` is a list of at least one collaborator, each with its own `username`.

| Field | Type | Values |
| ----- | ---- | ------ |
| `username` | string, required | The user's GitHub login |
| `permission` | string, required | `pull`, `triage`, `push`, `maintain`, `admin` |

## Drift {#drift}

A `member` event starts a [drift check](../../../concepts/drift/).
