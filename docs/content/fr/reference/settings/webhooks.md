---
title: webhooks.yml
description: "Les webhooks du dépôt, associés par URL, avec leur type de contenu, leurs événements et leur état."
translationKey: reference-settings-webhooks
weight: 7
---

`webhooks.yml` gère les webhooks du dépôt, associés par `url`. Un webhook
présent sur GitHub dont le fichier ne liste pas l'URL est supprimé.

## Exemple {#example}

```yaml
_version: 1
webhooks:
  - url: https://ci.example.com/github/hook
    content_type: json
    active: true
    events: [push, pull_request]
```

## Champs {#fields}

`webhooks` est une liste d'au moins un webhook, chacun avec son propre `url`.

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `url` | chaîne, obligatoire | Une URL `http://` ou `https://` ; la clé par laquelle un webhook est associé |
| `content_type` | chaîne | `json`, `form` |
| `insecure_ssl` | booléen | Ne pas vérifier le TLS de l'URL |
| `active` | booléen | |
| `events` | liste de chaînes | Au moins un nom d'événement GitHub ; omettez la clé pour garder les événements tels quels |

## Pas encore pris en charge {#not-supported-yet}

`secret_ref` est analysé mais refusé : le secret du webhook n'est pas
appliqué. Réglez le secret dans l'interface de GitHub, ou retirez la clé.

GitHub n'envoie aucun événement quand un webhook change : un webhook
modifié hors de l'App n'est donc pas signalé comme une
[dérive](../../../concepts/drift/).
