---
title: API HTTP
description: "Les points d'accès que sert repositories-settings, comment chacun authentifie un appelant, et les codes d'erreur et langues de chaque réponse /api."
translationKey: reference-api
weight: 3
---

## Points d'accès {#endpoints}

| Chemin                | Authentification                    | Rôle                                          |
| --------------------- | ----------------------------------- | --------------------------------------------- |
| `POST /webhook`       | `X-Hub-Signature-256` (HMAC SHA256) | Réception des événements GitHub : voir [Événements de webhook](../github-app/#webhook-events) |
| `POST /api/reconcile` | Bearer ; une application OIDC exige aussi un événement de confiance et la branche par défaut actuelle | Réconciliation manuelle (`{owner, repo, dry_run, changed_files}`) |
| `POST /api/check`     | Bearer, limité au dépôt sous OIDC   | Simulation sur un commit (`{owner, repo, head_sha, pr_number}`), renvoie une conclusion |
| `POST /api/validate`  | aucune                              | Valide des fichiers YAML (`{files: [{name, content}]}`). `200` si valides, `422` sinon. |
| `GET /healthz`        | aucune                              | Vivacité                                      |
| `GET /readyz`         | aucune                              | Disponibilité (renvoie 503 pendant l'arrêt)   |
| `GET /metrics`        | Bearer `METRICS_AUTH_TOKEN` s'il est défini, aucune sinon | Métriques Prometheus            |

`/webhook` traite les événements que liste [GitHub App](../github-app/#webhook-events).
Un `push` ne réconcilie que lorsque la référence poussée est la branche par
défaut du dépôt lui-même, telle que GitHub l'indique dans la charge utile de
l'événement ; une poussée vers toute autre branche est acquittée et ignorée,
donc un contributeur ne peut pas appliquer des paramètres en poussant une
branche. La configuration d'une branche de travail passe plutôt par la
simulation de la demande de tirage.

`/api/reconcile` charge toujours la branche par défaut ; omettre `dry_run`
demande une vraie application. `/api/check` utilise `head_sha` s'il est
fourni et renvoie `success` sans dérive, `neutral` pour une dérive à
appliquer, ou `failure` pour une erreur de voie ou une violation bloquante
de la politique. Un rapport de réconciliation peut renvoyer HTTP `200` avec
des résultats en échec : inspectez `blocked` et `applied[].success`, pas
seulement le statut HTTP. `/api/validate` vérifie la structure des
fichiers et les champs pris en charge ; il ne résout pas la politique de
l'organisation et n'inspecte pas l'état réel de GitHub.

Chaque fichier que `/api/validate` refuse liste ses problèmes deux fois.
`issues` contient une ligne par problème, telle que le commentaire de la
demande de tirage l'affiche. `problems` contient les mêmes problèmes sous
forme d'objets : `code` nomme la règle enfreinte, comme `required`, `enum` ou
`unique`, et reste stable ; `line` et `path` disent où, comme la ligne `4` et
`teams[0].permission` ; `message` dit quoi faire. Les deux sont écrits dans la
langue que choisit `Accept-Language`, que `Content-Language` nomme.

## Authentification de l'API {#api-authentication}

Les routes `/api` privilégiées acceptent deux identifiants. `/api/validate`
n'est pas authentifié : il analyse le YAML qu'on lui fournit et ne lit rien.

**OIDC (recommandé).** Réglez `OIDC_AUDIENCE` et faites appeler les
workflows avec le jeton d'identité que GitHub leur émet. Les revendications
du jeton nomment le dépôt dans lequel le workflow s'exécute, et le service
n'agira que sur ce dépôt ; une requête pour tout autre renvoie `403`.
`/api/check` et `/api/reconcile` avec `dry_run: true` acceptent les
identités de workflow limitées au dépôt. Une vraie application exige en
plus un événement `push`, `workflow_dispatch` ou `schedule`, un `ref` de
jeton qui nomme la branche par défaut actuelle, et des identifiants
numériques de dépôt et de propriétaire qui correspondent aux métadonnées
récupérées sur GitHub. Les jetons de demande de tirage et de branche de
travail ne peuvent pas appliquer. Un échec de lecture des métadonnées
refuse l'application avec `502`.

La signature du jeton est vérifiée contre le JWKS de l'émetteur, découvert
en HTTPS avec les redirections refusées et le `jwks_uri` épinglé à l'hôte
même de l'émetteur. `RS256` et une expiration sont obligatoires ;
l'audience doit correspondre ; une clé n'est choisie que par `kid`. Le
dépôt est ensuite établi à partir de trois revendications signées
indépendantes (`repository`, `repository_owner` et `sub`), qui doivent
toutes concorder. Les revendications numériques signées `repository_id` et
`repository_owner_id` sont aussi obligatoires ; une vraie application les
compare en plus aux métadonnées actuelles de GitHub.

**Jeton statique.** Réglez `API_TOKEN` et envoyez-le comme Bearer. Il
n'est pas limité à un dépôt : qui le détient peut réconcilier chaque dépôt
où l'App est installée. Ne l'utilisez que là où OIDC n'est pas disponible.

Les deux peuvent être configurés à la fois. Quand OIDC est configuré, un
Bearer qui a la forme d'un JWT est vérifié par le vérificateur OIDC et ne
se rabat jamais sur `API_TOKEN` après un rejet. Les jetons statiques sont
comparés en temps constant.

## Erreurs et langues {#errors-and-languages}

Chaque refus ou échec `/api` répond en JSON avec le même statut qu'avant et
un `code` stable sur lequel brancher :

```json
{"error":"Forbidden","code":"repository_out_of_scope","trace_id":"4f1c9a2b7d3e8f60",
 "help":{"en":"This credential is scoped to `acme/app` and cannot act on another repository. ...",
         "fr":"Cet identifiant est limité à `acme/app` et ne peut pas agir sur un autre dépôt. ..."}}
```

`error` est le texte du statut HTTP ; la raison reste dans le journal du
serveur sous `trace_id`. `help` dit quoi faire, dans les langues que
choisit l'`Accept-Language` de la requête : `fr-CA` donne le français,
`en, fr` donne les deux, et sans en-tête ou avec une langue non prise en
charge on obtient `DEFAULT_LANGUAGE`. Les réponses fixent
`Content-Language` et `Vary: Accept-Language`.

| Code                      | Statut | Signifie |
| ------------------------- | ------ | -------- |
| `body_malformed`          | 400    | Le corps n'est pas un JSON qu'accepte ce point d'accès, ou dépasse 1 Mio |
| `repository_required`     | 400    | `owner` ou `repo` manque |
| `unauthenticated`         | 401    | Aucun identifiant que ce serveur accepte |
| `repository_out_of_scope` | 403    | Le jeton OIDC nomme un autre dépôt ; `help` nomme celui du jeton |
| `apply_event_not_allowed` | 403    | Une application OIDC depuis un événement qui ne peut que simuler |
| `apply_ref_not_allowed`   | 403    | Une application OIDC qui ne vient pas de la branche par défaut actuelle, ou dont les identifiants ne correspondent plus à ceux de GitHub |
| `repository_unverifiable` | 502    | GitHub n'a pas confirmé le dépôt d'une application OIDC |
| `settings_invalid`        | 500    | Les fichiers `.github/settings/` du dépôt ne se chargent pas ; `POST /api/validate` liste chaque problème |
| `internal_error`          | 500    | Tout le reste ; donnez le `trace_id` à l'opérateur |
| `metrics_unauthenticated` | 401    | `GET /metrics` sans le jeton Bearer `METRICS_AUTH_TOKEN` ; la réponse porte aussi `WWW-Authenticate: Bearer realm="metrics"` |
