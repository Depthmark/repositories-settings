---
title: variables.yml
description: "The repository's GitHub Actions variables, with their values."
translationKey: reference-settings-variables
weight: 13
---

`variables.yml` manages the repository's GitHub Actions variables, matched
by `name`. A variable on GitHub that the file does not list is deleted.
Values are written as they appear in the file, so keep secrets out of it:
use [`secrets.yml`](../secrets/) for those.

## Example {#example}

```yaml
_version: 1
variables:
  - name: DEPLOY_REGION
    value: ca-central-1
  - name: NODE_VERSION
    value: "22"
```

## Fields {#fields}

`variables` is a list of at least one variable, each with its own `name`.

| Field | Type | Values |
| ----- | ---- | ------ |
| `name` | string, required | Uppercase letters, digits and `_`, not starting with a digit |
| `value` | string, required | Quote a value YAML would read as a number or a boolean |

GitHub sends no event when a variable changes, so one edited outside the
App is not reported as [drift](../../../concepts/drift/).
