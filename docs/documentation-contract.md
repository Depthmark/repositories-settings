# Documentation Contract

Version: 1.0.0
Last updated: 2026-12-06

This contract defines how **repositories-settings** and **repositories-settings-helm**
share one documentation site. It follows the contract github-sts keeps for
github-sts-helm and github-sts-action (`docs/documentation-contract.md` in
Depthmark/github-sts, 2.2.0), with the differences named below.

## Repository roles

There is one published site, at `https://depthmark.github.io/repositories-settings/`.
`Depthmark/repositories-settings` is the **site repository**: it owns
`hugo.yaml`, the theme, the navigation, the deploy workflow and the domain.
`Depthmark/repositories-settings-helm` is a **satellite**: it owns the words for
its chart and ships them as a content-only Hugo module that the site mounts.

| Repository | Role | Owns | Published at |
| --- | --- | --- | --- |
| `Depthmark/repositories-settings` | Site | What the service does: settings files, configuration, HTTP API, App permissions, metrics, drift, and the site itself | The whole site |
| `Depthmark/repositories-settings-helm` | Satellite | Chart values, rendered Kubernetes objects, chart install, upgrade and versioning | `/integrations/helm-chart/` |

A satellite has no `hugo.yaml`, no theme, no layouts and no deploy workflow. Its
`docs/` holds `content/en/`, `content/fr/` and its checks, and nothing that
renders on its own. If one of those appears, the satellite has stopped being a
satellite.

## How satellite content reaches the site

`docs/hugo.yaml` imports the satellite and mounts each language separately:

```yaml
module:
  imports:
    - path: github.com/imfing/hextra
    - path: github.com/Depthmark/repositories-settings-helm
      mounts:
        - source: docs/content/en
          target: content/integrations/helm-chart
          sites:
            matrix:
              languages: [en]
        - source: docs/content/fr
          target: content/integrations/helm-chart
          sites:
            matrix:
              languages: [fr]
```

- **The module is the satellite repository**, declared by a `go.mod` at its
  root with no dependencies. A second `go.mod` in `docs/` would shadow it.
- **The mount needs a language selector.** This site sets a per-language
  `contentDir`, so a `content/en/...` target mounts nothing, silently.
  `sites.matrix.languages` needs Hugo 0.153 or newer, the floor that
  `docs/.hugo-version` sets. Change the syntax and that file in one commit.

### Pin rules

1. **Pin a commit of the satellite's `main`.** The chart's release tags carry
   its component name, `repo-settings-vX.Y.Z`, and Go reads only `vX.Y.Z` as a
   module version. `hugo mod get github.com/Depthmark/repositories-settings-helm@<commit>`
   records the commit as a pseudo-version, which no later push can change.
   github-sts pins github-sts-helm the same way.
2. **Never import a branch or `@latest`.** The published site must be
   reproducible from `docs/go.mod` and `docs/go.sum` alone.
3. **Never pin a commit outside the satellite's `main`.** A feature branch
   publishes unmerged words, and its commits can disappear.
4. **Import, never copy.** A copy of a satellite page is drift waiting to
   happen.
5. **The satellite owns its words; the site owns its address.** The satellite
   chooses its pages; the site chooses the mount target, and so the URL.

### Publishing a satellite change takes two merges

1. Merge the change in the satellite.
2. Merge a change here that moves the pin with `hugo mod get`, committing
   `docs/go.mod` and `docs/go.sum`.

The site does not change until the second merge, and that merge is the one that
builds the satellite's pages and checks their links. To build against a
satellite change before it merges, replace the module with a local checkout of
its repository root:

```bash
make docs-check HELM_DOCS=../repositories-settings-helm
```

Without `HELM_DOCS` and without a pin, `make docs-build` stops with a message
that says both ways out.

### Links and anchors

A satellite page links to a site page with `relref` and an absolute path, such
as `{{< relref "/reference/api#api-authentication" >}}`, which fails the
build when the page is missing. A heading that another page links to carries an
explicit id written once in English and used in both languages, such as
`## Erreurs et langues {#errors-and-languages}`, so the same anchor resolves in
both trees.

Renaming a site page or a mount target that a satellite links to is a
coordinated change: fix the satellite first, merge it, then move the pin in the
same change as the rename.

## Language policy

- English is the source of every page. French is required.
- English is published at the root, French under `/fr/`.
- Each page pair shares a `translationKey`, and a satellite pair shares its
  `weight` too.
- French follows the terms in `internal/catalog/glossary.json` in this
  repository: `pull request` is `demande de tirage`, `repository` is `dépôt`,
  `dry run` is `simulation`, and `GitHub App`, `OIDC` and `YAML` stay as they
  are.

## Validation

| Repository | Command | Checks |
| --- | --- | --- |
| Site | `make docs-check` | Hugo with `--panicOnWarning`, translation parity, every link and anchor of the built site, satellite pages included, and the writing rules |
| Satellite | `make docs-check` | Every chart value and every template appears in `values.md` and `resources.md`, in both languages, and each page has its translation |

The site's `check-style.py` and `check-translations.py` read `docs/content` from
the working directory, so run them from the satellite's root to hold its pages
to the same rules before the pin moves.

## Synchronization

This file is the authoritative contract. A copy lives at
`docs/documentation-contract.md` in Depthmark/repositories-settings-helm, and
records the version it was copied from:

```markdown
Synchronized from: Depthmark/repositories-settings v1.0.0
Synchronized on: 2026-12-06
```

## Changelog

### 1.0.0 (2026-12-06)

- One site, repositories-settings, with repositories-settings-helm as its one
  satellite, mounted at `/integrations/helm-chart/` and pinned by commit.
