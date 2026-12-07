---
title: custom-properties.yml
description: "Les valeurs de ce dépôt pour les propriétés personnalisées de l'organisation."
translationKey: reference-settings-custom-properties
weight: 15
---

`custom-properties.yml` règle les valeurs de ce dépôt pour les propriétés
personnalisées que l'organisation a définies. Seules les propriétés que
vous listez sont écrites ; une propriété que vous omettez garde sa valeur.

## Exemple {#example}

```yaml
_version: 1
custom_properties:
  team: payments
  tier: "1"
  pci: true
  languages: [go, typescript]
```

## Champs {#fields}

`custom_properties` associe chaque nom de propriété à sa valeur, avec au
moins une propriété.

| Valeur | Type |
| ------ | ---- |
| Texte ou sélection simple | chaîne |
| Sélection multiple | liste de chaînes |
| Vrai ou faux | booléen |

La propriété doit déjà être définie au niveau de l'organisation. Les
valeurs sont gardées telles qu'écrites : `yes` reste la chaîne `"yes"`.

## Dérive {#drift}

Un événement `custom_property_values` lance une [vérification de dérive](../../../concepts/drift/).
