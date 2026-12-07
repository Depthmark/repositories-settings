---
title: GitHub App
description: "Why the App needs each permission in deploy/github-app/manifest.json, and what the service does with each webhook event."
translationKey: reference-github-app
weight: 5
---

[`deploy/github-app/manifest.json`](https://github.com/Depthmark/repositories-settings/blob/main/deploy/github-app/manifest.json)
asks for the permissions and events below. [Register the App](../../get-started/register-the-app/)
shows how to create the App from it.

## Why each permission is required {#permissions}

| Permission                          | Level | Used for                                                                                                |
| ----------------------------------- | ----- | ------------------------------------------------------------------------------------------------------- |
| `administration: write`             | repo  | `PATCH /repos/:o/:r` (settings), topics, autolinks, branch protection, deploy keys, rulesets, collaborator add/remove |
| `actions: write`                    | repo  | `PUT /repos/:o/:r/actions/permissions`                                                                  |
| `secrets: write`                    | repo  | repository Actions secrets (delete only: values come from a separate store)                             |
| `actions_variables: write`          | repo  | repository Actions variables (create/update/delete)                                                     |
| `environments: write`               | repo  | environment lifecycle + protection rules                                                                |
| `deployments: write`                | repo  | required by GitHub for environment writes                                                               |
| `pages: write`                      | repo  | GitHub Pages settings                                                                                   |
| `repository_hooks: write`           | repo  | repository webhooks (`/repos/:o/:r/hooks`)                                                              |
| `repository_custom_properties: write` | repo  | reading and writing custom-property values on repos                                                     |
| `contents: read`                    | repo  | reading `.github/settings/*.yml` from the default branch and PR head                                    |
| `metadata: read`                    | repo  | mandatory for any App installation; also required by GraphQL prefetch and the commenter's permission lookup for `apply` |
| `pull_requests: write`              | repo  | the sticky dry-run comment on `pull_request.opened`/`synchronize`, the reply to a PR command, and the PR head lookup for `recheck` |
| `issues: read`                      | repo  | dependency of `pull_requests` permission family in GitHub's model                                       |
| `members: write`                    | org   | `PUT/DELETE /orgs/:org/teams/:slug/repos/...` to bind/unbind teams                                      |
| `organization_administration: read` | org   | resolving installation-by-owner via `/orgs/:org/installation`                                           |
| `organization_custom_properties: admin` | org | required to read property *definitions* alongside per-repo values                                       |

## Webhook events {#webhook-events}

| Event           | Action(s)                                | Effect                                                       |
| --------------- | ---------------------------------------- | ------------------------------------------------------------ |
| `push`          | (any)                                    | Reconcile when, and only when, the pushed ref is the repository's default branch |
| `pull_request`  | `opened`, `synchronize`, `reopened`      | Dry-run reconcile + upsert sticky diff/error comment         |
| `pull_request`  | `closed` (merged only)                   | Reconcile the repository's current default branch            |
| `issue_comment` | `created` (PRs only)                     | Parse `@repo-settings <verb>` and dispatch the command       |
| Settings events, see [Settings drift](../../concepts/drift/) | see that page | Report drift; never apply                  |

Every other event is acknowledged and ignored. A repository created,
archived, or transferred is picked up by the next push or manual run,
not by the event itself.
