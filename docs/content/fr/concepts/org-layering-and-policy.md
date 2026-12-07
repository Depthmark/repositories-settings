---
title: Couches et politique de l'organisation
description: "Un dépôt d'administration superpose des valeurs par défaut d'organisation et des niveaux de sous-organisation sous chaque dépôt, et sa politique refuse une configuration qui l'enfreint."
translationKey: concepts-org-layering-and-policy
weight: 3
---

Réglez [`ORG_ADMIN_REPO`](../../reference/configuration/#optional) pour
superposer des valeurs par défaut de toute l'organisation sous la
configuration propre de chaque dépôt, et pour imposer une politique
d'administration au résultat. Le dépôt d'administration utilise les mêmes
noms de fichiers et les mêmes enveloppes qu'un dépôt géré :

```
.github/settings/*.yml               valeurs par défaut de l'organisation
.github/settings/policy.yml          politique d'administration (champs verrouillés, plafonds)
.github/settings/suborgs.yml         niveaux de sous-organisation et ce que chacun cible
.github/settings/suborgs/<name>/*.yml   surcharges d'un niveau
```

Les couches se résolvent organisation → sous-organisations correspondantes
→ dépôt, la dernière écriture l'emportant pour chaque ressource. Le
résultat fusionné est ensuite validé contre la politique. Une violation de
gravité error refuse la réconciliation avant la phase A et est signalée
dans le commentaire de PR ; un avertissement est signalé et ne bloque pas.
La couche propre du dépôt reste séparée de la fusion, pour que la
politique puisse distinguer une surcharge d'une valeur héritée.

Chaque fichier est facultatif. Un dépôt d'administration sans `policy.yml`
est une simple couche de valeurs par défaut ; un dépôt avec seulement
`policy.yml` contraint les dépôts sans apporter de paramètres. Un dépôt
d'administration configuré doit exister et être lisible par l'App. Un accès
manquant, une configuration invalide ou une lecture échouée arrête la
réconciliation ; cela ne désactive pas la politique. Une valeur
`ORG_ADMIN_REPO` mal formée fait échouer le démarrage. Le dépôt
d'administration ne se gouverne jamais lui-même.

L'exécutable fournit l'identité du dépôt pour l'association aux
sous-organisations : utilisez donc `match.repos` avec des motifs de nom de
dépôt ou de `owner/name`. Le schéma accepte aussi `teams` et
`custom_properties`, mais `main` ne récupère pas ces attributs : un niveau
qui exige l'un ou l'autre ne peut pas correspondre dans cet exécutable.

La couche d'administration est mise en cache cinq minutes. Une mise à jour
de la politique ou des valeurs par défaut peut donc prendre jusqu'à cinq
minutes pour toucher les exécutions suivantes ; un chargement échoué est
retenté par l'appelant suivant. Il n'y a pas de point d'accès
`/api/invalidate-cache`.

[`policy.yml`](../../reference/settings/policy/) et
[`suborgs.yml`](../../reference/settings/suborgs/) documentent chaque champ
des deux fichiers d'administration.
