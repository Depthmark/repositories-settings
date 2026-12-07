---
title: Migrer un déploiement existant
description: "Les cinq étapes qui font passer un déploiement du service TypeScript, ou une version antérieure de ce service, au contrat actuel."
translationKey: operations-migrating
weight: 3
---

1. Construisez avec Go 1.26.7 ou plus récent et les images épinglées par
   empreinte dans `Dockerfile`. Réglez `APP_ID`, une clé privée d'App
   valide et `WEBHOOK_SECRET` ; laissez `ALLOW_UNAUTHENTICATED` non défini.
2. Choisissez l'identifiant d'API des scripts d'opérateur. Pour OIDC,
   réglez `OIDC_AUDIENCE` et faites demander aux appelants leur jeton pour
   cette audience avec `id-token: write`. Ne gardez `API_TOKEN` que pour
   les clients qui exigent encore un identifiant d'opérateur statique.
3. Retirez tout workflow repo-settings des dépôts gérés : l'App lance une
   simulation sur les demandes de tirage et applique les fusions. Adaptez
   les scripts d'API pour traiter le HTTP `422` de validation, les HTTP
   `401`/`403` d'autorisation, et les champs d'échec dans les rapports de
   réconciliation en HTTP `200`.
4. Si une politique d'organisation est requise, réglez un `ORG_ADMIN_REPO`
   valide, installez-y l'App, et vérifiez qu'il contient le `policy.yml` et
   les valeurs par défaut voulus. Comptez cinq minutes pour l'expiration du
   cache d'administration ; laisser la variable non définie désactive
   volontairement l'application de la politique.
5. Exécutez les [cas de vérification de préproduction](https://github.com/Depthmark/repositories-settings/blob/16d76e3/docs/adr/0001-reconciliation-boundaries.md#staging-verification)
   dans un dépôt jetable avant d'activer les mutations en production.
   Gardez un seul processus actif pour des dépôts gérés en commun, tant
   qu'aucune coordination au niveau du déploiement n'est fournie.

[Configuration](../../reference/configuration/) liste chaque variable que
nomment ces étapes.
