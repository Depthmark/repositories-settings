---
title: Dérive des paramètres
description: "Un changement d'un paramètre géré fait hors de repo-settings passe en simulation, est journalisé et compté en moins d'une minute, et n'est jamais annulé."
translationKey: concepts-drift
weight: 4
---

Quand quelqu'un d'autre que repo-settings modifie un paramètre qu'il gère,
le service le signale comme une dérive. Il lance une simulation sur la
seule ressource que nomme l'événement, contre les paramètres de la branche
par défaut, 30 secondes après le premier événement : une rafale de
modifications n'est donc vérifiée qu'une fois. Il journalise une ligne
`settings drift` avec le dépôt, l'événement, l'expéditeur et le chemin de
chaque champ modifié, et la compte dans `repo_settings_drift_detected_total`.
Il n'annule jamais rien : corriger une dérive demande une poussée vers la
branche par défaut, comme une fusion, ou un `POST /api/reconcile` d'un
opérateur.

| Événement                | Action(s)                                              | Ressource vérifiée |
| ------------------------ | ------------------------------------------------------ | ------------------ |
| `branch_protection_rule` | (toutes)                                               | branches           |
| `repository_ruleset`     | (toutes)                                               | rulesets           |
| `member`                 | (toutes)                                               | collaborators      |
| `team_add`, `team`       | `team` : `added_to_repository`, `removed_from_repository`, `edited` | teams |
| `deploy_key`             | (toutes)                                               | deploy keys        |
| `custom_property_values` | (toutes)                                               | custom properties  |
| `security_and_analysis`  | (aucune)                                               | security           |
| `repository`             | `edited`, `privatized`, `publicized`                   | repository, topics |

Seuls les changements de repo-settings lui-même, envoyés par
`<APP_SLUG>[bot]`, sont écartés : le bot d'une autre App,
`github-actions[bot]` et les personnes peuvent tous faire dériver un
paramètre. GitHub n'envoie aucun événement pour les permissions Actions,
les webhooks de dépôt, les autoliens, les environnements, les variables ou
Pages, et ne relivre pas de lui-même une livraison échouée : la dérive y
passe donc inaperçue. Une vérification encore en attente à l'arrêt est
abandonnée et journalisée.

[Métriques](../../reference/metrics/) liste les deux séries de dérive, et
[Supervision](../../operations/monitoring/#drift-alerts) donne une alerte pour chacune.
