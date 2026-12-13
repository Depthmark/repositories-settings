---
title: Valider dans votre éditeur
description: "Reliez un fichier de paramètres à son schéma JSON pour obtenir la complétion et le verdict de la demande de tirage sur chaque règle qui ne dépend que du fichier, avant de pousser."
translationKey: get-started-validate-in-your-editor
weight: 5
---

Chaque fichier de paramètres a un schéma JSON, généré à partir des règles
que le service applique à une demande de tirage. Un éditeur qui le lit
complète les clés et les valeurs, et signale ce que la demande de tirage
refuserait, avant que vous ne poussiez.

1. Installez une extension YAML qui lit les schémas JSON, comme
   l'extension YAML de Red Hat pour VS Code. Les autres éditeurs utilisent
   le même `yaml-language-server`.
2. Commencez le fichier par un commentaire qui nomme son schéma :

   ```yaml
   # yaml-language-server: $schema=https://depthmark.github.io/repositories-settings/schemas/v1/teams.json
   _version: 1
   teams:
     - slug: payments
       permission: push
   ```

3. Nommez le schéma d'après le fichier : `repo.json` pour `repo.yml`,
   `deploy-keys.json` pour `deploy-keys.yml`, et ainsi de suite pour chaque
   fichier des [fichiers de paramètres](../../reference/settings/#files),
   `policy.yml` et `suborgs.yml` compris.

## Relier tous les fichiers d'un coup {#map-every-file}

Sans commentaire dans chaque fichier, VS Code relie les schémas depuis
`.vscode/settings.json` :

```json
{
  "yaml.schemas": {
    "https://depthmark.github.io/repositories-settings/schemas/v1/repo.json": ".github/settings/repo.yml",
    "https://depthmark.github.io/repositories-settings/schemas/v1/teams.json": ".github/settings/teams.yml",
    "https://depthmark.github.io/repositories-settings/schemas/v1/branches.json": ".github/settings/branches.yml"
  }
}
```

Ajoutez une ligne pour chaque fichier que contient le dépôt.

## Ce que l'éditeur vérifie {#what-the-editor-checks}

Chaque règle qui ne dépend que du fichier : les clés inconnues, le type de
chaque valeur, les booléens écrits `true` ou `false`, les champs requis, les
valeurs permises, les plages, les longueurs, les motifs, la taille des
listes, les URL, et les champs
[pas encore pris en charge](../../reference/settings/webhooks/#not-supported-yet).
Un fichier vide passe, puisqu'il ne gère rien.

## Ce que seule la demande de tirage vérifie {#what-only-the-pull-request-checks}

La demande de tirage reste l'autorité. Elle refuse aussi ce qu'un schéma ne
peut pas exprimer :

- Deux entrées d'une liste qui partagent leur clé, comme deux `teams` avec
  le même `slug` : JSON Schema n'a aucune règle pour cela.
- Une date sans guillemets dans `custom-properties.yml`, comme
  `launched: 2024-01-01` : le service lit une date, un éditeur YAML 1.2 lit
  du texte. Mettez-la entre guillemets.
- Un fichier que le service ne lit pas, comme `team.yml`.
- La [politique de l'organisation](../../concepts/org-layering-and-policy/)
  et les ressources qu'un opérateur a désactivées, qui demandent toutes deux
  le service en marche.

## Là où l'éditeur est plus strict {#where-the-editor-is-stricter}

L'éditeur n'accepte jamais un fichier que la demande de tirage refuse, et en
refuse quelques-uns qu'elle accepte :

- Un nombre ou un booléen dans un champ qui a un motif, une liste de valeurs
  ou une longueur, comme `topics: [2024]`. Le service garde le texte `2024` ;
  le schéma demande `"2024"`.
- Une URL qui contient un caractère que la RFC 3986 n'autorise pas, comme
  une espace dans un chemin.

Mettez la valeur entre guillemets, ou encodez l'URL, et les deux
l'acceptent.

## Versions {#versions}

Les schémas sous `/schemas/v1/` décrivent `_version: 1`. Une règle qui
refuserait un fichier que `_version: 1` accepte paraît sous `/schemas/v2/`,
avec `_version: 2`.
