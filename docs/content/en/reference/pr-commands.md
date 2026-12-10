---
title: PR commands
description: "The @repo-settings commands a contributor types on a pull request, who may run them, and how the sticky comment is kept."
translationKey: reference-pr-commands
weight: 4
---

When the App is installed on a repo, contributors can drive the bot from
inside a PR, Dependabot-style. Mention the App by its slug at the start
of a comment line, optionally followed by a verb:

| Comment                       | Effect                                                              |
| ----------------------------- | ------------------------------------------------------------------- |
| `@repo-settings recheck`      | Dry-run the pull request's head and refresh the sticky diff comment and the `repo-settings` check. |
| `@repo-settings diff`         | Alias of `recheck`.                                                 |
| `@repo-settings apply`        | Apply the default branch's configuration now, not the pull request's: unmerged settings never skip review. The service asks GitHub for the commenter's permission on the repository; `write`, `maintain` and `admin` apply, while `read`, `triage` and a failed lookup are refused. |
| `@repo-settings help`         | Post the command list. Also fires when a known slug appears on a line with no verb. |
| `/repo-settings <verb>`       | Slash variant: same set of verbs.                                   |

Comment lines that *don't* start with the trigger are ignored, so prose
like "thanks @repo-settings, looks good" or `> @repo-settings apply`
(quoted reply) won't fire commands. The slug is `APP_SLUG`, `repo-settings`
unless the deployment sets another.

## The sticky comment {#the-sticky-comment}

The bot maintains one **sticky comment** per PR, tagged with an
invisible HTML marker (`<!-- repo-settings:sticky -->`). Reruns update
that comment in place rather than stacking new ones. The sticky carries
either:

- the rendered diff table (no changes / N planned changes), or
- a list of validation errors when `.github/settings/*.yml` can't be
  parsed at the PR's head SHA, with the offending file names and the
  exact issues to fix.

The bot writes the sticky comment in `DEFAULT_LANGUAGE`, English or
French. Commands stay English in both, and resource names, fields, values,
logins and GitHub's own messages are never translated, so a reader can
search their YAML for exactly what the comment names. Configuration issue
lines are English in both languages for now.
