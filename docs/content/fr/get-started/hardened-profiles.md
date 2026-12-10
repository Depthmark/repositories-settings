---
title: Profils renforcés
description: "Des paramètres prêts à copier pour un dépôt en trunk-based ou en git flow : branches et étiquettes protégées, environnements gardés, fusions revues, et la raison de chaque paramètre."
translationKey: get-started-hardened-profiles
weight: 4
---

Deux profils partagent une même base et ne diffèrent que par la façon dont
les demandes de tirage atteignent `main`. Copiez les fichiers de base et un
profil dans `.github/settings/`, remplacez les identifiants, et ouvrez une
demande de tirage : la simulation liste chaque changement avant que rien ne
soit appliqué.

{{< callout type="warning" >}}
`rulesets.yml`, `environments.yml` et `teams.yml` font autorité. Un
ruleset, un environnement ou une liaison d'équipe présent sur GitHub que le
fichier ne liste pas est supprimé ou retiré par la fusion. Lisez la
simulation avant de fusionner.
{{< /callout >}}

## Choisir un profil {#pick-a-profile}

| | Trunk-based | Git flow |
| --- | --- | --- |
| Branches longues | `main` | `main` et `develop` |
| Branches courtes | Branches de fonctionnalité vers `main` | `feature/*` vers `develop` ; `release/*` et `hotfix/*` vers `main` |
| Fusion vers `main` | Squash seulement | Commit de fusion seulement |
| La production se déploie depuis | `main` | `main` |

Les exemples utilisent ces valeurs. Remplacez chacune avant d'ouvrir la
demande de tirage :

| Valeur | Représente | Trouvez la vôtre avec |
| --- | --- | --- |
| `4567890` | L'équipe `release-managers` | `gh api orgs/ORG/teams/release-managers --jq .id` |
| `123456` | La GitHub App qui crée les étiquettes de version | `gh api apps/APP-SLUG --jq .id` |
| `15368` | L'App GitHub Actions | Gardez-la si vos vérifications tournent dans GitHub Actions |
| `ci` | Une vérification requise | Le nom de vérification que publie votre workflow, en général le nom du job |

## Base commune aux deux profils {#baseline}

### Fonctions de sécurité {#security}

```yaml
# .github/settings/security.yml
_version: 1
security:
  vulnerability_alerts: true
  automated_security_fixes: true
  secret_scanning: true
  secret_scanning_push_protection: true
  private_vulnerability_reporting: true
```

| Paramètre | Pourquoi |
| --- | --- |
| `secret_scanning_push_protection` | Refuse une poussée qui contient un secret d'un format connu, avant que le secret n'entre dans l'historique. L'analyse seule le signale après coup, quand il faut déjà le renouveler. |
| `secret_scanning` | Trouve les secrets déjà présents dans l'historique et dans les tickets. |
| `vulnerability_alerts`, `automated_security_fixes` | Une dépendance vulnérable lève une alerte, et Dependabot ouvre le correctif comme une demande de tirage qui passe par la même revue que les autres. |
| `private_vulnerability_reporting` | Un chercheur signale une faille en privé plutôt que dans un ticket public. |

Sur un dépôt privé, l'analyse des secrets demande une licence de sécurité
GitHub ; sans elle, GitHub refuse le changement.

### Actions {#actions}

```yaml
# .github/settings/actions.yml
_version: 1
actions:
  enabled: true
  allowed_actions: selected
  github_owned_allowed: true
  verified_allowed: false
  patterns_allowed:
    - "acme/*"
  default_workflow_permissions: read
  can_approve_pull_request_reviews: false
```

| Paramètre | Pourquoi |
| --- | --- |
| `default_workflow_permissions: read` | Chaque workflow démarre avec un `GITHUB_TOKEN` en lecture seule. Un workflow qui doit écrire le demande dans son propre bloc `permissions:`, là où un relecteur le voit. |
| `can_approve_pull_request_reviews: false` | Un workflow ne peut pas approuver une demande de tirage : aucun script ne remplace le relecteur requis. |
| `allowed_actions: selected` | Seules les actions de GitHub et des propriétaires listés dans `patterns_allowed` s'exécutent. Une demande de tirage qui ajoute une action d'un autre propriétaire échoue jusqu'à ce qu'un changement revu de `actions.yml` autorise ce propriétaire. |
| `verified_allowed: false` | Un badge vérifié dit qui publie une action, pas que son code est sûr. Autorisez plutôt chaque propriétaire par son nom. |

