---
title: Ce qu'il gère
description: "Un paramètre jamais mentionné est laissé tranquille, une liste déclarée fait autorité, et certains paramètres restent dans l'interface de GitHub."
translationKey: concepts-what-is-managed
weight: 2
---

Un dépôt a bien plus de configuration que ce que ce service réconcilie.
[`docs/ui-only-settings.md`](https://github.com/Depthmark/repositories-settings/blob/16d76e3/docs/ui-only-settings.md)
est l'inventaire complet de ce qui reste dans l'interface de GitHub, avec la
raison de chaque cas : il n'a pas d'API, il est volontairement hors du
périmètre, il appartient à l'organisation plutôt qu'au dépôt, ou il n'est
tout simplement pas encore branché.

Deux choses à savoir avant de lire quoi que ce soit d'autre :

- Un paramètre scalaire que vous ne mentionnez jamais dans le YAML est
  laissé exactement tel quel.
- Une **collection** déclarée fait autorité : un webhook, un autolien, une
  clé de déploiement, une variable, un rattachement d'équipe, un
  collaborateur, un environnement ou un ruleset qui existe sur GitHub mais
  manque dans votre YAML est supprimé. Il en va de même pour tout
  sous-paramètre de protection de branche que vous omettez pour une branche
  que vous listez, y compris `lock_branch`, `block_creations` et
  `allow_fork_syncing` : une branche verrouillée dans l'interface de GitHub
  est déverrouillée à l'application suivante, sauf si `branches.yml` règle
  `lock_branch: true`, et la simulation le montre. Une collection non
  déclarée reste non gérée.

[Fichiers de paramètres](../../reference/settings/) indique, pour chaque
fichier, laquelle des deux règles s'applique et comment les éléments d'une
liste sont associés.
