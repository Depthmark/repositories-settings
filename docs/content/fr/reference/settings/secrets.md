---
title: secrets.yml
description: "Les noms des secrets Actions du dépôt ; leurs valeurs viennent d'ailleurs."
translationKey: reference-settings-secrets
weight: 12
---

`secrets.yml` liste les noms des secrets GitHub Actions du dépôt, associés
par `name`. Le service ne gère que les noms et n'écrit jamais de valeur :
les valeurs viennent d'un magasin distinct.

- Un secret présent sur GitHub dont le fichier ne liste pas le nom est
  **supprimé**.
- Un nom listé qui n'a pas encore de valeur sur GitHub est signalé comme en
  attente d'une valeur. C'est l'état normal jusqu'à ce que la valeur soit
  fournie, pas une erreur.

{{< callout type="warning" >}}
`repository_secrets: []` est refusé, car une liste sans nom supprimerait tous
les secrets du dépôt. Pour laisser les secrets tranquilles, supprimez plutôt le fichier.
{{< /callout >}}

## Exemple {#example}

```yaml
_version: 1
repository_secrets:
  - name: NPM_TOKEN
  - name: SLACK_WEBHOOK_URL
```

## Champs {#fields}

`repository_secrets` est une liste d'au moins un secret, chacun avec son propre `name`.

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `repository_secrets[].name` | chaîne | Lettres majuscules, chiffres et `_`, sans commencer par un chiffre |