### Accès des équipes {#team-access}

```yaml
# .github/settings/teams.yml
_version: 1
teams:
  - slug: payments
    permission: push
  - slug: release-managers
    permission: maintain
```

| Paramètre | Pourquoi |
| --- | --- |
| Des équipes plutôt que des collaborateurs | L'accès suit l'appartenance à l'équipe : une personne qui quitte l'équipe perd d'un coup l'accès à chaque dépôt. |
| `maintain`, jamais `admin` | `maintain` gère les tickets, les demandes de tirage et les versions, mais ne peut modifier ni les rulesets, ni les environnements, ni les paramètres d'Actions. Seuls les propriétaires de l'organisation gardent `admin`, et un changement de ruleset ou de protection de branche qu'ils font dans l'interface GitHub est signalé comme une dérive. |

Omettez `collaborators.yml`. Il exige au moins une entrée, il ne peut donc
pas exprimer « aucun collaborateur direct » ; vérifiez plutôt la liste des
collaborateurs du dépôt dans l'interface GitHub.

### Environnements {#environments}

```yaml
# .github/settings/environments.yml
_version: 1
environments:
  - name: staging
    deployment_branch_policy:
      protected_branches: true
      custom_branch_policies: false
  - name: production
    wait_timer: 15
    prevent_self_review: true
    reviewers:
      - type: Team
        id: "4567890"
    deployment_branch_policy:
      protected_branches: true
      custom_branch_policies: false
```

| Paramètre | Pourquoi |
| --- | --- |
| `protected_branches: true` | Seule une branche protégée peut déployer. Un workflow sur la branche d'une demande de tirage n'atteint pas l'environnement, ni ses secrets. |
| `reviewers` | Un membre de `release-managers` approuve chaque déploiement en production. |
| `prevent_self_review: true` | La personne qui a lancé le déploiement ne peut pas l'approuver : la production demande toujours deux personnes. |
| `wait_timer: 15` | Quinze minutes entre l'approbation et le déploiement, pour annuler un déploiement approuvé par erreur. |

Pour les « branches protégées », GitHub ne compte que les règles de
protection de branche, et quand aucune règle de protection de branche
n'existe dans le dépôt, toutes les branches peuvent déployer. Le
`branches.yml` de chaque profil garde donc une règle minimale sur les
branches qui déploient, même si ses rulesets font le vrai travail.

`protected_branches` n'admet que des branches, et toutes les branches
protégées : en git flow, `develop` peut aussi déployer en production, et ce
sont les relecteurs qui gardent la porte. Pour déployer la production
depuis `main` seule, ou depuis des étiquettes, réglez
`custom_branch_policies: true` et ajoutez les motifs dans l'interface
GitHub : le service n'applique pas encore les politiques de branches
nommées.

### Propriétaires du code {#code-owners}

`require_code_owner_review`, dans les rulesets ci-dessous, lit un fichier
CODEOWNERS. C'est un fichier du dépôt, pas un paramètre :

```text
# .github/CODEOWNERS
*           @acme/payments
/.github/   @acme/platform
```

| Ligne | Pourquoi |
| --- | --- |
| `/.github/` appartient à `platform` | `.github/settings/` change les protections elles-mêmes, et `.github/workflows/` change ce qui s'exécute avec les secrets du dépôt. Un changement de l'un ou de l'autre, CODEOWNERS compris, demande l'équipe plateforme. |
| `*` appartient à l'équipe produit | Chaque demande de tirage demande l'approbation des personnes qui possèdent le code. |

### Étiquettes de version {#release-tags}

Les deux profils terminent leur `rulesets.yml` par les deux mêmes rulesets
d'étiquettes :

| Ruleset | Règles | Pourquoi |
| --- | --- | --- |
| `release-tags-create` | `creation`, contournée par l'App de publication seulement | Personne ne crée une étiquette `v*` à la main : chaque version sort du pipeline de publication. |
| `release-tags-locked` | `update`, `deletion`, contournées par personne | Une étiquette publiée ne bouge jamais et n'est jamais supprimée. Qui a épinglé `v1.4.0` garde le code qu'il a revu. |

Les règles sont dans deux rulesets, car un contournement couvre toutes les
règles de son propre ruleset : avec un seul ruleset, l'App de publication
pourrait aussi déplacer ou supprimer une étiquette. Donnez ce
contournement à une GitHub App dédiée, pas à l'App GitHub Actions `15368` :
contourner `15368` laisse chaque workflow doté de `contents: write` créer
une étiquette de version.

