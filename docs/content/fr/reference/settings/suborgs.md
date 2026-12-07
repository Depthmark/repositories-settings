---
title: suborgs.yml
description: "Les niveaux de sous-organisation entre l'organisation et le dépôt, et les dépôts auxquels chacun s'applique."
translationKey: reference-settings-suborgs
weight: 17
---

`suborgs.yml` se trouve dans le [dépôt d'administration](../../../concepts/org-layering-and-policy/),
à `.github/settings/suborgs.yml`. Il déclare des niveaux de paramètres qui
s'appliquent entre les valeurs par défaut de l'organisation et les fichiers
propres d'un dépôt, aux dépôts que chaque niveau cible.

Les paramètres d'un niveau sont des fichiers de paramètres ordinaires dans
`.github/settings/suborgs/<name>/`, comme
`.github/settings/suborgs/payments/branches.yml`. Les niveaux s'appliquent
dans l'ordre où ils sont déclarés, et le dernier qui règle une ressource
l'emporte.

## Exemple {#example}

```yaml
_version: 1
suborgs:
  - name: payments
    match:
      repos: ["payments-*", "acme/billing"]
  - name: sandbox
    match:
      repos: ["sandbox-**"]
```

## Champs {#fields}

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `suborgs[].name` | chaîne, obligatoire | Le dossier du niveau sous `suborgs/` : un seul segment de chemin, unique |
| `suborgs[].match.repos` | liste de motifs | Noms de dépôt ou `owner/name` |
| `suborgs[].match.teams` | liste de slugs d'équipe | Analysé, mais ne correspond jamais dans cet exécutable |
| `suborgs[].match.custom_properties` | table | Analysé, mais ne correspond jamais dans cet exécutable |

Dans `repos`, `*` correspond à tout caractère sauf `/`, `**` à tout
caractère, `?` à un seul, et la casse est ignorée. Un `match` sans critère
ne correspond à rien, et plusieurs critères doivent tous correspondre. Le
service ne récupère ni les équipes ni les propriétés personnalisées d'un
dépôt : un niveau qui exige l'un ou l'autre ne s'applique donc jamais.

`/api/validate` ne vérifie pas ce fichier : un fichier invalide arrête
chaque réconciliation jusqu'à sa correction, alors fusionnez-le par une
demande de tirage revue.
