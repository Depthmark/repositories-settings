---
title: Architecture
description: "Ce qui lance une réconciliation, les phases qu'elle traverse, les invariants qu'elle respecte, et où chaque partie se trouve dans le code."
translationKey: concepts-architecture
weight: 1
---

Une GitHub App qui possède les paramètres de dépôt de façon déclarative.
Vous écrivez des fichiers `.github/settings/*.yml` dans chaque dépôt géré
(ou des valeurs par défaut pour toute l'organisation) ; l'App garde GitHub
synchronisé avec ces fichiers. C'est un portage en Go de
[`repository-settings`](https://github.com/Depthmark/repository-settings)
(TypeScript / Probot) ; [Différences avec le service TypeScript](../../reference/differences-from-typescript/)
liste ce qui a changé.

## Déclencheurs {#triggers}

- **Webhooks** : les événements de poussée et de PR fusionnée lancent une
  réconciliation ; `opened`/`synchronize` sur une PR vers la branche par
  défaut lance une simulation, met à jour un commentaire épinglé de la PR
  avec le diff (ou avec les erreurs de validation quand le YAML ne peut pas
  être analysé), et publie la vérification `repo-settings`. Une PR qui ne
  modifie rien sous `.github/settings/` passe la vérification sans
  simulation. Les
  événements de paramètres envoyés quand quelqu'un modifie un paramètre hors
  de l'App lancent une [vérification de dérive](../drift/).
- **Commandes en commentaire de PR** : mentionnez le bot
  (`@repo-settings recheck`, `@repo-settings apply`) pour rafraîchir le diff
  ou appliquer la configuration sans quitter la PR. Voir
  [Commandes de PR](../../reference/pr-commands/).
- **API HTTP** : `POST /api/reconcile` pour des exécutions ponctuelles ou
  sélectives ; `POST /api/validate` pour vérifier un fichier YAML avant de
  le valider ; `POST /api/check` pour lancer une simulation sur un commit,
  comme la tête d'une demande de tirage.
- **Worker cron** : réconciliation périodique par lots sur de nombreux
  dépôts, avec préchargement GraphQL. Le paquet est implémenté et testé,
  mais `cmd/repo-settings` ne le construit pas : rien ne planifie
  d'exécution par lots aujourd'hui. Branchez-le dans `main.go` quand vous en
  voulez une.

## Pipeline de réconciliation {#reconcile-pipeline}

```
Déclencheur (webhook / API)
        │
        ▼
 Résolution des paramètres     couche org → niveaux de sous-org → couche dépôt
        │
        ▼
 Reconciler.Reconcile          par dépôt, une unité de travail, sous le
        │                       verrou par dépôt
        ▼
 Barrière de politique org     une violation de gravité error refuse l'exécution
        │                       avant toute lecture ou écriture d'état réel
        ▼
 Phase A : dépôt + sujets       s'exécute avant les autres voies
        │
        ▼
 Phase B : 14 voies en parallèle, jointes par un sync.WaitGroup
   teams · rulesets · environments · webhooks · autolinks ·
   actions · security · pages · secrets · variables · deploy_keys ·
   custom_properties · collaborators · branches
        │
        └─ chaque voie : GetLive → Plan → Apply (fan-out borné, n=5)
```

La concurrence est bornée à trois niveaux indépendants, et la limite la plus
interne n'est pas globale : la phase B exécute jusqu'à 14 voies à la fois,
chaque voie de liste nommée envoie au plus 5 mutations en parallèle, et
l'ordonnanceur HTTP partagé plafonne les requêtes en vol à 10.

## Invariants clés {#key-invariants}

- **Isolation des erreurs par voie.** L'échec d'une voie produit un seul
  `applier.Result` synthétique avec `Success: false` ; le reste de la
  réconciliation se termine.
- **Diffs à sens unique.** Les champs présents dans l'état réel de GitHub
  mais absents de la configuration voulue ne sont *pas* écrasés : c'est
  ainsi que les paramètres non gérés restent non gérés.
- **Concurrence bornée par applicateur.** Un diff de 100 éléments n'envoie
  pas 100 requêtes simultanées ; il est plafonné à 5.
- **Limiteur de débit à deux réserves.** Budgets REST et GraphQL séparés,
  file à priorités, attente exponentielle avec 25 % de gigue quand les deux
  réserves sont épuisées.
- **GET conditionnels.** Les points de lecture stables passent par un
  `http.RoundTripper` qui ajoute `If-None-Match` et substitue un corps en
  cache sur `304 Not Modified`. Une écriture réussie invalide chaque lecture
  en cache sur un chemin lié (la cible de l'écriture, tout ce qui se trouve
  sous elle, et la collection à laquelle appartient l'élément écrit) : créer
  un ruleset invalide la liste des rulesets.
- **La politique filtre les applicateurs.** Quand un dépôt d'administration
  d'organisation est configuré, une violation de gravité error arrête la
  réconciliation avant la phase A. Appliquer en partie ce qui se trouvait
  être permis est exactement ce que la politique veut empêcher. Le
  chargement de la configuration et l'autorisation de l'API peuvent lire
  GitHub avant cette barrière.
- **La dérive typée survit à la comparaison.** Le diff élargit les nombres
  (un aller-retour JSON fait de chaque nombre un float64) et ne convertit
  rien d'autre : un `"true"` réel est donc une dérive par rapport à un
  `true` voulu, et non une correspondance.

## Concurrence entre exécutions {#concurrency-between-runs}

Toutes les réconciliations, simulations comprises, sont sérialisées par
dépôt à travers `Reconciler.Reconcile`. Le verrou est partagé par les
appelants qui utilisent le même client GitHub dans un même processus. Il
ne coordonne pas des réplicas distincts et ne déduplique pas les livraisons
de webhook. La réception s'exécute toujours de façon synchrone dans la
requête HTTP. `/readyz` signale que le processus est prêt, pas que l'accès
à GitHub ou la politique sont disponibles.

## Organisation du code {#code-layout}

```
cmd/repo-settings/        point d'entrée (câblage DI, gestion des signaux)
internal/
  config/                 schéma, validation, chargeur, Normalize, résolution
                          org/sous-org, politique d'administration, réconciliation sélective
  oidc/                   vérification OIDC : découverte et cache JWKS,
                          identité de dépôt GitHub Actions
  yamlstrict/             décodage YAML à document unique et champs connus
  diff/                   comparaison profonde + diff de liste nommée /
                          ressource unique + mise en forme markdown
  conc/                   aide au fan-out borné
  ghclient/               chaîne de transport (limite de débit -> GET conditionnel ->
                          auth App -> métriques) avec go-github monté dessus
  ghapi/                  frontière typée : gabarits de route + encodage/décodage
                          par ressource entre notre modèle et le SDK
  applier/                dépôt/sujets plus 14 fabriques de voies de phase B
  reconciler/             orchestrateur par phases
  worker/                 lots cron avec préchargement GraphQL
  server/                 serveur HTTP (webhook, /api/*, /healthz, /readyz,
                          /metrics) + intergiciels
  metrics/                registre Prometheus
  logger/                 construction slog + aides
docs/                     ce site : Hugo, anglais et français
deploy/github-app/        le manifeste d'App à partir duquel on enregistre
```

La [décision d'architecture](https://github.com/Depthmark/repositories-settings/blob/16d76e3/docs/adr/0001-reconciliation-boundaries.md)
consigne les frontières de confiance et la migration depuis le service TypeScript.
