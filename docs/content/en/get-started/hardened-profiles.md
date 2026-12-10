---
title: Hardened profiles
description: "Copy-ready settings for a trunk-based or a git flow repository: protected branches and tags, gated environments, reviewed merges, and the reason behind each setting."
translationKey: get-started-hardened-profiles
weight: 4
---

Two profiles share one baseline and differ only in how pull requests
reach `main`. Copy the baseline files and one profile into
`.github/settings/`, replace the IDs, and open a pull request: the dry run
lists every change before anything is applied.

{{< callout type="warning" >}}
`rulesets.yml`, `environments.yml` and `teams.yml` are authoritative. A
ruleset, environment or team binding on GitHub that the file does not list
is deleted or unbound by the merge. Read the dry run before you merge.
{{< /callout >}}

## Pick a profile {#pick-a-profile}

| | Trunk-based | Git flow |
| --- | --- | --- |
| Long-lived branches | `main` | `main` and `develop` |
| Short-lived branches | Feature branches into `main` | `feature/*` into `develop`; `release/*` and `hotfix/*` into `main` |
| Merge into `main` | Squash only | Merge commit only |
| Production deploys from | `main` | `main` |

The examples use these values. Replace each one before you open the pull
request:

| Value | Stands for | Find yours with |
| --- | --- | --- |
| `4567890` | The `release-managers` team | `gh api orgs/ORG/teams/release-managers --jq .id` |
| `123456` | The GitHub App that creates release tags | `gh api apps/APP-SLUG --jq .id` |
| `15368` | The GitHub Actions App | Keep it when your checks run in GitHub Actions |
| `ci` | A required check | The check name your workflow reports, usually the job name |

## Baseline for both profiles {#baseline}

### Security features {#security}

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

| Setting | Why |
| --- | --- |
| `secret_scanning_push_protection` | Refuses a push that contains a known secret format, before the secret reaches the history. Scanning alone only reports it afterwards, when it must already be rotated. |
| `secret_scanning` | Finds secrets already in the history and in issues. |
| `vulnerability_alerts`, `automated_security_fixes` | A vulnerable dependency raises an alert, and Dependabot opens the fix as a pull request that goes through the same review as any other. |
| `private_vulnerability_reporting` | A researcher reports a flaw privately instead of in a public issue. |

On a private repository, secret scanning needs a GitHub security licence;
without one, GitHub refuses the change.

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

| Setting | Why |
| --- | --- |
| `default_workflow_permissions: read` | Every workflow starts with a read-only `GITHUB_TOKEN`. A workflow that needs write asks for it in its own `permissions:` block, where a reviewer sees it. |
| `can_approve_pull_request_reviews: false` | A workflow cannot approve a pull request, so a script cannot stand in for the required reviewer. |
| `allowed_actions: selected` | Only actions from GitHub and from the owners in `patterns_allowed` run. A pull request that adds an action from anyone else fails until a reviewed change to `actions.yml` allows that owner. |
| `verified_allowed: false` | A verified badge says who publishes an action, not that its code is safe. Allow each owner by name instead. |

### Team access {#team-access}

```yaml
# .github/settings/teams.yml
_version: 1
teams:
  - slug: payments
    permission: push
  - slug: release-managers
    permission: maintain
```

| Setting | Why |
| --- | --- |
| Teams instead of collaborators | Access follows team membership, so a person who leaves the team loses access to every repository at once. |
| `maintain`, never `admin` | `maintain` manages issues, pull requests and releases, but cannot edit rulesets, environments or Actions settings. Only organization owners keep `admin`, and a ruleset or branch protection change they make in the GitHub UI is reported as drift. |

Leave `collaborators.yml` out. It needs at least one entry, so it cannot
express "no direct collaborators"; check the repository's collaborator list
in the GitHub UI instead.

### Environments {#environments}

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

| Setting | Why |
| --- | --- |
| `protected_branches: true` | Only a protected branch can deploy. A workflow on a pull request branch cannot reach the environment, or read its secrets. |
| `reviewers` | A member of `release-managers` approves every production deployment. |
| `prevent_self_review: true` | The person who started the deployment cannot approve it: production always needs two people. |
| `wait_timer: 15` | Fifteen minutes between the approval and the deployment, to cancel one approved by mistake. |

GitHub counts only branch protection rules for "protected branches", and
when no branch protection rule exists in the repository, every branch can
deploy. Each profile's `branches.yml` therefore keeps a minimal rule on the
branches that deploy, even though its rulesets do the real work.

`protected_branches` admits branches only, and every protected branch:
in git flow, `develop` can deploy to production too, and the reviewers are
the gate. To deploy production from `main` alone, or from tags, set
`custom_branch_policies: true` and add the patterns in the GitHub UI: the
service does not apply named branch policies yet.

### Code owners {#code-owners}

`require_code_owner_review` in the rulesets below reads a CODEOWNERS file.
It is a file in the repository, not a setting:

```text
# .github/CODEOWNERS
*           @acme/payments
/.github/   @acme/platform
```

