---
title: Référence des valeurs
description: Chaque valeur qu'accepte le chart repo-settings, avec sa valeur par défaut et ce qu'elle change.
weight: 4
translationKey: helm-chart-values
---

Cette page liste chaque valeur du chart. Elle est vérifiée par rapport aux valeurs du chart à chaque demande de tirage : une valeur listée ici existe dans le chart, et une valeur qu'accepte le chart est listée ici.

Lisez les valeurs par défaut d'une version publiée avec `helm show values oci://ghcr.io/depthmark/charts/repo-settings --version "$CHART_VERSION"`.

<!-- values:begin -->

## Identifiants de l'App {#app}

Écrits dans le Secret de la version, ou lus dans `app.existingSecret`. Voir [Installation]({{< relref "installation#use-an-existing-secret" >}}).

| Valeur | Par défaut | Description |
| --- | --- | --- |
| `app.apiToken` | `""` | Jeton Bearer statique des routes `/api` (`API_TOKEN`). Il n'est pas limité à un dépôt : préférez `oidc.audience`. |
| `app.appId` | `""` | ID de la GitHub App (`APP_ID`). Obligatoire sauf avec `config.allowUnauthenticated`. |
| `app.disabledResources` | `[]` | Types de paramètres que le service refuse quoi que demande un dépôt (`DISABLED_RESOURCES`). Voir [Configuration]({{< relref "configuration#disabled-resources" >}}). |
| `app.existingSecret` | `""` | Nom d'un Secret existant d'où lire les identifiants, au lieu d'en produire un à partir de `appId`, `webhookSecret` et `privateKey`. |
| `app.existingSecretKeys` | voir les lignes suivantes | Noms des clés que le Deployment lit dans `existingSecret`. |
| `app.existingSecretKeys.apiToken` | `"API_TOKEN"` | Clé qui contient le jeton statique de `/api`. |
| `app.existingSecretKeys.appId` | `"APP_ID"` | Clé qui contient l'ID de l'App. |
| `app.existingSecretKeys.metricsToken` | `""` | Clé qui contient le jeton de `/metrics`. Vide, rien n'est relié : un Secret créé avant ce jeton continue de fonctionner. |
| `app.existingSecretKeys.privateKey` | `"PRIVATE_KEY"` | Clé qui contient la clé privée PEM. |
| `app.existingSecretKeys.webhookSecret` | `"WEBHOOK_SECRET"` | Clé qui contient le secret du webhook. |
| `app.existingSecretKeys.webhookSecretNext` | `""` | Clé qui contient le second secret de webhook pendant une rotation. Vide, rien n'est relié. |
| `app.existingSecretOptionalKeys` | `["apiToken"]` | Clés absentes de `existingSecret`, que le chart ne doit pas relier. Une référence à une clé absente bloque le pod avec `CreateContainerConfigError`. |
| `app.metricsToken` | `""` | Jeton Bearer exigé par `GET /metrics` (`METRICS_AUTH_TOKEN`). Vide, `/metrics` reste ouvert. Les moniteurs et le test des métriques l'envoient. |
| `app.privateKey` | `""` | Clé privée PEM de l'App (`PRIVATE_KEY`). Obligatoire sauf avec `config.allowUnauthenticated`. Préférez `existingSecret` en production. |
| `app.privateKeyFile` | voir les lignes suivantes | Monte la clé privée comme un fichier et passe `PRIVATE_KEY_PATH` au lieu de `PRIVATE_KEY`. |
| `app.privateKeyFile.enabled` | `false` | Projette le PEM dans le conteneur comme un fichier en lecture seule. |
| `app.privateKeyFile.mountPath` | `"/etc/repo-settings/secrets"` | Répertoire où le Secret est monté. Le fichier porte le nom de la clé du Secret qui contient le PEM. |
| `app.slug` | `"repo-settings"` | Le slug de l'App (`APP_SLUG`), que les commandes de demande de tirage comme `@repo-settings apply` doivent mentionner. |
| `app.webhookSecret` | `""` | Secret du webhook (`WEBHOOK_SECRET`). `/webhook` refuse toute livraison sans signature valide. Obligatoire dans toutes les configurations. |
| `app.webhookSecretNext` | `""` | Un second secret de webhook (`WEBHOOK_SECRET_NEXT`), accepté à côté de `webhookSecret` pendant la rotation. Voir [Mise à niveau]({{< relref "upgrade#rotate-the-webhook-secret" >}}). |

