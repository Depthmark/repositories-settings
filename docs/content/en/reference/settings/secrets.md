---
title: secrets.yml
description: "The names of the repository's Actions secrets; their values come from somewhere else."
translationKey: reference-settings-secrets
weight: 12
---

`secrets.yml` lists the names of the repository's GitHub Actions secrets,
matched by `name`. The service manages names only and never writes a value:
values come from a separate store.

- A secret on GitHub whose name the file does not list is **deleted**.
- A listed name with no value on GitHub yet is reported as needing one. It
  is the normal state until the value is provisioned, not an error.

{{< callout type="warning" >}}
`repository_secrets: []` is refused, since a list of no names would delete every
repository secret. To leave secrets alone, delete the file instead.
{{< /callout >}}

## Example {#example}

```yaml
_version: 1
repository_secrets:
  - name: NPM_TOKEN
  - name: SLACK_WEBHOOK_URL
```

## Fields {#fields}

`repository_secrets` is a list of at least one secret, each with its own `name`.

| Field | Type | Values |
| ----- | ---- | ------ |
| `repository_secrets[].name` | string | Uppercase letters, digits and `_`, not starting with a digit |