| Line | Why |
| --- | --- |
| `/.github/` owned by `platform` | `.github/settings/` changes the protections themselves, and `.github/workflows/` changes what runs with the repository's secrets. A change to either, including to CODEOWNERS, needs the platform team. |
| `*` owned by the product team | Every pull request needs an approval from the people who own the code. |

### Release tags {#release-tags}

Both profiles end their `rulesets.yml` with the same two tag rulesets:

| Ruleset | Rules | Why |
| --- | --- | --- |
| `release-tags-create` | `creation`, bypassed by the release App only | Nobody creates a `v*` tag by hand, so every release comes from the release pipeline. |
| `release-tags-locked` | `update`, `deletion`, bypassed by nobody | A published tag never moves and is never deleted. Consumers who pinned `v1.4.0` keep the code they reviewed. |

The rules sit in two rulesets because a bypass covers every rule in its
own ruleset: with one ruleset, the release App could also move or delete a
tag. Give that bypass to a dedicated GitHub App, not to the GitHub Actions
App `15368`: bypassing `15368` lets every workflow with
`contents: write` create a release tag.

## Trunk-based profile {#trunk-based}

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

| Setting | Why |
| --- | --- |
| Squash only | One reviewed pull request becomes one commit on `main`: each commit passed CI, and one revert undoes one change. |
| `squash_merge_commit_title: PR_TITLE` | The commit title is the pull request title the reviewers read. `COMMIT_OR_PR_TITLE` uses the commit's own message when the branch has a single commit, so the title would depend on how the branch was written. |
| `squash_merge_commit_message: PR_BODY` | The commit body is the reviewed description, not the list of "wip" and "fix typo" messages that `COMMIT_MESSAGES` keeps. |
| `allow_rebase_merge: false` | A rebase merge writes new commits, one per branch commit, and CI never ran on each of them alone. |
| `allow_auto_merge`, `allow_update_branch` | Auto-merge waits for every review and check, so it removes the wait without removing a gate. "Update branch" brings a branch up to date, which the strict check policy requires. |
| `delete_branch_on_merge`, `has_wiki: false` | A merged branch is deleted, so it is not reused by accident. A wiki is edited outside pull requests, so its changes are never reviewed. |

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

This rule exists so that `main` counts as a protected branch for
`environments.yml`. A section left out of a listed branch is turned off,
and that is intended here: the ruleset below holds the reviews and checks.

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

| Rule | Why |
| --- | --- |
| No `bypass_actors` on `main` | Nobody skips the rules, administrators included. An emergency change is a ruleset edit in the GitHub UI by an organization owner, which the drift check reports. |
| `deletion`, `non_fast_forward` | `main` cannot be deleted or rewritten, so a commit that was reviewed stays in the history. |
| `required_linear_history` | No merge commit lands on `main`, so `git log main` reads one change per commit. |
| `allowed_merge_methods: [squash]` | The merge button offers squash only on `main`, whatever `repo.yml` allows. |
| `required_review_thread_resolution` | An open review comment blocks the merge until someone answers it. |
| `integration_id: 15368` | Only a check from GitHub Actions satisfies `ci`. |

