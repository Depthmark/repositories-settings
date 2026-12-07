---
title: What it manages
description: "A setting you never mention is left alone, a list you declare is authoritative, and some settings stay in the GitHub UI."
translationKey: concepts-what-is-managed
weight: 2
---

A repository has far more configuration than this service reconciles.
[`docs/ui-only-settings.md`](https://github.com/Depthmark/repositories-settings/blob/16d76e3/docs/ui-only-settings.md)
is the full inventory of what stays in the GitHub UI, with the reason for
each: whether it has no API, is deliberately out of scope, belongs to the
organization rather than the repository, or is simply not wired up yet.

Two things it is worth knowing before reading anything else:

- A scalar setting you never mention in YAML is left exactly as it is.
- A declared **collection** is authoritative: a webhook, autolink, deploy key,
  variable, team binding, collaborator, environment or ruleset that
  exists on GitHub but is absent from your YAML is deleted. So is any
  branch-protection sub-setting you omit from a branch you do list,
  including `lock_branch`, `block_creations` and `allow_fork_syncing`:
  a branch locked in the GitHub UI is unlocked by the next apply unless
  `branches.yml` sets `lock_branch: true`, and the dry run shows it.
  An undeclared collection remains unmanaged.

[Settings files](../../reference/settings/) says, for each file, which of
the two rules applies and how list items are matched.
