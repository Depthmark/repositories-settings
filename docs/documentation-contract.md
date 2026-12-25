# Documentation Contract

Version: 2.0.0
Last updated: 2026-12-25

One repository holds the service, its Helm chart and their documentation, and
publishes one site at `https://depthmark.github.io/repositories-settings/`. The
site imports no page from another repository.

## Who owns which words

| Section | Documents |
| --- | --- |
| `/integrations/helm-chart/` | Chart values, rendered Kubernetes objects, chart install, upgrade and versioning |
| Every other section | What the service does: settings files, configuration, HTTP API, App permissions, metrics and drift |

A chart page links to the service's page instead of repeating it, and the other
way round. A pull request that changes the service or the chart changes its
pages too.

## Links and anchors

A heading that another page links to carries an explicit id written once in
English and used in both languages, such as
`## Erreurs et langues {#errors-and-languages}`, so the same anchor resolves in
both trees. Renaming a page or such an id also changes every link to it, in the
same pull request.

## Language policy

- English is the source of every page. French is required.
- English is published at the root, French under `/fr/`.
- Each page pair shares a `translationKey`, and a chart page pair shares its
  `weight` too.
- French follows the terms in `internal/catalog/glossary.json`: `pull request`
  is `demande de tirage`, `repository` is `dépôt`, `dry run` is `simulation`,
  and `GitHub App`, `OIDC` and `YAML` stay as they are.

## Validation

`make docs-check` runs every check that [`README.md`](README.md) lists, and
`docs-check.yml` runs it on each pull request that touches `docs/` or
`deploy/helm/`.

## Changelog

### 2.0.0 (2026-12-25)

- The Helm chart and its pages live in this repository. The site no longer
  mounts another repository's pages, and there is no pin to move.

### 1.0.0 (2026-12-06)

- One site, which mounted the pages of the chart's own repository.
