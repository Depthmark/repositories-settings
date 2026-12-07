---
title: Configuration
description: "Chaque variable d'environnement que lit repositories-settings, celles sans lesquelles il refuse de démarrer, et leurs valeurs par défaut."
translationKey: reference-configuration
weight: 2
---

Des variables d'environnement. Le service **refuse de démarrer** quand une
variable obligatoire manque, plutôt que de se rabattre sur un réglage par
défaut non sécurisé : une entrée non authentifiée et un client GitHub
anonyme échouent tous deux d'une façon qui ressemble à un succès (un dépôt
privé renvoie 404, le chargeur le lit comme « non géré », et chaque
vérification de PR passe avec 0 diff).

## Obligatoires {#required}

| Variable          | Rôle                                                                    |
| ----------------- | ----------------------------------------------------------------------- |
| `APP_ID`          | Identifiant de la GitHub App                                            |
| `PRIVATE_KEY` ou `PRIVATE_KEY_PATH` | Le PEM de l'App, en ligne ou comme chemin de fichier. `PRIVATE_KEY` l'emporte quand les deux sont définies. |
| `WEBHOOK_SECRET`  | Secret HMAC. `/webhook` refuse toute livraison sans `X-Hub-Signature-256` valide (HMAC-SHA256 uniquement), quoi que dise `ALLOW_UNAUTHENTICATED`. |
| `OIDC_AUDIENCE` ou `API_TOKEN` | Au moins un identifiant d'API privilégiée. Voir [Authentification de l'API](../api/#api-authentication). |

`ALLOW_UNAUTHENTICATED=1` tolère les identifiants manquants pour le
développement local. Sans identifiant d'API, les appels d'API privilégiés
sont acceptés ; sans `APP_ID`, le client GitHub fonctionne anonymement. Il
n'ouvre jamais `/webhook` : `WEBHOOK_SECRET` reste obligatoire, puisqu'une
livraison peut déclencher une réconciliation. Un jeton statique fourni est
quand même vérifié, et un identifiant d'App fourni exige quand même une clé
privée valide. Laissez ce commutateur non défini dans les environnements
déployés.

## Facultatives {#optional}

| Variable               | Défaut                   | Rôle                                                       |
| ---------------------- | ------------------------ | ---------------------------------------------------------- |
| `ADDR`                 | `:8080`                  | Adresse d'écoute HTTP                                      |
| `LOG_LEVEL`            | `info`                   | `debug` / `info` / `warn` / `error`                        |
| `GITHUB_API_URL`       | `https://api.github.com` | À remplacer pour GitHub Enterprise Server                  |
| `WEBHOOK_SECRET_NEXT`  | (aucun)                  | Le secret qu'introduit une rotation. `/webhook` accepte une livraison signée par l'un ou l'autre secret, donc le changement côté GitHub et le déploiement n'ont pas à être simultanés ; déplacez-le ensuite dans `WEBHOOK_SECRET` et retirez-le. |
| `APP_SLUG`             | `repo-settings`          | Le nom @ du bot ; sert à reconnaître les commandes en commentaire de PR |
| `ORG_ADMIN_REPO`       | (aucun)                  | Dépôt d'administration de l'organisation. `owner/name` en fixe un ; un `name` seul se résout dans le propriétaire de chaque cible. Non défini : ni valeurs par défaut d'organisation ni application de politique. Voir [Couches et politique de l'organisation](../../concepts/org-layering-and-policy/). |
| `DISABLED_RESOURCES`   | (aucun)                  | Liste CSV des clés de ressource que le déploiement refuse de gérer (voir [Désactiver des ressources](../../operations/disabling-resources/)) |
| `METRICS_AUTH_TOKEN`   | (aucun)                  | Jeton Bearer qu'exige `GET /metrics`. Non défini, `/metrics` reste ouvert et un avertissement est journalisé au démarrage. Donnez le même jeton à Prometheus : voir [Supervision](../../operations/monitoring/). |
| `DEFAULT_LANGUAGE`     | `en`                     | `en` ou `fr` : la langue de chaque commentaire de PR et résumé `/api/check`, et de l'aide des erreurs `/api` quand l'`Accept-Language` de la requête ne choisit aucune langue prise en charge. Toute autre valeur arrête le service au démarrage. Voir [Erreurs et langues](../api/#errors-and-languages). |
| `OIDC_ISSUERS`         | `https://token.actions.githubusercontent.com` | Liste CSV des émetteurs OIDC de confiance. Doivent être en `https`. |
| `OIDC_TRUSTED_JWKS_HOSTS` | (aucun)               | Exceptions `issuer=host[,host]` séparées par des espaces ; les virgules séparent les hôtes d'une même entrée. Par défaut, JWKS est épinglé à l'hôte de l'émetteur. |
| `OIDC_REQUIRE_IMMUTABLE_SUBJECT` | `0`            | `1` rejette un jeton Actions dont le sujet omet les identifiants numériques du propriétaire et du dépôt. |