## Profil trunk-based {#trunk-based}

### `repo.yml` {#trunk-repo}

```yaml
# .github/settings/repo.yml
_version: 1
repository:
  has_wiki: false
  allow_squash_merge: true
  allow_merge_commit: false
  allow_rebase_merge: false
  allow_auto_merge: true
  allow_update_branch: true
  delete_branch_on_merge: true
  squash_merge_commit_title: PR_TITLE
  squash_merge_commit_message: PR_BODY
```

| Paramètre | Pourquoi |
| --- | --- |
| Squash seulement | Une demande de tirage revue devient un seul commit sur `main` : chaque commit a passé la CI, et un seul revert annule un seul changement. |
| `squash_merge_commit_title: PR_TITLE` | Le titre du commit est le titre de la demande de tirage que les relecteurs ont lu. `COMMIT_OR_PR_TITLE` prend le message du commit quand la branche n'en a qu'un, si bien que le titre dépendrait de la façon dont la branche a été écrite. |
| `squash_merge_commit_message: PR_BODY` | Le corps du commit est la description revue, pas la liste de messages « wip » et « fix typo » que garde `COMMIT_MESSAGES`. |
| `allow_rebase_merge: false` | Une fusion par rebase écrit de nouveaux commits, un par commit de la branche, et la CI n'a jamais tourné sur chacun d'eux seul. |
| `allow_auto_merge`, `allow_update_branch` | La fusion automatique attend chaque revue et chaque vérification : elle supprime l'attente sans supprimer de garde. « Update branch » met une branche à jour, ce qu'exige la politique stricte des vérifications. |
| `delete_branch_on_merge`, `has_wiki: false` | Une branche fusionnée est supprimée, elle n'est donc pas réutilisée par erreur. Un wiki se modifie hors des demandes de tirage, ses changements ne sont donc jamais revus. |

### `branches.yml` {#trunk-branches}

```yaml
# .github/settings/branches.yml
_version: 1
branches:
  - pattern: main
    enforce_admins: true
    allow_force_pushes: false
    allow_deletions: false
```

Cette règle existe pour que `main` compte comme une branche protégée pour
`environments.yml`. Une section omise d'une branche listée est désactivée,
et c'est voulu ici : le ruleset ci-dessous porte les revues et les
vérifications.

### `rulesets.yml` {#trunk-rulesets}

```yaml
# .github/settings/rulesets.yml
_version: 1
rulesets:
  - name: main
    target: branch
    enforcement: active
    conditions:
      ref_name:
        include: ["~DEFAULT_BRANCH"]
        exclude: []
    rules:
      - type: deletion
      - type: non_fast_forward
      - type: required_linear_history
      - type: pull_request
        parameters:
          required_approving_review_count: 1
          dismiss_stale_reviews_on_push: true
          require_code_owner_review: true
          require_last_push_approval: true
          required_review_thread_resolution: true
          allowed_merge_methods: [squash]
      - type: required_status_checks
        parameters:
          strict_required_status_checks_policy: true
          required_status_checks:
            - context: ci
              integration_id: 15368
  - name: release-tags-create
    target: tag
    enforcement: active
    conditions:
      ref_name:
        include: ["refs/tags/v*"]
        exclude: []
    bypass_actors:
      - actor_type: Integration
        actor_id: 123456
        bypass_mode: always
    rules:
      - type: creation
  - name: release-tags-locked
    target: tag
    enforcement: active
    conditions:
      ref_name:
        include: ["refs/tags/v*"]
        exclude: []
    rules:
      - type: update
        parameters:
          update_allows_fetch_and_merge: false
      - type: deletion
```

| Règle | Pourquoi |
| --- | --- |
| Aucun `bypass_actors` sur `main` | Personne ne contourne les règles, administrateurs compris. Un changement d'urgence est une modification du ruleset dans l'interface GitHub par un propriétaire de l'organisation, que la vérification de dérive signale. |
| `deletion`, `non_fast_forward` | `main` ne peut être ni supprimée ni réécrite : un commit revu reste dans l'historique. |
| `required_linear_history` | Aucun commit de fusion n'arrive sur `main`, donc `git log main` se lit un changement par commit. |
| `allowed_merge_methods: [squash]` | Le bouton de fusion n'offre que le squash sur `main`, quoi que permette `repo.yml`. |
| `required_review_thread_resolution` | Un commentaire de revue ouvert bloque la fusion jusqu'à ce que quelqu'un y réponde. |
| `integration_id: 15368` | Seule une vérification venue de GitHub Actions satisfait `ci`. |

