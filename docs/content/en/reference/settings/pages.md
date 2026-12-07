---
title: pages.yml
description: "GitHub Pages build type, source branch and folder, custom domain and HTTPS."
translationKey: reference-settings-pages
weight: 11
---

`pages.yml` configures GitHub Pages for the repository. A field you leave
out is not managed.

## Example {#example}

```yaml
_version: 1
pages:
  build_type: legacy
  source:
    branch: gh-pages
    path: /
  cname: docs.example.com
  https_enforced: true
```

## Fields {#fields}

| Field | Type | Values |
| ----- | ---- | ------ |
| `build_type` | string | `legacy` (build from a branch), `workflow` (build with GitHub Actions) |
| `source.branch` | string, required with `source` | The branch Pages builds from |
| `source.path` | string, required with `source` | `/` or `/docs` |
| `cname` | string | A custom domain |
| `https_enforced` | boolean | |

GitHub sends no event when Pages settings change, so a change made outside
the App is not reported as [drift](../../../concepts/drift/).
