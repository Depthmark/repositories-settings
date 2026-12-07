---
title: Org layering and policy
description: "An admin repository layers organization defaults and suborg tiers under every repository, and its policy refuses a configuration that breaks it."
translationKey: concepts-org-layering-and-policy
weight: 3
---

Set [`ORG_ADMIN_REPO`](../../reference/configuration/#optional) to layer
organization-wide defaults under every repository's own configuration and
to enforce an admin policy on the result. The admin repository uses the
same file names and envelopes as a managed repository:

```
.github/settings/*.yml               org-wide defaults
.github/settings/policy.yml          admin policy (locked fields, ceilings)
.github/settings/suborgs.yml         suborg tiers and what each matches
.github/settings/suborgs/<name>/*.yml   one tier's overrides
```

Layers resolve org → matching suborgs → repository, last writer winning
per resource. The merged result is then validated against the policy.
An error-severity violation refuses the reconcile before Phase A and is
reported in the PR comment; a warning is reported and does not block.
The repository's own layer is kept separate from the merge so the policy
can tell an override apart from an inherited value.

Each file is optional. An admin repository with no `policy.yml` is a
pure defaults layer; one with only `policy.yml` constrains repositories
without contributing settings. A configured admin repository must exist
and be readable by the App. Missing access, invalid configuration, or a
failed read stops reconciliation; it does not disable policy. Malformed
`ORG_ADMIN_REPO` values fail startup. The admin repository never governs
itself.

The executable supplies repository identity for suborg matching, so use
`match.repos` with repository-name or `owner/name` globs. The schema also
supports `teams` and `custom_properties`, but `main` does not fetch those
attributes: a tier requiring either cannot match in this executable.

The admin layer is cached for five minutes. Policy/default updates can
therefore take up to five minutes to affect later runs; failed loads are
retried by the next caller. There is no `/api/invalidate-cache` endpoint.

[`policy.yml`](../../reference/settings/policy/) and
[`suborgs.yml`](../../reference/settings/suborgs/) document every field of
the two admin files.
