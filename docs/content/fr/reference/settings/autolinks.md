---
title: autolinks.yml
description: "Les autoliens qui transforment un préfixe et un numéro en lien vers un autre système."
translationKey: reference-settings-autolinks
weight: 8
---

`autolinks.yml` gère les autoliens, associés par `key_prefix`. Un autolien
présent sur GitHub dont le fichier ne liste pas le préfixe est supprimé.

## Exemple {#example}

```yaml
_version: 1
autolinks:
  - key_prefix: "JIRA-"
    url_template: "https://jira.example.com/browse/JIRA-<num>"
    is_alphanumeric: false
```

## Champs {#fields}

`autolinks` est une liste d'au moins un autolien, chacun avec son propre `key_prefix`.

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `key_prefix` | chaîne, obligatoire | Le préfixe que GitHub cherche, comme `JIRA-` |
| `url_template` | chaîne, obligatoire | Le lien, avec `<num>` à la place de la référence ; un modèle sans `<num>` est refusé |
| `is_alphanumeric` | booléen | Accepter des lettres en plus des chiffres après le préfixe |

GitHub n'envoie aucun événement quand un autolien change : un autolien
modifié hors de l'App n'est donc pas signalé comme une
[dérive](../../../concepts/drift/).
