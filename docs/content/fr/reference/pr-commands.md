---
title: Commandes de PR
description: "Les commandes @repo-settings qu'un contributeur tape sur une demande de tirage, qui peut les lancer, et comment le commentaire épinglé est tenu."
translationKey: reference-pr-commands
weight: 4
---

Quand l'App est installée sur un dépôt, les contributeurs peuvent piloter
le bot depuis une PR, à la manière de Dependabot. Mentionnez l'App par son
slug au début d'une ligne de commentaire, suivi éventuellement d'un verbe :

| Commentaire                   | Effet                                                               |
| ----------------------------- | ------------------------------------------------------------------- |
| `@repo-settings recheck`      | Lance une simulation sur la tête de la demande de tirage et rafraîchit le commentaire épinglé du diff et la vérification `repo-settings`. |
| `@repo-settings diff`         | Alias de `recheck`.                                                 |
| `@repo-settings apply`        | Applique maintenant la configuration de la branche par défaut, pas celle de la demande de tirage : des paramètres non fusionnés n'échappent jamais à la revue. Le service demande à GitHub la permission du commentateur sur le dépôt ; `write`, `maintain` et `admin` appliquent, tandis que `read`, `triage` et une recherche échouée sont refusés. |
| `@repo-settings help`         | Publie la liste des commandes. Se déclenche aussi quand un slug connu apparaît sur une ligne sans verbe. |
| `/repo-settings <verb>`       | Variante avec barre oblique : les mêmes verbes.                    |

Les lignes de commentaire qui ne *commencent pas* par le déclencheur sont
ignorées : une phrase comme « merci @repo-settings, ça me va » ou
`> @repo-settings apply` (réponse citée) ne lance aucune commande. Le slug
est `APP_SLUG`, `repo-settings` sauf si le déploiement en fixe un autre.

## Le commentaire épinglé {#the-sticky-comment}

Le bot tient un seul **commentaire épinglé** par PR, marqué d'un repère
HTML invisible (`<!-- repo-settings:sticky -->`). Les nouvelles exécutions
mettent ce commentaire à jour sur place au lieu d'en empiler de nouveaux.
Le commentaire épinglé contient soit :

- le tableau de diff rendu (aucun changement / N changements prévus), soit
- une liste d'erreurs de validation quand `.github/settings/*.yml` ne peut
  pas être analysé au SHA de tête de la PR, avec les noms des fichiers en
  cause et les problèmes exacts à corriger.

Le bot écrit le commentaire épinglé dans `DEFAULT_LANGUAGE`, en anglais ou
en français. Les commandes restent en anglais dans les deux langues, et les
noms de ressource, champs, valeurs, identifiants et messages propres à
GitHub ne sont jamais traduits : un lecteur peut ainsi chercher dans son
YAML exactement ce que nomme le commentaire. Les lignes de problèmes de
configuration restent en anglais dans les deux langues pour l'instant.
