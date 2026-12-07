---
title: pages.yml
description: "Type de construction de GitHub Pages, branche et dossier source, domaine personnalisé et HTTPS."
translationKey: reference-settings-pages
weight: 11
---

`pages.yml` configure GitHub Pages pour le dépôt. Un champ que vous omettez
n'est pas géré.

## Exemple {#example}

```yaml
_version: 1
pages:
  build_type: legacy
  source:
    branch: gh-pages
    path: /
  cname: docs.example.com
  https_enforced: true
```

## Champs {#fields}

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `build_type` | chaîne | `legacy` (construire depuis une branche), `workflow` (construire avec GitHub Actions) |
| `source.branch` | chaîne, obligatoire avec `source` | La branche depuis laquelle Pages construit |
| `source.path` | chaîne, obligatoire avec `source` | `/` ou `/docs` |
| `cname` | chaîne | Un domaine personnalisé |
| `https_enforced` | booléen | |

GitHub n'envoie aucun événement quand les paramètres de Pages changent : un
changement fait hors de l'App n'est donc pas signalé comme une
[dérive](../../../concepts/drift/).
