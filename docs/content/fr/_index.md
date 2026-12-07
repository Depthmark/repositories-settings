---
title: repositories-settings
layout: hextra-home
description: "Les paramètres de dépôt GitHub sous forme de code. Chaque changement est revu dans une demande de tirage et appliqué à la fusion."
translationKey: home
---

{{< hextra/hero-headline >}}
  Les paramètres de dépôt GitHub,&nbsp;<br class="hx:sm:block hx:hidden" />revus comme du code
{{< /hextra/hero-headline >}}

<div class="hx:mt-6 hx:mb-6">
{{< hextra/hero-subtitle >}}
  Décrivez un dépôt dans `.github/settings/*.yml`. L'App publie les changements prévus sur la demande de tirage et les applique à la fusion.
{{< /hextra/hero-subtitle >}}
</div>

<div class="hx:mb-12">
{{< hextra/hero-button text="Démarrer" link="get-started/" >}}
{{< hextra/hero-button text="Voir sur GitHub" link="https://github.com/Depthmark/repositories-settings" style="background: transparent; color: inherit; border: 1px solid currentColor;" >}}
</div>

{{< hextra/feature-grid >}}
  {{< hextra/feature-card title="Revu dans une demande de tirage" subtitle="Une simulation commente les changements exacts sur la demande de tirage. Rien n'atteint GitHub avant la fusion." link="get-started/manage-a-repository/" >}}
  {{< hextra/feature-card title="Seulement ce que vous déclarez" subtitle="Un paramètre que vous ne mentionnez jamais reste tel quel. Une liste que vous déclarez fait autorité." link="concepts/what-is-managed/" >}}
  {{< hextra/feature-card title="Valeurs par défaut et politique de l'organisation" subtitle="Un dépôt d'administration superpose des valeurs par défaut sous chaque dépôt et refuse ce que sa politique interdit." link="concepts/org-layering-and-policy/" >}}
  {{< hextra/feature-card title="Dérive signalée, jamais annulée" subtitle="Un changement fait hors de l'App est journalisé et compté en moins d'une minute. Le corriger reste une fusion." link="concepts/drift/" >}}
  {{< hextra/feature-card title="YAML strict" subtitle="Une clé mal orthographiée ou un booléen écrit yes est une erreur qui nomme le champ et sa ligne." link="reference/settings/" >}}
  {{< hextra/feature-card title="Anglais et français" subtitle="Le commentaire de demande de tirage et chaque erreur d'API parlent la langue que choisit le déploiement ou l'appelant." link="reference/api/#errors-and-languages" >}}
{{< /hextra/feature-grid >}}
