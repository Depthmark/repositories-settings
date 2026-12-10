---
title: Settings drift
description: "A change to a managed setting made outside repo-settings is dry-run, logged and counted within a minute, and never reverted."
translationKey: concepts-drift
weight: 4
---

When someone other than repo-settings changes a setting it manages, the
service reports it as drift. It dry-runs only the resource the event
names, against the default branch's settings, 30 seconds after the first
event, so a burst of edits is checked once. It logs a `settings drift`
line with the repository, the event, the sender and each changed field
path, and counts it in `repo_settings_drift_detected_total`. It never
reverts: correcting drift takes a push to the default branch, such as a
merge, or an operator's `POST /api/reconcile`.

| Event                    | Action(s)                                              | Resource checked |
| ------------------------ | ------------------------------------------------------ | ---------------- |
| `branch_protection_rule` | (any)                                                  | branches         |
| `repository_ruleset`     | (any)                                                  | rulesets         |
| `member`                 | (any)                                                  | collaborators    |
| `team_add`, `team`       | `team`: `added_to_repository`, `removed_from_repository`, `edited` | teams |
| `deploy_key`             | (any)                                                  | deploy keys      |
| `custom_property_values` | (any)                                                  | custom properties |
| `security_and_analysis`  | (none)                                                 | security         |
| `repository`             | `edited`, `privatized`, `publicized`                   | repository, topics |

Only repo-settings' own changes, sent by `<APP_SLUG>[bot]`, are left out:
another App's bot, `github-actions[bot]` and people can all drift a
setting. GitHub sends no event for Actions permissions, repository
webhooks, autolinks, environments, variables or Pages, and does not
redeliver a failed delivery on its own, so drift there goes unreported.
A check still waiting at shutdown is dropped and logged.

[Metrics](../../reference/metrics/) lists the two drift series, and
[Monitoring](../../operations/monitoring/#drift-alerts) gives an alert for each.
