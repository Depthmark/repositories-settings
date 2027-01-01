---
title: Gérer un dépôt
description: "Installez l'App, ouvrez une demande de tirage qui ajoute .github/settings/*.yml, lisez les changements prévus, et fusionnez pour les appliquer."
translationKey: get-started-manage-a-repository
weight: 3
---

Un dépôt géré n'a besoin d'aucun workflow. La GitHub App fait le travail à
partir de ses webhooks :

1. Installez l'App sur le dépôt, ou sur chaque dépôt de l'organisation.
   Voir [Enregistrer l'App](../register-the-app/).
2. Ouvrez une demande de tirage qui ajoute ou modifie `.github/settings/*.yml`.
   L'App lance une simulation sur la tête de la demande de tirage, publie
   les changements prévus, ou les erreurs de validation, dans un commentaire
   épinglé, et rend son verdict dans la vérification `repo-settings`. Une
   demande de tirage depuis un fork, ou ouverte par un utilisateur sous la
   permission write, ne change jamais les paramètres : elle n'a ni
   simulation ni commentaire, et sa vérification échoue. Pour reprendre un
   tel changement, ouvrez-le de nouveau depuis une branche du dépôt.
3. Fusionnez-la. La poussée vers la branche par défaut applique la
   configuration. Utilisez les [commandes de PR](../../reference/pr-commands/)
   pour rafraîchir le diff ou réappliquer sans nouveau commit.

## Une première demande de tirage {#a-first-pull-request}

Chaque fichier gère une partie du dépôt, et un fichier que vous omettez
laisse cette partie telle quelle. Ces deux fichiers règlent les options de
fusion et protègent `main` :

```yaml
# .github/settings/repo.yml
_version: 1
repository:
  description: Payments API
  has_wiki: false
  allow_squash_merge: true
  allow_merge_commit: false
  allow_rebase_merge: false
  delete_branch_on_merge: true
topics: [payments, api]
```

```yaml
# .github/settings/branches.yml
_version: 1
branches:
  - pattern: main
    required_pull_request_reviews:
      required_approving_review_count: 1
      dismiss_stale_reviews: true
    required_linear_history: true
```

{{< callout type="warning" >}}
`branches.yml` possède toute la protection de chaque branche qu'il liste. Un
paramètre de protection que vous omettez pour une branche listée est désactivé,
et la simulation le montre.
{{< /callout >}}

[Fichiers de paramètres](../../reference/settings/) documente chaque fichier et chaque champ.

## Exiger la vérification {#require-the-check}

L'App publie une vérification, `repo-settings`, sur chaque demande de tirage
vers la branche par défaut :

| Conclusion | Quand |
| ---------- | ----- |
| `success`  | La demande de tirage ne modifie rien sous `.github/settings/`, ou ses paramètres correspondent déjà à GitHub |
| `neutral`  | Ses paramètres appliquent des changements à la fusion |
| `failure`  | Ses paramètres sont invalides, une section ne peut pas s'appliquer, la politique de l'organisation les refuse, ou la simulation n'a pas pu se terminer ; ou elle change des paramètres depuis un fork, ou son auteur a moins que la permission write, ce qu'aucune relance ni commande ne change |

Un ruleset qui exige la vérification laisse fusionner une demande de tirage
sur `success` et `neutral`. Associez la vérification à l'ID de l'App, affiché
sur la page de paramètres de l'App, pour qu'aucun workflow ni aucune autre
App ne puisse la publier, et ne donnez à la règle aucun acteur de
contournement : la vérification est ce qui empêche un fork de changer vos
paramètres, puisqu'une fois ses commits fusionnés, l'App les applique comme
les autres. GitHub accepte l'App comme source une fois qu'elle a publié la
vérification : ouvrez d'abord une demande de tirage.

Pour un dépôt, ajoutez le ruleset à `.github/settings/rulesets.yml`, à côté
des rulesets que le fichier liste déjà :

```yaml
# .github/settings/rulesets.yml
_version: 1
rulesets:
  - name: require-repo-settings
    target: branch
    enforcement: active
    conditions:
      ref_name:
        include: ["~DEFAULT_BRANCH"]
        exclude: []
    rules:
      - type: required_status_checks
        parameters:
          strict_required_status_checks_policy: false
          required_status_checks:
            - context: repo-settings
              integration_id: 123456
```

Pour chaque dépôt d'une organisation, un propriétaire crée plutôt un ruleset
d'organisation, qu'aucun dépôt ne peut retirer :

```bash
gh api orgs/ORG/rulesets --method POST --input - <<'EOF'
{
  "name": "require-repo-settings",
  "target": "branch",
  "enforcement": "active",
  "conditions": {
    "ref_name": {"include": ["~DEFAULT_BRANCH"], "exclude": []},
    "repository_name": {"include": ["~ALL"], "exclude": []}
  },
  "rules": [{
    "type": "required_status_checks",
    "parameters": {
      "strict_required_status_checks_policy": false,
      "required_status_checks": [{"context": "repo-settings", "integration_id": 123456}]
    }
  }]
}
EOF
```

{{< callout type="warning" >}}
Ne ciblez que les dépôts où l'App est installée. Une demande de tirage d'un
autre dépôt ciblé ne reçoit jamais la vérification, et ne peut donc pas
fusionner.
{{< /callout >}}

## Vérifier un fichier avant de le valider {#check-a-file}

`POST /api/validate` analyse les fichiers sans lire GitHub et sans
identifiant :

```bash
jq -n --rawfile repo .github/settings/repo.yml \
  '{files: [{name: "repo.yml", content: $repo}]}' |
  curl -s -X POST http://localhost:8080/api/validate \
    -H 'Content-Type: application/json' -d @-
```

Il répond `200` quand chaque fichier est valide, et `422` avec chaque
problème sinon. Il ne résout pas la politique de l'organisation et
n'inspecte pas l'état réel de GitHub.

## L'API HTTP {#the-http-api}

L'[API HTTP](../../reference/api/) s'adresse aux opérateurs qui scriptent
une exécution, par exemple depuis un job GitHub Actions qui envoie son jeton
OIDC (voir [Authentification de l'API](../../reference/api/#api-authentication)).
N'ajoutez pas de workflow qui appelle `/api/check` sur les demandes de
tirage : l'App y commente déjà, et les deux publieraient.
