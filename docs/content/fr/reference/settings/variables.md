---
title: variables.yml
description: "Les variables GitHub Actions du dépôt, avec leurs valeurs."
translationKey: reference-settings-variables
weight: 13
---

`variables.yml` gère les variables GitHub Actions du dépôt, associées par
`name`. Une variable présente sur GitHub que le fichier ne liste pas est
supprimée. Les valeurs sont écrites telles qu'elles apparaissent dans le
fichier : gardez-en donc les secrets à l'écart, et utilisez
[`secrets.yml`](../secrets/) pour ceux-ci.

## Exemple {#example}

```yaml
_version: 1
variables:
  - name: DEPLOY_REGION
    value: ca-central-1
  - name: NODE_VERSION
    value: "22"
```

## Champs {#fields}

`variables` est une liste d'au moins une variable, chacune avec son propre `name`.

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `name` | chaîne, obligatoire | Lettres majuscules, chiffres et `_`, sans commencer par un chiffre |
| `value` | chaîne, obligatoire | Mettez entre guillemets une valeur que YAML lirait comme un nombre ou un booléen |

GitHub n'envoie aucun événement quand une variable change : une variable
modifiée hors de l'App n'est donc pas signalée comme une
[dérive](../../../concepts/drift/).
