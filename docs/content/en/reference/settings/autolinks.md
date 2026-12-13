---
title: autolinks.yml
description: "Autolink references that turn a prefix and a number into a link to another system."
translationKey: reference-settings-autolinks
weight: 8
---

`autolinks.yml` manages autolink references, matched by `key_prefix`. An
autolink on GitHub whose prefix the file does not list is deleted.

## Example {#example}

```yaml
_version: 1
autolinks:
  - key_prefix: "JIRA-"
    url_template: "https://jira.example.com/browse/JIRA-<num>"
    is_alphanumeric: false
```

## Fields {#fields}

`autolinks` is a list of at least one autolink, each with its own `key_prefix`.

| Field | Type | Values |
| ----- | ---- | ------ |
| `key_prefix` | string, required | The prefix GitHub looks for, such as `JIRA-` |
| `url_template` | string, required | The link, with `<num>` where the reference goes; a template without `<num>` is refused |
| `is_alphanumeric` | boolean | Accept letters as well as digits after the prefix |

GitHub sends no event when an autolink changes, so one edited outside the
App is not reported as [drift](../../../concepts/drift/).
