---
title: deploy-keys.yml
description: "Les clés de déploiement SSH, associées par titre, avec leur clé publique et leur niveau d'accès."
translationKey: reference-settings-deploy-keys
weight: 14
---

`deploy-keys.yml` gère les clés de déploiement du dépôt, associées par
`title`. Une clé de déploiement présente sur GitHub dont le fichier ne liste
pas le titre est supprimée.

GitHub ne renvoie jamais le contenu d'une clé : le service ne compare donc
que les titres et `read_only`. Pour remplacer une clé, donnez un nouveau
titre à la nouvelle : l'ancien titre quitte alors le fichier et sa clé est
supprimée. GitHub ne permet pas de mettre à jour une clé de déploiement :
un `read_only` modifié remplace donc la clé.

## Exemple {#example}

```yaml
_version: 1
deploy_keys:
  - title: ci-deploy
    key: ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIJcXDuKyc3ELPrnMWG1GHoRmyHb4yMRLBXyCF7DXc0d0 ci@example.com
    read_only: true
```

## Champs {#fields}

`deploy_keys` est une liste d'au moins une clé, chacune avec son propre `title`.

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `title` | chaîne, obligatoire | Le nom de la clé sur GitHub ; la clé par laquelle elle est associée |
| `key` | chaîne, obligatoire | La clé publique, comme `ssh-ed25519 AAAA…` |
| `read_only` | booléen | `false` permet à la clé de pousser |

## Pas encore pris en charge {#not-supported-yet}

`key_ref` est analysé mais refusé : le service n'a pas de magasin de
secrets où résoudre une référence. Indiquez la clé publique en ligne sous
`key`.

## Dérive {#drift}

Un événement `deploy_key` lance une [vérification de dérive](../../../concepts/drift/).
