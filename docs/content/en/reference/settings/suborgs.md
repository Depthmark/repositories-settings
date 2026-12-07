---
title: suborgs.yml
description: "Suborg tiers between the organization and the repository, and which repositories each one applies to."
translationKey: reference-settings-suborgs
weight: 17
---

`suborgs.yml` lives in the [org admin repository](../../../concepts/org-layering-and-policy/),
at `.github/settings/suborgs.yml`. It declares tiers of settings that apply
between the organization's defaults and a repository's own files, to the
repositories each tier matches.

A tier's settings are ordinary settings files in
`.github/settings/suborgs/<name>/`, such as
`.github/settings/suborgs/payments/branches.yml`. Tiers apply in the order
they are declared, and the last one to set a resource wins.

## Example {#example}

```yaml
_version: 1
suborgs:
  - name: payments
    match:
      repos: ["payments-*", "acme/billing"]
  - name: sandbox
    match:
      repos: ["sandbox-**"]
```

## Fields {#fields}

| Field | Type | Values |
| ----- | ---- | ------ |
| `suborgs[].name` | string, required | The tier's directory under `suborgs/`: one path segment, unique |
| `suborgs[].match.repos` | list of globs | Repository names or `owner/name` |
| `suborgs[].match.teams` | list of team slugs | Parsed, but never matches in this executable |
| `suborgs[].match.custom_properties` | map | Parsed, but never matches in this executable |

In `repos`, `*` matches any characters except `/`, `**` matches any
characters, `?` matches one, and case is ignored. A `match` with no
criteria matches nothing, and several criteria must all match. The service
does not fetch a repository's teams or custom properties, so a tier that
requires either never applies.

`/api/validate` does not check this file: an invalid one stops every
reconcile until it is fixed, so merge it through a reviewed pull request.
