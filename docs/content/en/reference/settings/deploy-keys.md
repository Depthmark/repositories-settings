---
title: deploy-keys.yml
description: "SSH deploy keys, matched by title, with their public key and access level."
translationKey: reference-settings-deploy-keys
weight: 14
---

`deploy-keys.yml` manages the repository's deploy keys, matched by `title`.
A deploy key on GitHub whose title the file does not list is deleted.

GitHub never returns a key's material, so the service compares titles and
`read_only` only. To replace a key, give the new one a new title: the old
title then leaves the file and its key is deleted. GitHub has no update for
deploy keys, so a changed `read_only` replaces the key.

## Example {#example}

```yaml
_version: 1
deploy_keys:
  - title: ci-deploy
    key: ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIJcXDuKyc3ELPrnMWG1GHoRmyHb4yMRLBXyCF7DXc0d0 ci@example.com
    read_only: true
```

## Fields {#fields}

`deploy_keys` is a list of at least one key, each with its own `title`.

| Field | Type | Values |
| ----- | ---- | ------ |
| `title` | string, required | The key's name on GitHub; the key it is matched by |
| `key` | string, required | The public key, such as `ssh-ed25519 AAAA…` |
| `read_only` | boolean | `false` lets the key push |

## Not supported yet {#not-supported-yet}

`key_ref` parses but is refused: the service has no secret store to resolve
a reference against. Inline the public key under `key`.

## Drift {#drift}

A `deploy_key` event starts a [drift check](../../../concepts/drift/).