## Paramètres du service {#service-settings}

Écrits dans le ConfigMap. En changer un redéploie les pods. Voir [Configuration]({{< relref "configuration" >}}).

| Valeur | Par défaut | Description |
| --- | --- | --- |
| `config.allowUnauthenticated` | `false` | Accepte des identifiants manquants (`ALLOW_UNAUTHENTICATED=1`), pour le développement local seulement. `app.webhookSecret` reste obligatoire. |
| `config.defaultLanguage` | `""` | Langue du bot (`DEFAULT_LANGUAGE`) : `en` ou `fr`, en minuscules. Vide, le service garde sa valeur par défaut, `en`. |
| `config.extra` | `{}` | Entrées supplémentaires du ConfigMap, passées au pod comme variables d'environnement. Les valeurs sont converties en chaînes. |
| `config.githubApiUrl` | `"https://api.github.com"` | URL de base de l'API REST de GitHub (`GITHUB_API_URL`). À changer pour GitHub Enterprise Server. |
| `config.logLevel` | `"info"` | Niveau de journalisation (`LOG_LEVEL`) : `debug`, `info`, `warn` ou `error`. |
| `config.orgAdminRepo` | `""` | Dépôt d'administration (`ORG_ADMIN_REPO`) qui porte les valeurs par défaut et la politique de l'organisation. `owner/name`, ou un `name` seul résolu chez le propriétaire de chaque cible. |
| `oidc.audience` | `""` | Revendication `aud` attendue (`OIDC_AUDIENCE`). La définir active OIDC. Utilisez la même valeur dans le workflow qui demande le jeton. |
| `oidc.issuers` | `[]` | Émetteurs de confiance (`OIDC_ISSUERS`), chacun en `https`. Vide, l'émetteur de GitHub Actions est utilisé. Exige `audience`. |
| `oidc.requireImmutableSubject` | `false` | Refuse un jeton dont le sujet ne contient pas les ID numériques du propriétaire et du dépôt (`OIDC_REQUIRE_IMMUTABLE_SUBJECT=1`). |
| `oidc.trustedJwksHosts` | `[]` | Exceptions d'hôte JWKS par émetteur (`OIDC_TRUSTED_JWKS_HOSTS`), sous la forme `issuer=host[,host]`. |

## Image et noms {#image}

Voir [Installation]({{< relref "installation#pin-the-image" >}}) pour fixer l'empreinte.

| Valeur | Par défaut | Description |
| --- | --- | --- |
| `fullnameOverride` | `""` | Remplace le nom complet des objets. |
| `image.digest` | `""` | Empreinte de l'image, `sha256:<hex>`. Définie, le chart produit `repository@digest`. Fixez-la en production. |
| `image.pullPolicy` | `"IfNotPresent"` | Politique de récupération de l'image. |
| `image.registry` | `"ghcr.io"` | Registre de l'image. |
| `image.repository` | `"depthmark/repositories-settings"` | Dépôt de l'image dans le registre. |
| `image.tag` | `""` | Étiquette de l'image. Vide, le `appVersion` du chart est utilisé. Ignorée quand `digest` est défini. |
| `imagePullSecrets` | `[]` | Secrets pour récupérer l'image depuis un registre privé. |
| `nameOverride` | `""` | Remplace le nom du chart dans le nom des objets. |

## Charge de travail {#workload}

Le Deployment, sa mise à l'échelle et son budget d'interruption.