The review settings that tie an approval to the latest commit are in
[Approve and test the latest commit](#latest-commit).

## Git flow profile {#git-flow}

Features are squashed into `develop`. A release or a hotfix reaches `main`
with a merge commit, and `main` goes back into `develop` the same way:

1. Cut `release/1.4` from `develop`, or `hotfix/1.4.1` from `main`.
2. Open its pull request into `main` and merge it with a merge commit.
3. The release App tags the merge commit on `main` with `v1.4.0`.
4. Cut a branch such as `sync/v1.4.0` from `main`, open its pull request
   into `develop`, and merge it with a merge commit.

Step 4 uses a branch cut from `main` because the strict check policy asks
for the head branch to be up to date: "Update branch" on a pull request
from `main` itself would push to `main`, which the ruleset refuses.

Make `develop` the default branch in the GitHub UI, so new pull requests
target it. The App applies the settings pushed to the default branch, so
a settings change applies when it merges into `develop`, not at the next
release.

### Why a merge commit into `main` {#why-merge-commit}

A squash writes a new commit on `main` with the same content as the
release branch but no shared history with `develop`. Git then still sees
every commit of `develop` as missing from `main`: the next release pull
request lists the previous release again, and conflicts wherever a hotfix
touched the same lines. A merge commit makes the released commits
themselves part of `main`, so `main` holds the exact commits that were
tested, and the next release shows only what is new.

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

| Setting | Why |
| --- | --- |
| Squash and merge commit allowed | The repository allows both, and each branch's ruleset picks one with `allowed_merge_methods`. |
| `merge_commit_title: PR_TITLE` | The merge commit is titled after the pull request, such as "release: 1.4.0", instead of "Merge pull request #123 from acme/release/1.4". |
| `merge_commit_message: PR_BODY` | The merge commit carries the reviewed release notes. |
| `delete_branch_on_merge` | `release/*`, `hotfix/*` and `sync/*` branches go away once merged. `main` and `develop` stay, because their `deletion` rule stops GitHub from deleting them. |

The other settings and their reasons are those of the
[trunk-based `repo.yml`](#trunk-repo).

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

Staging deploys from `develop` and production from `main`, so both need a
branch protection rule for `protected_branches` to hold.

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

| Rule | Why |
| --- | --- |
| `main`: `allowed_merge_methods: [merge]` | Only a merge commit reaches `main`, for the reason [above](#why-merge-commit). |
| `develop`: `allowed_merge_methods: [squash, merge]` | Features are squashed; the sync from `main` must be a merge commit, or `develop` and `main` drift apart again. |
| No `required_linear_history` | It refuses every merge commit, which git flow needs on both branches. |
| `release-branches-create` | Only `release-managers` cut a release or a hotfix, so a release branch always has an owner. |
| `release-branches`: `non_fast_forward`, no `deletion` | A release branch is never rewritten while it is in review, and it can still be deleted once merged. |

The rules shared with the trunk-based profile have the reasons given
[there](#trunk-rulesets).

## Approve and test the latest commit {#latest-commit}

Four settings make sure what merges is the latest push, reviewed and
tested, and not an earlier state of the branch:

| Setting | Stops |
| --- | --- |
| `dismiss_stale_reviews_on_push: true` | An approval given before a new push still counting after it. |
| `require_last_push_approval: true` | Merging a push nobody else approved: the author cannot add a commit after the approval, and a reviewer cannot push a change and then approve it. |
| `strict_required_status_checks_policy: true` | Checks that passed against an old `main`. The branch must contain the latest base, so CI tested what `main` will be after the merge. |
| `allowed_merge_methods` | A merge method that writes different commits from the ones reviewed and tested. |

### With a merge queue {#merge-queue}

On a busy trunk, the strict policy makes every open pull request update
its branch after each merge. A merge queue tests each pull request on top
of `main` and of the pull requests queued before it, then merges in that
order. Add this rule to the `main` ruleset, and set
`strict_required_status_checks_policy` to `false`, since the queue already
tests on the latest base:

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

GitHub requires all seven parameters. Every workflow that reports a
required check must also run on the `merge_group` event, or the queue
waits for a check that never comes. Check that your plan offers merge
queues for the repository's visibility before you add the rule.

## Pull requests from people you do not know {#unknown-contributors}

The files above already stop a stranger, or a careless collaborator, from
getting a change in alone:

| Setting | Stops |
| --- | --- |
| `require_code_owner_review` with CODEOWNERS | A pull request merging without an approval from the owners of what it touches. |
| `require_last_push_approval` | A commit slipped in after the approval. |
| `integration_id: 15368` on each required check | A fake check: a commit status named `ci` from another App or a personal token does not satisfy the rule. |
| `default_workflow_permissions: read`, `can_approve_pull_request_reviews: false` | A workflow writing to the repository, or approving a pull request, unless a reviewed workflow file asks for it. |
| `allowed_actions: selected` | A pull request running an action from an owner nobody allowed. |
| Teams instead of collaborators | A person keeping access after leaving the team. |

Some controls stay in the GitHub UI, because the service does not manage
them yet or because they are not repository settings:

| Where | Set it to | Why |
| --- | --- | --- |
| Settings, Actions, fork pull request workflows | Require approval for all external contributors | A stranger's pull request can change a workflow; a maintainer reads it before it runs. |
| Settings, Actions, private repository forks | Do not send write tokens or secrets | A fork's workflow runs the fork author's code. |
| Settings, moderation, interaction limits | Prior contributors or collaborators, for a while | Stops a wave of spam pull requests on a public repository. |
| Workflows on `pull_request_target` | Never check out and run the pull request's code | That event runs with a write token and the repository's secrets. |

## Enforce it for every repository {#enforce}

With an [org admin repository](../../concepts/org-layering-and-policy/),
put the baseline files in its `.github/settings/` as organization
defaults, and add a `policy.yml` that refuses any repository falling below
the baseline:

```yaml
# .github/settings/policy.yml in the admin repository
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

| Rule | Refuses |
| --- | --- |
| `repo.locked: [visibility]` | A repository setting its own visibility, such as making itself public. |
| `rulesets.min_required_approvers: 1` | A `pull_request` rule with `required_approving_review_count: 0`. |
| `security.locked: true` | A repository turning off a security feature. |
| `actions.allow_repo_level: false` | A repository `actions.yml`, so no repository widens the list of allowed actions. |
| `environments.production_requires_reviewers` | A `production` environment without a reviewer. |

A repository file replaces the organization file of the same name as a
whole; the two are never merged entry by entry. A repository
`rulesets.yml` therefore replaces every default ruleset, the tag rulesets
included: copy them into it. `policy.yml` does
not go through `/api/validate`, and an invalid one stops every reconcile,
so merge it through a reviewed pull request.
