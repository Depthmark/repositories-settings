---
title: Fichiers de paramètres
description: "Les fichiers de .github/settings/, les règles que chacun suit, et comment en vérifier un avant de le valider."
translationKey: reference-settings
weight: 1
---

Un dépôt géré décrit ses paramètres dans `.github/settings/`, un fichier
par partie du dépôt. Chaque fichier est facultatif : un fichier que vous
omettez laisse cette partie du dépôt telle quelle.

```
.github/settings/
  repo.yml               paramètres du dépôt et sujets
  branches.yml           protection de branche
  rulesets.yml           rulesets
  teams.yml              accès des équipes
  collaborators.yml      collaborateurs directs
  environments.yml       environnements de déploiement
  webhooks.yml           webhooks du dépôt
  autolinks.yml          autoliens
  actions.yml            permissions GitHub Actions
  security.yml           fonctions de sécurité et d'analyse
  pages.yml              GitHub Pages
  secrets.yml            noms des secrets Actions
  variables.yml          variables Actions
  deploy-keys.yml        clés de déploiement
  custom-properties.yml  valeurs des propriétés personnalisées
```

Le [dépôt d'administration](../../concepts/org-layering-and-policy/) lit
les mêmes fichiers comme valeurs par défaut de l'organisation, plus
`policy.yml` et `suborgs.yml`.

## Règles que suit chaque fichier {#rules}

1. **`_version: 1` vient en premier.** Chaque fichier de dépôt commence
   par cette ligne, et toute autre valeur est une erreur.
2. **Seulement des clés connues.** Une clé mal orthographiée est une erreur
   qui nomme le champ et sa ligne, pas un paramètre qui ne fait rien sans
   bruit.
3. **Les booléens sont `true` ou `false`.** `yes`, `on`, `"true"` et `1`
   sont des erreurs. Un null laisse le paramètre non défini.
4. **Ce que vous omettez reste tel quel, ce que vous listez est complet.**
   Un scalaire que vous n'écrivez jamais n'est pas géré. Une liste que vous
   écrivez fait autorité : les éléments GitHub qui en manquent sont
   supprimés, sauf si la page du fichier dit autre chose.
   [Ce qu'il gère](../../concepts/what-is-managed/) explique les deux règles.
5. **Un fichier vide équivaut à aucun fichier.** Un fichier qui ne contient
   que `~`, `null` ou `---` aussi. Il ne gère rien ; il ne supprime pas tout.

## Vérifier un fichier {#check-a-file}

`POST /api/validate` applique ces règles et celles propres à chaque
fichier, sans lire GitHub et sans identifiant :

```bash
jq -n --rawfile repo .github/settings/repo.yml \
      --rawfile branches .github/settings/branches.yml \
  '{files: [{name: "repo.yml", content: $repo},
            {name: "branches.yml", content: $branches}]}' |
  curl -s -X POST https://repo-settings.example.com/api/validate \
    -H 'Content-Type: application/json' -d @-
```

`name` est le seul nom du fichier, comme `repo.yml`. La réponse est `200`
quand chaque fichier est valide, `422` avec chaque problème sinon. Il ne
vérifie ni `policy.yml` ni `suborgs.yml`, ne résout pas la politique de
l'organisation et ne lit pas l'état réel.

Pour voir les mêmes problèmes pendant la saisie, reliez le fichier à son
schéma JSON : [Valider dans votre éditeur](../../get-started/validate-in-your-editor/).

## Fichiers {#files}

| Fichier | Gère | Les éléments de liste sont associés par |
| ------- | ---- | --------------------------------------- |
| [`repo.yml`](repo/) | Paramètres du dépôt et sujets | (les sujets remplacent la liste) |
| [`branches.yml`](branches/) | Protection de chaque branche listée | `pattern` |
| [`rulesets.yml`](rulesets/) | Rulesets | `name` |
| [`teams.yml`](teams/) | Accès des équipes | `slug` |
| [`collaborators.yml`](collaborators/) | Collaborateurs directs | `username` |
| [`environments.yml`](environments/) | Environnements de déploiement | `name` |
| [`webhooks.yml`](webhooks/) | Webhooks du dépôt | `url` |
| [`autolinks.yml`](autolinks/) | Autoliens | `key_prefix` |
| [`actions.yml`](actions/) | Permissions GitHub Actions | |
| [`security.yml`](security/) | Fonctions de sécurité et d'analyse | |
| [`pages.yml`](pages/) | GitHub Pages | |
| [`secrets.yml`](secrets/) | Noms des secrets Actions | `name` |
| [`variables.yml`](variables/) | Variables Actions | `name` |
| [`deploy-keys.yml`](deploy-keys/) | Clés de déploiement | `title` |
| [`custom-properties.yml`](custom-properties/) | Valeurs des propriétés personnalisées | |
| [`policy.yml`](policy/) | Politique d'administration, dépôt d'administration seulement | |
| [`suborgs.yml`](suborgs/) | Niveaux de sous-organisation, dépôt d'administration seulement | `name` |
