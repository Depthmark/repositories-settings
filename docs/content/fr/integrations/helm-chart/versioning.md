---
title: Versions
description: Comment fixer la version du chart, ce que signifient sa version et son appVersion, et comment une version est produite.
weight: 9
translationKey: helm-chart-versioning
---

## Choisir une référence {#choose-a-reference}

| Référence | Exemple | À utiliser quand |
| --- | --- | --- |
| Version du chart | `--version 0.1.1` | Par défaut. Vous revoyez chaque mise à niveau. |
| Empreinte du chart | `oci://ghcr.io/depthmark/charts/repo-settings@sha256:...` | Un moteur de politiques vérifie l'artefact du chart, ou il vous faut une référence que personne ne peut déplacer. |
| Aucune version | aucune | Jamais. Helm installe le chart le plus récent : ce qui tourne dépend du jour où vous avez lancé la commande. |

Le chart déploie une GitHub App qui change les paramètres des dépôts de toute une organisation. Fixez sa version comme celle de toute dépendance privilégiée, dans vos valeurs et dans l'outil de CD qui les applique.

Tant que la version majeure vaut `0`, un changement incompatible augmente la version mineure. Lisez le [journal des modifications](https://github.com/Depthmark/repositories-settings/blob/main/CHANGELOG.md) pour chaque version que vous franchissez, pas seulement celle où vous arrivez. Il couvre le service et le chart. Les changements propres au chart jusqu'à 0.1.0 sont dans son [ancien journal](https://github.com/Depthmark/repositories-settings-helm/blob/main/charts/repo-settings/CHANGELOG.md).

## Version du chart et version de l'application {#chart-version-and-app-version}

Le chart et le service sont publiés ensemble, à une seule version.

| Champ de `Chart.yaml` | Sens |
| --- | --- |
| `version` | La version publiée du chart. Un changement du service ou du chart l'augmente. |
| `appVersion` | La version de repositories-settings avec laquelle le chart a été testé, toujours égale à `version`, et la valeur par défaut de `image.tag`. |

Fixez les deux avec `--version`. Pour exécuter une autre image que celle du chart, définissez `image.digest`, et lisez d'abord le [journal des modifications](https://github.com/Depthmark/repositories-settings/blob/main/CHANGELOG.md).

## Comment une version est produite {#how-a-release-is-produced}

1. Les demandes de tirage sont fusionnées dans `main` par écrasement, avec un titre de commit conventionnel comme `feat:` ou `fix:`.
2. Release Please garde ouverte une demande de tirage de version avec le journal des modifications et la prochaine version du service et du chart.
3. La fusionner crée l'étiquette `vX.Y.Z` et une version GitHub à l'état de brouillon.
4. Le workflow de publication pousse l'image, puis le chart vers `ghcr.io/depthmark/charts/repo-settings`. Il signe chacun avec cosign, sans clé, au moyen de l'identité GitHub Actions de la publication.
5. Le workflow joint le chart à la version GitHub et la publie. Une version publiée a donc son image et son chart.

## Vérifier la provenance d'un chart {#check-the-source-of-a-chart}

Deux noms dans le certificat de la signature disent d'où vient un chart :

| Nom | Valeur |
| --- | --- |
| Identité de signature | `https://github.com/Depthmark/reusable-workflows/.github/workflows/helm-package-push.yml@<commit>`, pour chaque version |
| Dépôt source | `Depthmark/repositories-settings`. Pour 0.1.0 et les versions antérieures, `Depthmark/repositories-settings-helm`, où le chart vivait auparavant. |

Une politique qui vérifie le dépôt source refuse les charts plus récents tant qu'elle n'accepte pas `Depthmark/repositories-settings`.
