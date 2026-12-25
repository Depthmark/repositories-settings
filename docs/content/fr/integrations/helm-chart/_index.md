---
title: Chart Helm
description: Déployez repositories-settings sur Kubernetes avec le chart Helm repo-settings, publié comme un paquet OCI signé.
weight: 1
translationKey: helm-chart
---

Le chart `repo-settings` empaquette repositories-settings pour Kubernetes. Il produit un Deployment, un Service, un ConfigMap qui porte les paramètres du service et, sauf si vous fournissez le vôtre, un Secret qui porte les identifiants de l'App.

Le chart refuse de produire une configuration que le service refuserait au démarrage. Un secret de webhook manquant, des routes `/api` sans identifiant ou une langue inconnue font échouer `helm install` avec un message qui nomme la valeur, au lieu de laisser un pod redémarrer en boucle.

Chaque version du service publie le chart à la même version, à `oci://ghcr.io/depthmark/charts/repo-settings`, signé avec cosign.

{{< cards >}}
{{< card link="quickstart" title="Démarrage rapide" icon="play" subtitle="Une version en marche à partir d'un espace de noms vide" >}}
{{< card link="installation" title="Installation" icon="download" subtitle="OCI ou source, un Secret existant, la clé privée en fichier, l'empreinte de l'image" >}}
{{< card link="configuration" title="Configuration" icon="cog" subtitle="Identifiants de l'API, langue du bot, valeurs par défaut de l'organisation et ressources désactivées" >}}
{{< card link="values" title="Référence des valeurs" icon="adjustments" subtitle="Chaque valeur du chart, avec sa valeur par défaut et son effet" >}}
{{< card link="resources" title="Ressources produites" icon="cube" subtitle="Ce que produit chaque gabarit et la valeur qui l'active" >}}
{{< card link="networking" title="Réseau" icon="globe-alt" subtitle="Publier le webhook avec un Ingress ou une HTTPRoute, et restreindre le trafic" >}}
{{< card link="monitoring" title="Supervision" icon="chart-bar" subtitle="Sondes, jeton des métriques, ServiceMonitor et PodMonitor, helm test" >}}
{{< card link="upgrade" title="Mise à niveau" icon="arrow-circle-up" subtitle="Déployer une nouvelle version, changer le secret du webhook, revenir en arrière" >}}
{{< card link="versioning" title="Versions" icon="tag" subtitle="Version du chart et version de l'application, et la production d'une version" >}}
{{< /cards >}}

## Où s'arrête cette documentation {#where-this-documentation-ends}

Cette section documente le chart : ses valeurs, les objets Kubernetes qu'il produit, sa mise à niveau et la façon de fixer sa version.

Ce que le service fait des paramètres qu'écrit le chart est décrit dans le reste de ce site. Chaque variable d'environnement est décrite dans [Configuration]({{< relref "/reference/configuration" >}}), les permissions et les événements de l'App dans [GitHub App]({{< relref "/reference/github-app" >}}), et les routes `/api` dans [API HTTP]({{< relref "/reference/api" >}}).
