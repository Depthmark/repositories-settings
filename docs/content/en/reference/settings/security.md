---
title: security.yml
description: "Dependabot alerts and fixes, secret scanning and push protection, and private vulnerability reporting."
translationKey: reference-settings-security
weight: 10
---

`security.yml` turns the repository's security features on or off. Each
field you write is sent to the endpoint that owns it; one you leave out is
not managed.

## Example {#example}

```yaml
_version: 1
security:
  vulnerability_alerts: true
  automated_security_fixes: true
  secret_scanning: true
  secret_scanning_push_protection: true
  private_vulnerability_reporting: true
```

## Fields {#fields}

| Field | Type | Values |
| ----- | ---- | ------ |
| `vulnerability_alerts` | boolean | Dependabot alerts |
| `automated_security_fixes` | boolean | Dependabot security updates |
| `secret_scanning` | boolean | |
| `secret_scanning_push_protection` | boolean | |
| `private_vulnerability_reporting` | boolean | |

## Org policy {#org-policy}

With `security.locked: true` in [`policy.yml`](../policy/), a repository
that sets any of these to `false` is refused.

## Drift {#drift}

A `security_and_analysis` event starts a [drift check](../../../concepts/drift/).
