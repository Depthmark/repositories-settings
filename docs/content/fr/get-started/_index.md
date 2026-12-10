---
title: Démarrage
description: "Trois étapes pour passer de rien à un dépôt dont les paramètres sont appliqués depuis une demande de tirage."
translationKey: get-started
weight: 1
---

Trois étapes pour passer de rien à un dépôt dont les paramètres sont appliqués depuis une demande de tirage.

1. [Enregistrer l'App](register-the-app/) : créez la GitHub App à partir du manifeste, et conservez son identifiant, sa clé privée et son secret de webhook.
2. [Lancer le service](run-the-service/) : construisez l'image, démarrez-la avec quatre variables, et laissez GitHub joindre `/webhook`.
3. [Gérer un dépôt](manage-a-repository/) : installez l'App, ouvrez une demande de tirage qui ajoute `.github/settings/*.yml`, et fusionnez-la.

Ensuite, verrouillez-le : [Profils renforcés](hardened-profiles/) donne des paramètres prêts à copier pour un dépôt en trunk-based ou en git flow, avec la raison de chacun.

Vous migrez plutôt un déploiement existant ? Voir [Migrer un déploiement existant](../operations/migrating/).
