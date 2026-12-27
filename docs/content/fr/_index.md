---
title: repositories-settings
description: "Les paramètres de dépôt GitHub sous forme de code. Chaque changement est revu dans une demande de tirage et appliqué à la fusion."
translationKey: home
---

# Les paramètres de dépôt GitHub, revus comme du code

Décrivez un dépôt dans `.github/settings/*.yml`. L'App publie les changements prévus sur la demande de tirage et les applique à la fusion.

[Démarrer](get-started/) [Voir sur GitHub](https://github.com/Depthmark/repositories-settings)

- **[Revu dans une demande de tirage.](get-started/manage-a-repository/)** Une simulation commente les changements exacts sur la demande de tirage. Rien n'atteint GitHub avant la fusion.
- **[Seulement ce que vous déclarez.](concepts/what-is-managed/)** Un paramètre que vous ne mentionnez jamais reste tel quel. Une liste que vous déclarez fait autorité.
- **[Valeurs par défaut et politique de l'organisation.](concepts/org-layering-and-policy/)** Un dépôt d'administration superpose des valeurs par défaut sous chaque dépôt et refuse ce que sa politique interdit.
- **[Dérive signalée, jamais annulée.](concepts/drift/)** Un changement fait hors de l'App est journalisé et compté en moins d'une minute. Le corriger reste une fusion.
- **[YAML strict.](reference/settings/)** Une clé mal orthographiée ou un booléen écrit yes est une erreur qui nomme le champ et sa ligne.
- **[Anglais et français.](reference/api/#errors-and-languages)** Le commentaire de demande de tirage et chaque erreur d'API parlent la langue que choisit le déploiement ou l'appelant.
