---
title: Différences avec le service TypeScript
description: "Ce que le portage en Go a changé par rapport à repository-settings, le service TypeScript et Probot, et pourquoi."
translationKey: reference-differences-from-typescript
weight: 7
---

repositories-settings est un portage en Go de
[`repository-settings`](https://github.com/Depthmark/repository-settings).
Il en diffère sur ces points :

- **Pas de Probot.** Un simple `net/http.ServeMux`. La vérification des
  webhooks ainsi que le JWT et les jetons d'installation de l'App viennent
  de [`go-ghkit`](https://github.com/depthmark/go-ghkit) : HMAC-SHA256
  uniquement, un secret courant et un secret suivant, et chaque jeton
  demande les permissions que détient l'installation.
- **Les appels à GitHub passent par [`google/go-github`](https://github.com/google/go-github).**
  Le SDK est monté sur notre propre `http.Client` : il hérite ainsi du
  limiteur de débit à deux réserves, du cache de GET conditionnels, de
  l'authentification par jeton d'installation et des métriques sans savoir
  qu'ils existent. La priorité, le propriétaire et le gabarit de route de
  chaque appel voyagent dans le contexte de la requête (`ghclient.WithCall`),
  le seul canal que le SDK transmet intact.

  Deux ressources restent volontairement sur le chemin REST brut. Les
  **rulesets**, parce que le SDK modélise les règles comme une union typée
  (un champ par type de règle qu'il connaît) alors que GitHub les documente
  comme un `type` plus une table `parameters` libre. Passer par l'union
  ferait disparaître sans bruit toute règle que la version installée du SDK
  ne connaît pas encore, ce qui est le pire cas pour un outil de
  politique : la simulation signale la règle comme absente et
  l'application la supprime. Et le **signalement privé de vulnérabilités**,
  que le SDK sait activer et désactiver mais pas lire.
- **Pas de cache ETag séparé.** Les requêtes conditionnelles vivent dans un
  intergiciel `http.RoundTripper`, si bien que chaque GET pouvant être mis
  en cache en profite sans code répété à chaque appel.
- **Analyse stricte de la configuration.** `.github/settings/*.yml` est
  décodé avec `KnownFields(true)` : une clé mal orthographiée est une
  erreur qui nomme le champ et sa ligne, plutôt qu'un paramètre qui ne fait
  rien sans bruit. Un paramètre booléen n'accepte que `true` ou `false`
  (ainsi que `True` et `TRUE`) : `lock_branch: yes`, `on`, `"true"` ou `1`
  est une erreur qui nomme le champ et sa ligne, comme `branches.yml: line 4:
  branches[0].lock_branch: must be true or false`, plutôt qu'une valeur que
  vous n'avez pas écrite. Un null laisse le paramètre non défini, comme pour
  toute clé. Les valeurs libres, les `parameters` de ruleset et
  `custom_properties`, gardent ce que vous avez écrit : `yes` y reste la
  chaîne `"yes"`.
- **Les couches org/sous-org et la politique d'administration sont
  appliquées**, pas seulement présentes. Réglez `ORG_ADMIN_REPO` pour les
  activer ; voir [Couches et politique de l'organisation](../../concepts/org-layering-and-policy/).
  Sans cette variable, la configuration propre d'un dépôt se suffit à
  elle-même et aucune politique ne s'applique.
- **Les appelants d'API dans Actions s'authentifient avec leur propre
  identité GitHub.** Un job envoie le jeton OIDC de courte durée que GitHub
  émet pour l'exécution, qui nomme le dépôt où il s'exécute : le service
  refuse donc une requête pour tout autre. Voir
  [Authentification de l'API](../api/#api-authentication).
- **Le worker cron n'est pas planifié.** `internal/worker` est implémenté et
  testé, mais `cmd/repo-settings/main.go` ne le construit jamais.
- **L'outillage de test de charge** est hors du périmètre de ce portage.

Voir la [décision d'architecture](https://github.com/Depthmark/repositories-settings/blob/16d76e3/docs/adr/0001-reconciliation-boundaries.md)
pour les frontières actuelles.
