---
title: webhooks.yml
description: "Repository webhooks, matched by URL, with their content type, events and state."
translationKey: reference-settings-webhooks
weight: 7
---

`webhooks.yml` manages repository webhooks, matched by `url`. A webhook on
GitHub whose URL the file does not list is deleted.

## Example {#example}

```yaml
_version: 1
webhooks:
  - url: https://ci.example.com/github/hook
    content_type: json
    active: true
    events: [push, pull_request]
```

## Fields {#fields}

`webhooks` is a list of at least one webhook, each with its own `url`.

| Field | Type | Values |
| ----- | ---- | ------ |
| `url` | string, required | An `http://` or `https://` URL; the key a webhook is matched by |
| `content_type` | string | `json`, `form` |
| `insecure_ssl` | boolean | Skip TLS verification of the URL |
| `active` | boolean | |
| `events` | list of strings | At least one GitHub event name; leave the key out to keep the events as they are |

## Not supported yet {#not-supported-yet}

`secret_ref` parses but is refused: the webhook secret is not applied. Set
the secret in the GitHub UI, or remove the key.

GitHub sends no event when a webhook changes, so a webhook edited outside
the App is not reported as [drift](../../../concepts/drift/).
