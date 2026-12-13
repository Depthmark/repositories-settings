---
title: Settings files
description: "The files of .github/settings/, the rules every one of them follows, and how to check one before you commit it."
translationKey: reference-settings
weight: 1
---

A managed repository describes its settings in `.github/settings/`, one
file per part of the repository. Every file is optional: a file you leave
out leaves that part of the repository as it is.

```
.github/settings/
  repo.yml               repository settings and topics
  branches.yml           branch protection
  rulesets.yml           rulesets
  teams.yml              team access
  collaborators.yml      direct collaborators
  environments.yml       deployment environments
  webhooks.yml           repository webhooks
  autolinks.yml          autolink references
  actions.yml            GitHub Actions permissions
  security.yml           security and analysis features
  pages.yml              GitHub Pages
  secrets.yml            Actions secret names
  variables.yml          Actions variables
  deploy-keys.yml        deploy keys
  custom-properties.yml  custom property values
```

The [org admin repository](../../concepts/org-layering-and-policy/) reads
the same files as organization defaults, plus `policy.yml` and
`suborgs.yml`.

## Rules every file follows {#rules}

1. **`_version: 1` comes first.** Every repository file starts with it, and
   any other value is an error.
2. **Only known keys.** A misspelt key is an error naming the field and its
   line, not a setting that silently does nothing.
3. **Booleans are `true` or `false`.** `yes`, `on`, `"true"` and `1` are
   errors. A null leaves the setting unset.
4. **What you omit stays as it is, what you list is complete.** A scalar you
   never write is not managed. A list you write is authoritative: GitHub
   items missing from it are deleted, unless the file's page says otherwise.
   [What it manages](../../concepts/what-is-managed/) explains both rules.
5. **An empty file is the same as no file.** So is a file holding only `~`,
   `null` or `---`. It manages nothing; it does not delete everything.

## Check a file {#check-a-file}

`POST /api/validate` applies these rules and each file's own, without
reading GitHub and without a credential:

```bash
jq -n --rawfile repo .github/settings/repo.yml \
      --rawfile branches .github/settings/branches.yml \
  '{files: [{name: "repo.yml", content: $repo},
            {name: "branches.yml", content: $branches}]}' |
  curl -s -X POST https://repo-settings.example.com/api/validate \
    -H 'Content-Type: application/json' -d @-
```

`name` is the file name alone, such as `repo.yml`. The answer is `200` when
every file is valid, `422` with each issue when one is not. It does not
check `policy.yml` or `suborgs.yml`, resolve org policy, or read live state.

To see the same issues while you type, point the file at its JSON Schema:
[Validate in your editor](../../get-started/validate-in-your-editor/).

## Files {#files}

| File | Manages | Lists are matched by |
| ---- | ------- | -------------------- |
| [`repo.yml`](repo/) | Repository settings and topics | (topics replace the list) |
| [`branches.yml`](branches/) | Branch protection of each listed branch | `pattern` |
| [`rulesets.yml`](rulesets/) | Rulesets | `name` |
| [`teams.yml`](teams/) | Team access | `slug` |
| [`collaborators.yml`](collaborators/) | Direct collaborators | `username` |
| [`environments.yml`](environments/) | Deployment environments | `name` |
| [`webhooks.yml`](webhooks/) | Repository webhooks | `url` |
| [`autolinks.yml`](autolinks/) | Autolink references | `key_prefix` |
| [`actions.yml`](actions/) | GitHub Actions permissions | |
| [`security.yml`](security/) | Security and analysis features | |
| [`pages.yml`](pages/) | GitHub Pages | |
| [`secrets.yml`](secrets/) | Actions secret names | `name` |
| [`variables.yml`](variables/) | Actions variables | `name` |
| [`deploy-keys.yml`](deploy-keys/) | Deploy keys | `title` |
| [`custom-properties.yml`](custom-properties/) | Custom property values | |
| [`policy.yml`](policy/) | Org admin policy, admin repository only | |
| [`suborgs.yml`](suborgs/) | Suborg tiers, admin repository only | `name` |
