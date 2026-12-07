---
title: custom-properties.yml
description: "Values of the organization's custom properties for this repository."
translationKey: reference-settings-custom-properties
weight: 15
---

`custom-properties.yml` sets this repository's values for custom properties
the organization has defined. Only the properties you list are written; a
property you leave out keeps its value.

## Example {#example}

```yaml
_version: 1
custom_properties:
  team: payments
  tier: "1"
  pci: true
  languages: [go, typescript]
```

## Fields {#fields}

`custom_properties` maps each property name to its value, with at least one
property.

| Value | Type |
| ----- | ---- |
| Text or single select | string |
| Multi select | list of strings |
| True or false | boolean |

The property must already be defined at the organization level. Values are
kept as written: `yes` stays the string `"yes"`.

## Drift {#drift}

A `custom_property_values` event starts a [drift check](../../../concepts/drift/).