| Valeur | Par défaut | Description |
| --- | --- | --- |
| `affinity` | `{}` | Règles d'affinité. |
| `autoscaling.behavior` | `{}` | Le bloc `behavior` d'autoscaling/v2, pour ralentir la mise à l'échelle pendant une rafale de webhooks. |
| `autoscaling.enabled` | `false` | Produit un HorizontalPodAutoscaler. |
| `autoscaling.maxReplicas` | `10` | Nombre maximal de réplicas. |
| `autoscaling.minReplicas` | `2` | Nombre minimal de réplicas. |
| `autoscaling.targetCPUUtilizationPercentage` | `80` | Utilisation CPU visée, en pourcentage. |
| `commonLabels` | `{}` | Étiquettes ajoutées à chaque objet. |
| `extraEnv` | `[]` | Variables d'environnement supplémentaires du conteneur. |
| `extraVolumeMounts` | `[]` | Montages de volumes supplémentaires du conteneur. |
| `extraVolumes` | `[]` | Volumes supplémentaires du pod. |
| `nodeSelector` | `{}` | Sélecteur de nœuds. |
| `pdb.enabled` | `true` | Produit un PodDisruptionBudget, pour qu'un drainage de nœud ne puisse pas évincer tous les réplicas à la fois. |
| `pdb.maxUnavailable` | `nil` | Pods qui peuvent être indisponibles pendant une interruption volontaire. Définissez ceci ou `minAvailable`. |
| `pdb.minAvailable` | `1` | Pods qui doivent rester disponibles pendant une interruption volontaire. Définissez ceci ou `maxUnavailable`. |
| `podAnnotations` | `{}` | Annotations supplémentaires du pod. |
| `podLabels` | `{}` | Étiquettes supplémentaires du pod. |
| `replicaCount` | `2` | Nombre de réplicas. Deux gardent le récepteur de webhooks disponible pendant un drainage de nœud. Chaque réplica vérifie la dérive de son côté. |
| `resources` | `{"limits":{"cpu":"200m","memory":"256Mi"},"requests":{"cpu":"50m","memory":"128Mi"}}` | Requêtes et limites de ressources du conteneur. |
| `revisionHistoryLimit` | `5` | Anciens ReplicaSets conservés pour `kubectl rollout undo`. |
| `terminationGracePeriodSeconds` | `30` | Secondes entre `SIGTERM` et `SIGKILL`. Doit dépasser la durée d'un webhook en cours. |
| `tolerations` | `[]` | Tolérances. |
| `topologySpreadConstraints` | `[]` | Contraintes de répartition topologique. |

## Sondes {#probes}

Voir [Supervision]({{< relref "monitoring#probes" >}}) pour ce que vérifie chaque sonde.

| Valeur | Par défaut | Description |
| --- | --- | --- |
| `probes.liveness.enabled` | `true` | Active la sonde de vivacité. |
| `probes.liveness.failureThreshold` | `3` | Échecs consécutifs avant que la sonde échoue. |
| `probes.liveness.initialDelaySeconds` | `10` | Secondes avant la première sonde. |
| `probes.liveness.periodSeconds` | `30` | Secondes entre deux sondes. |
| `probes.liveness.timeoutSeconds` | `3` | Secondes avant l'expiration d'une sonde. |
| `probes.readiness.enabled` | `true` | Active la sonde de disponibilité. |
| `probes.readiness.failureThreshold` | `3` | Échecs consécutifs avant que la sonde échoue. |
| `probes.readiness.initialDelaySeconds` | `5` | Secondes avant la première sonde. |
| `probes.readiness.periodSeconds` | `10` | Secondes entre deux sondes. |
| `probes.readiness.timeoutSeconds` | `3` | Secondes avant l'expiration d'une sonde. |
| `probes.startup.enabled` | `true` | Active la sonde de démarrage. |
| `probes.startup.failureThreshold` | `12` | Échecs consécutifs avant que la sonde échoue : 12 fois 5 secondes laissent 60 secondes au processus pour démarrer. |
| `probes.startup.initialDelaySeconds` | `5` | Secondes avant la première sonde. |
| `probes.startup.periodSeconds` | `5` | Secondes entre deux sondes. |
| `probes.startup.timeoutSeconds` | `3` | Secondes avant l'expiration d'une sonde. |