Les paramètres de revue qui lient une approbation au dernier commit sont
dans [Approuver et tester le dernier commit](#latest-commit).

## Profil git flow {#git-flow}

Les fonctionnalités sont squashées dans `develop`. Une version ou un
correctif atteint `main` par un commit de fusion, et `main` revient dans
`develop` de la même façon :

1. Créez `release/1.4` depuis `develop`, ou `hotfix/1.4.1` depuis `main`.
2. Ouvrez sa demande de tirage vers `main` et fusionnez-la par un commit de
   fusion.
3. L'App de publication pose l'étiquette `v1.4.0` sur le commit de fusion
   de `main`.
4. Créez une branche comme `sync/v1.4.0` depuis `main`, ouvrez sa demande
   de tirage vers `develop`, et fusionnez-la par un commit de fusion.

L'étape 4 passe par une branche créée depuis `main`, car la politique
stricte des vérifications exige que la branche de tête soit à jour :
« Update branch » sur une demande de tirage partant de `main` elle-même
pousserait sur `main`, ce que refuse le ruleset.

Faites de `develop` la branche par défaut dans l'interface GitHub, pour que
les nouvelles demandes de tirage la visent. L'App applique les paramètres
poussés sur la branche par défaut : un changement de paramètres s'applique
donc quand il est fusionné dans `develop`, pas à la version suivante.

### Pourquoi un commit de fusion vers `main` {#why-merge-commit}

Un squash écrit sur `main` un nouveau commit au même contenu que la
branche de version, mais sans historique commun avec `develop`. Git voit
alors encore chaque commit de `develop` comme absent de `main` : la
demande de tirage de la version suivante liste à nouveau la version
précédente, et entre en conflit partout où un correctif a touché les mêmes
lignes. Un commit de fusion fait des commits publiés eux-mêmes une partie
de `main` : `main` contient exactement les commits qui ont été testés, et
la version suivante ne montre que ce qui est nouveau.

### `repo.yml` {#git-flow-repo}

```yaml
# .github/settings/repo.yml
_version: 1
repository:
  has_wiki: false
  allow_squash_merge: true
  allow_merge_commit: true
  allow_rebase_merge: false
  allow_auto_merge: true
  allow_update_branch: true
  delete_branch_on_merge: true
  squash_merge_commit_title: PR_TITLE
  squash_merge_commit_message: PR_BODY
  merge_commit_title: PR_TITLE
  merge_commit_message: PR_BODY
```

| Paramètre | Pourquoi |
| --- | --- |
| Squash et commit de fusion permis | Le dépôt permet les deux, et le ruleset de chaque branche en choisit un avec `allowed_merge_methods`. |
| `merge_commit_title: PR_TITLE` | Le commit de fusion porte le titre de la demande de tirage, comme « release: 1.4.0 », au lieu de « Merge pull request #123 from acme/release/1.4 ». |
| `merge_commit_message: PR_BODY` | Le commit de fusion porte les notes de version revues. |
| `delete_branch_on_merge` | Les branches `release/*`, `hotfix/*` et `sync/*` disparaissent une fois fusionnées. `main` et `develop` restent, car leur règle `deletion` empêche GitHub de les supprimer. |

Les autres paramètres, et leurs raisons, sont ceux du
[`repo.yml` trunk-based](#trunk-repo).

### `branches.yml` {#git-flow-branches}

```yaml
# .github/settings/branches.yml
_version: 1
branches:
  - pattern: main
    enforce_admins: true
    allow_force_pushes: false
    allow_deletions: false
  - pattern: develop
    enforce_admins: true
    allow_force_pushes: false
    allow_deletions: false
```

Le staging se déploie depuis `develop` et la production depuis `main` :
les deux ont besoin d'une règle de protection de branche pour que
`protected_branches` tienne.

### `rulesets.yml` {#git-flow-rulesets}

```yaml
# .github/settings/rulesets.yml
_version: 1
rulesets:
  - name: main
    target: branch
    enforcement: active
    conditions:
      ref_name:
        include: ["refs/heads/main"]
        exclude: []
    rules:
      - type: deletion
      - type: non_fast_forward
      - type: pull_request
        parameters:
          required_approving_review_count: 1
          dismiss_stale_reviews_on_push: true
          require_code_owner_review: true
          require_last_push_approval: true
          required_review_thread_resolution: true
          allowed_merge_methods: [merge]
      - type: required_status_checks
        parameters:
          strict_required_status_checks_policy: true
          required_status_checks:
            - context: ci
              integration_id: 15368
  - name: develop
    target: branch
    enforcement: active
    conditions:
      ref_name:
        include: ["refs/heads/develop"]
        exclude: []
    rules:
      - type: deletion
      - type: non_fast_forward
      - type: pull_request
        parameters:
          required_approving_review_count: 1
          dismiss_stale_reviews_on_push: true
          require_code_owner_review: true
          require_last_push_approval: true
          required_review_thread_resolution: true
          allowed_merge_methods: [squash, merge]
      - type: required_status_checks
        parameters:
          strict_required_status_checks_policy: true
          required_status_checks:
            - context: ci
              integration_id: 15368
  - name: release-branches-create
    target: branch
    enforcement: active
    conditions:
      ref_name:
        include: ["refs/heads/release/*", "refs/heads/hotfix/*"]
        exclude: []
    bypass_actors:
      - actor_type: Team
        actor_id: 4567890
        bypass_mode: always
    rules:
      - type: creation
  - name: release-branches
    target: branch
    enforcement: active
    conditions:
      ref_name:
        include: ["refs/heads/release/*", "refs/heads/hotfix/*"]
        exclude: []
    rules:
      - type: non_fast_forward
  - name: release-tags-create
    target: tag
    enforcement: active
    conditions:
      ref_name:
        include: ["refs/tags/v*"]
        exclude: []
    bypass_actors:
      - actor_type: Integration
        actor_id: 123456
        bypass_mode: always
    rules:
      - type: creation
  - name: release-tags-locked
    target: tag
    enforcement: active
    conditions:
      ref_name:
        include: ["refs/tags/v*"]
        exclude: []
    rules:
      - type: update
        parameters:
          update_allows_fetch_and_merge: false
      - type: deletion
```

| Règle | Pourquoi |
| --- | --- |
| `main` : `allowed_merge_methods: [merge]` | Seul un commit de fusion atteint `main`, pour la raison donnée [plus haut](#why-merge-commit). |
| `develop` : `allowed_merge_methods: [squash, merge]` | Les fonctionnalités sont squashées ; la synchronisation depuis `main` doit être un commit de fusion, sinon `develop` et `main` divergent à nouveau. |
| Pas de `required_linear_history` | Cette règle refuse tout commit de fusion, et git flow en a besoin sur les deux branches. |
| `release-branches-create` | Seule l'équipe `release-managers` crée une version ou un correctif : une branche de version a toujours un responsable. |
| `release-branches` : `non_fast_forward`, sans `deletion` | Une branche de version n'est jamais réécrite pendant sa revue, et peut tout de même être supprimée une fois fusionnée. |

Les règles communes avec le profil trunk-based ont les raisons données
[là-bas](#trunk-rulesets).

## Approuver et tester le dernier commit {#latest-commit}

Quatre paramètres garantissent que ce qui est fusionné est la dernière
poussée, revue et testée, et non un état antérieur de la branche :

| Paramètre | Empêche |
| --- | --- |
| `dismiss_stale_reviews_on_push: true` | Qu'une approbation donnée avant une nouvelle poussée compte encore après elle. |
| `require_last_push_approval: true` | De fusionner une poussée que personne d'autre n'a approuvée : l'auteur ne peut pas ajouter un commit après l'approbation, et un relecteur ne peut pas pousser un changement puis l'approuver lui-même. |
| `strict_required_status_checks_policy: true` | Des vérifications passées contre un ancien `main`. La branche doit contenir la dernière base, donc la CI a testé ce que sera `main` après la fusion. |
| `allowed_merge_methods` | Une méthode de fusion qui écrit d'autres commits que ceux qui ont été revus et testés. |

### Avec une file de fusion {#merge-queue}

Sur un trunk chargé, la politique stricte oblige chaque demande de tirage
ouverte à mettre sa branche à jour après chaque fusion. Une file de fusion
teste chaque demande de tirage par-dessus `main` et par-dessus les demandes
de tirage placées avant elle dans la file, puis fusionne dans cet ordre.
Ajoutez cette règle au ruleset `main`, et réglez
`strict_required_status_checks_policy` à `false`, puisque la file teste
déjà sur la dernière base :

```yaml
      - type: merge_queue
        parameters:
          merge_method: SQUASH
          grouping_strategy: ALLGREEN
          check_response_timeout_minutes: 60
          max_entries_to_build: 5
          min_entries_to_merge: 1
          max_entries_to_merge: 5
          min_entries_to_merge_wait_minutes: 5
```

GitHub exige les sept paramètres. Chaque workflow qui publie une
vérification requise doit aussi tourner sur l'événement `merge_group`,
sinon la file attend une vérification qui ne vient jamais. Vérifiez que
votre forfait offre les files de fusion pour la visibilité du dépôt avant
d'ajouter la règle.

## Demandes de tirage de personnes inconnues {#unknown-contributors}

Les fichiers ci-dessus empêchent déjà un inconnu, ou un collaborateur
négligent, de faire entrer seul un changement :

| Paramètre | Empêche |
| --- | --- |
| `require_code_owner_review` avec CODEOWNERS | Qu'une demande de tirage soit fusionnée sans l'approbation des propriétaires de ce qu'elle touche. |
| `require_last_push_approval` | Qu'un commit se glisse après l'approbation. |
| `integration_id: 15368` sur chaque vérification requise | Une fausse vérification : un statut de commit nommé `ci` venu d'une autre App ou d'un jeton personnel ne satisfait pas la règle. |
| `default_workflow_permissions: read`, `can_approve_pull_request_reviews: false` | Qu'un workflow écrive dans le dépôt, ou approuve une demande de tirage, sans qu'un fichier de workflow revu le demande. |
| `allowed_actions: selected` | Qu'une demande de tirage exécute une action d'un propriétaire que personne n'a autorisé. |
| Des équipes plutôt que des collaborateurs | Qu'une personne garde son accès après avoir quitté l'équipe. |

Certains contrôles restent dans l'interface GitHub, parce que le service
ne les gère pas encore ou parce que ce ne sont pas des paramètres de
dépôt :

| Où | Réglez-le sur | Pourquoi |
| --- | --- | --- |
| Settings, Actions, workflows des demandes de tirage de forks | Approbation requise pour tous les contributeurs externes | La demande de tirage d'un inconnu peut changer un workflow ; un mainteneur le lit avant qu'il ne s'exécute. |
| Settings, Actions, forks de dépôts privés | Ne pas envoyer de jetons en écriture ni de secrets | Le workflow d'un fork exécute le code de l'auteur du fork. |
| Settings, modération, limites d'interaction | Contributeurs antérieurs ou collaborateurs, pour un temps | Arrête une vague de demandes de tirage indésirables sur un dépôt public. |
| Workflows sur `pull_request_target` | Ne jamais extraire ni exécuter le code de la demande de tirage | Cet événement s'exécute avec un jeton en écriture et les secrets du dépôt. |

## L'imposer à chaque dépôt {#enforce}

Avec un [dépôt d'administration](../../concepts/org-layering-and-policy/),
placez les fichiers de base dans son `.github/settings/` comme valeurs par
défaut de l'organisation, et ajoutez un `policy.yml` qui refuse tout dépôt
qui descend sous la base :

```yaml
# .github/settings/policy.yml dans le dépôt d'administration
_version: 1
policy:
  repo:
    locked: [visibility]
  rulesets:
    min_required_approvers: 1
  security:
    locked: true
  actions:
    allow_repo_level: false
  environments:
    production_requires_reviewers: true
    production_min_reviewers: 1
```

| Règle | Refuse |
| --- | --- |
| `repo.locked: [visibility]` | Un dépôt qui règle sa propre visibilité, par exemple pour se rendre public. |
| `rulesets.min_required_approvers: 1` | Une règle `pull_request` avec `required_approving_review_count: 0`. |
| `security.locked: true` | Un dépôt qui désactive une fonction de sécurité. |
| `actions.allow_repo_level: false` | Un `actions.yml` de dépôt : aucun dépôt n'élargit la liste des actions permises. |
| `environments.production_requires_reviewers` | Un environnement `production` sans relecteur. |

Un fichier de dépôt remplace en entier le fichier de l'organisation du
même nom ; les deux ne sont jamais fusionnés entrée par entrée. Un
`rulesets.yml` de dépôt remplace donc chaque ruleset par défaut, rulesets
d'étiquettes compris : copiez-les dedans. `policy.yml` ne passe pas par
`/api/validate`, et un fichier invalide arrête chaque réconciliation :
fusionnez-le par une demande de tirage revue.
