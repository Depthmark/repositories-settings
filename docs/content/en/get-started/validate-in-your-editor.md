---
title: Validate in your editor
description: "Point a settings file at its JSON Schema to get completion and the pull request's verdict on every rule that depends only on the file, before you push."
translationKey: get-started-validate-in-your-editor
weight: 5
---

Each settings file has a JSON Schema, generated from the rules the service
applies to a pull request. An editor that reads it completes keys and
values, and marks what the pull request would refuse, before you push.

1. Install a YAML extension that reads JSON Schemas, such as Red Hat's
   YAML extension for VS Code. Other editors run the same
   `yaml-language-server`.
2. Start the file with a comment that names its schema:

   ```yaml
   # yaml-language-server: $schema=https://depthmark.github.io/repositories-settings/schemas/v1/teams.json
   _version: 1
   teams:
     - slug: payments
       permission: push
   ```

3. Name the schema after the file: `repo.json` for `repo.yml`,
   `deploy-keys.json` for `deploy-keys.yml`, and so on for every file of
   [Settings files](../../reference/settings/#files), `policy.yml` and
   `suborgs.yml` included.

## Map every file at once {#map-every-file}

Without a comment in each file, VS Code maps the schemas from
`.vscode/settings.json`:

```json
{
  "yaml.schemas": {
    "https://depthmark.github.io/repositories-settings/schemas/v1/repo.json": ".github/settings/repo.yml",
    "https://depthmark.github.io/repositories-settings/schemas/v1/teams.json": ".github/settings/teams.yml",
    "https://depthmark.github.io/repositories-settings/schemas/v1/branches.json": ".github/settings/branches.yml"
  }
}
```

Add one line for each file the repository holds.

## What the editor checks {#what-the-editor-checks}

Every rule that depends only on the file: unknown keys, the type of each
value, booleans written `true` or `false`, required fields, allowed
values, ranges, lengths, patterns, list sizes, URLs, and the fields that
are [not supported yet](../../reference/settings/webhooks/#not-supported-yet).
An empty file passes, as it manages nothing.

## What only the pull request checks {#what-only-the-pull-request-checks}

The pull request stays the authority. It also refuses what a schema cannot
say:

- Two entries of a list that share their key, such as two `teams` with the
  same `slug`: JSON Schema has no rule for it.
- An unquoted date in `custom-properties.yml`, such as
  `launched: 2024-01-01`: the service reads a date, a YAML 1.2 editor reads
  text. Quote it.
- A file the service does not read, such as `team.yml`.
- [Org policy](../../concepts/org-layering-and-policy/) and resources an
  operator disabled, which both need the running service.

## Where the editor is stricter {#where-the-editor-is-stricter}

The editor never accepts a file the pull request refuses, and refuses a few
the pull request accepts:

- A number or a boolean in a field with a pattern, a list of values or a
  length, such as `topics: [2024]`. The service keeps the text `2024`; the
  schema asks for `"2024"`.
- A URL with a character RFC 3986 does not allow, such as a space in a path.

Quote the value, or encode the URL, and both accept it.

## Versions {#versions}

The schemas under `/schemas/v1/` describe `_version: 1`. A rule that would
refuse a file `_version: 1` accepts ships under `/schemas/v2/`, with
`_version: 2`.