## Sécurité {#security}

Par défaut, le conteneur s'exécute sous l'UID 10001, en lecture seule, sans aucune capacité.

| Valeur | Par défaut | Description |
| --- | --- | --- |
| `podSecurityContext.fsGroup` | `10001` | Groupe propriétaire des volumes montés. |
| `podSecurityContext.runAsGroup` | `10001` | GID sous lequel le pod s'exécute. |
| `podSecurityContext.runAsNonRoot` | `true` | Refuse de s'exécuter en root. |
| `podSecurityContext.runAsUser` | `10001` | UID sous lequel le pod s'exécute. |
| `podSecurityContext.seccompProfile` | `{"type":"RuntimeDefault"}` | Profil seccomp de tous les conteneurs du pod. |
| `securityContext.allowPrivilegeEscalation` | `false` | Autorise l'élévation de privilèges. |
| `securityContext.capabilities.drop` | `["ALL"]` | Capacités Linux à retirer. |
| `securityContext.readOnlyRootFilesystem` | `true` | Monte le système de fichiers racine en lecture seule. |
| `securityContext.seccompProfile` | `{"type":"RuntimeDefault"}` | Profil seccomp du conteneur, prioritaire sur celui du pod. |
| `serviceAccount.annotations` | `{}` | Annotations du ServiceAccount. |
| `serviceAccount.automountServiceAccountToken` | `false` | Monte un jeton de l'API Kubernetes. Le service n'appelle jamais l'API Kubernetes. |
| `serviceAccount.create` | `true` | Produit un ServiceAccount. |
| `serviceAccount.name` | `""` | Nom du ServiceAccount. Vide, le nom complet de la version est utilisé. |

## Réseau {#networking}

Voir [Réseau]({{< relref "networking" >}}) pour publier `/webhook` et restreindre le trafic.

| Valeur | Par défaut | Description |
| --- | --- | --- |
| `httproute.annotations` | `{}` | Annotations de l'HTTPRoute. |
| `httproute.enabled` | `false` | Produit une HTTPRoute de Gateway API. |
| `httproute.hostnames` | `[]` | Noms d'hôte à router. |
| `httproute.parentRefs` | `[]` | Gateways auxquelles s'attacher : `name`, `kind`, `group`, `namespace`, `sectionName`. |
| `httproute.paths` | `[{"path":"/webhook","type":"PathPrefix"}]` | Chemins routés. La liste ne peut pas être vide, car une règle sans correspondance route tous les chemins. |
| `ingress.annotations` | `{}` | Annotations de l'Ingress. |
| `ingress.className` | `""` | Nom de la classe d'Ingress. |
| `ingress.enabled` | `false` | Produit un Ingress. |
| `ingress.hosts` | `[{"host":"repo-settings.example.com","paths":[{"path":"/webhook","pathType":"Prefix"}]}]` | Règles d'hôte. Par défaut, seul `/webhook` est publié. |
| `ingress.tls` | `[]` | Configuration TLS. |
| `networkPolicy.allowKubeDns` | `true` | Autorise la sortie vers kube-dns sur le port 53, dans la politique activée. |
| `networkPolicy.cilium.enabled` | `false` | Produit une CiliumNetworkPolicy. |
| `networkPolicy.cilium.extraEgress` | `[]` | Règles de sortie supplémentaires, ajoutées à la politique. |
| `networkPolicy.cilium.extraIngress` | `[]` | Règles d'entrée supplémentaires, ajoutées à la politique. |
| `networkPolicy.cilium.fqdns` | `[]` | Noms autorisés sur TCP 443, en `matchName` ou `matchPattern`, comme `api.github.com`. |
| `networkPolicy.cilium.fromEndpoints` | `[]` | Points de terminaison autorisés à joindre le port du Service. |
| `networkPolicy.native.cidrs` | `[]` | Plages CIDR autorisées sur TCP 443, comme celles de GitHub. |
| `networkPolicy.native.enabled` | `false` | Produit une NetworkPolicy d'entrée et de sortie. Le trafic qu'elle ne liste pas est refusé. |
| `networkPolicy.native.extraEgress` | `[]` | Règles de sortie supplémentaires, ajoutées à la politique. |
| `networkPolicy.native.extraIngress` | `[]` | Règles d'entrée supplémentaires, ajoutées à la politique. |
| `networkPolicy.native.from` | `[]` | Pairs autorisés à joindre le port du Service. Vide, aucun ne l'est. |
| `service.annotations` | `{}` | Annotations du Service. |
| `service.port` | `8080` | Port du Service. |
| `service.targetPort` | `8080` | Port du conteneur. Le chart en dérive l'`ADDR` du service. |
| `service.type` | `"ClusterIP"` | Type du Service. |

