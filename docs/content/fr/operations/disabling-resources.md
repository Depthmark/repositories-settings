---
title: Désactiver des ressources
description: "Réglez DISABLED_RESOURCES pour empêcher un déploiement de lire ou d'écrire certains types de ressources, et voyez ce qu'on dit aux propriétaires de dépôt."
translationKey: operations-disabling-resources
weight: 1
---

Les opérateurs peuvent refuser de gérer certains types de ressources en
réglant `DISABLED_RESOURCES` sur une liste séparée par des virgules. Le
service accepte toujours le YAML ; il ne lit ni n'écrit simplement jamais
ces ressources sur GitHub. C'est utile quand un déploiement ne doit pas
toucher certains paramètres pour des raisons de conformité (par exemple des
secrets stockés ailleurs, ou des pages verrouillées au niveau de
l'organisation).

```env
DISABLED_RESOURCES=pages,secrets,deploy_keys
```

Clés reconnues (snake_case canonique, traits d'union acceptés comme alias) :

```
repository  teams      rulesets   environments  webhooks
autolinks   actions    security   pages         secrets
variables   deploy_keys (or deploy-keys)
custom_properties (or custom-properties)
collaborators  branches
```

Désactiver `repository` couvre à la fois les paramètres du dépôt et les
sujets, puisqu'ils passent par la même voie de phase A.

## Ce que voient les utilisateurs {#what-users-see}

Quand `secrets` est désactivé mais que `secrets.yml` d'un dépôt définit
encore des secrets, l'utilisateur reçoit un retour explicite à trois
endroits, pas un silence :

1. **Commentaire épinglé de PR / `/api/check`** : une section « 1
   section(s) désactivée(s) par la politique de l'opérateur » au-dessus du
   diff, qui liste chaque ressource désactivée mais configurée avec la
   raison `disabled by operator policy`.
2. **`/api/validate`** : des avertissements `disabled: ["secrets"]` par
   fichier, plus un récapitulatif global. La validation **n'échoue pas** (le
   YAML est structurellement correct) ; la section est simplement inerte.
3. **Rapport de réconciliation / Prometheus** : un `Result{action:
   "skipped", success: true, error: "disabled by operator policy"}` par voie
   désactivée ; la métrique `applier_total{action="skipped",status="success"}`
   permet aux tableaux de bord de le représenter.

Le réconciliateur **ne lit jamais l'état réel** des voies désactivées :
aucun appel à l'API GitHub, aucune vérification de permission. Le YAML du
dépôt reste en place : quand l'opérateur réactive la ressource, elle
reprend simplement sans que l'utilisateur ait à refaire sa configuration.

Une clé inconnue dans `DISABLED_RESOURCES` produit un avertissement au
démarrage plutôt qu'une faute de frappe silencieuse sur la barrière :
vérifiez les journaux de démarrage après une modification.