## Supervision {#monitoring}

Les deux exigent les CRD du Prometheus Operator. Voir [Supervision]({{< relref "monitoring" >}}).

| Valeur | Par défaut | Description |
| --- | --- | --- |
| `podMonitor.annotations` | `{}` | Annotations du PodMonitor. |
| `podMonitor.bearerTokenSecret` | `{}` | Secret et clé du jeton de `/metrics`. Vide, ceux de la version sont utilisés dès que les pods en exigent un ; à définir quand le PodMonitor vit dans un autre espace de noms. |
| `podMonitor.enabled` | `false` | Produit un PodMonitor. |
| `podMonitor.honorLabels` | `false` | Garde les étiquettes collectées quand elles entrent en conflit avec celles de la cible. |
| `podMonitor.interval` | `"30s"` | Intervalle de collecte. |
| `podMonitor.labels` | `{}` | Étiquettes supplémentaires du PodMonitor, comme celle que votre Prometheus sélectionne. |
| `podMonitor.metricRelabelings` | `[]` | Règles de réétiquetage appliquées aux séries collectées. |
| `podMonitor.namespace` | `""` | Espace de noms du PodMonitor. Vide, celui de la version est utilisé. |
| `podMonitor.path` | `"/metrics"` | Chemin à collecter. |
| `podMonitor.relabelings` | `[]` | Règles de réétiquetage appliquées avant la collecte. |
| `podMonitor.scrapeTimeout` | `"10s"` | Délai d'expiration de la collecte. |
| `serviceMonitor.annotations` | `{}` | Annotations du ServiceMonitor. |
| `serviceMonitor.bearerTokenSecret` | `{}` | Secret et clé du jeton de `/metrics`. Vide, ceux de la version sont utilisés dès que les pods en exigent un ; à définir quand le ServiceMonitor vit dans un autre espace de noms. |
| `serviceMonitor.enabled` | `false` | Produit un ServiceMonitor. |
| `serviceMonitor.honorLabels` | `false` | Garde les étiquettes collectées quand elles entrent en conflit avec celles de la cible. |
| `serviceMonitor.interval` | `"30s"` | Intervalle de collecte. |
| `serviceMonitor.labels` | `{}` | Étiquettes supplémentaires du ServiceMonitor, comme celle que votre Prometheus sélectionne. |
| `serviceMonitor.metricRelabelings` | `[]` | Règles de réétiquetage appliquées aux séries collectées. |
| `serviceMonitor.namespace` | `""` | Espace de noms du ServiceMonitor. Vide, celui de la version est utilisé. |
| `serviceMonitor.path` | `"/metrics"` | Chemin à collecter. |
| `serviceMonitor.relabelings` | `[]` | Règles de réétiquetage appliquées avant la collecte. |
| `serviceMonitor.scrapeTimeout` | `"10s"` | Délai d'expiration de la collecte. |

<!-- values:end -->
