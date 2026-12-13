# Documentation site

The site at [depthmark.github.io/repositories-settings](https://depthmark.github.io/repositories-settings/)
is built from this directory with [Hugo](https://gohugo.io/) and the
[Hextra](https://imfing.github.io/hextra/) theme, the same toolchain as
github-sts. `deploy-github-page.yml` publishes it on every push to `main`
that touches `docs/`, and `docs-check.yml` runs `make docs-check` on every
pull request that does.

| Path | Holds |
| --- | --- |
| `content/en/` | The English pages, the source of every translation |
| `content/fr/` | The French pages, one for each English page, at the same path |
| `hugo.yaml` | Site configuration and the top menu |
| `i18n/` | Labels the theme shows, per language |
| `static/` | The logo and its dark-theme variant under `images/`, the favicon set that replaces Hextra's, and the settings files' JSON Schemas under `schemas/v1/`, which `make schemas` writes |
| `assets/css/custom.css` | The Depthmark accent colour and the logo's responsive size |
| `scripts/` | The checks `make docs-check` runs |
| `.hugo-version` | The Hugo version CI builds with |
| `go.mod`, `go.sum` | The Hextra theme and the commit of the Helm chart's pages, mounted under `/integrations/helm-chart/` |
| `documentation-contract.md` | How the chart repository ships its pages to this site, and how the pin moves |

## Edit a page

1. Change the English page under `content/en/`.
2. Make the same change to the French page at the same path under
   `content/fr/`, keeping its headings and their `{#id}` anchors. French
   follows the terms in [`internal/catalog/glossary.json`](../internal/catalog/glossary.json).
3. Run `make docs-serve` and read the result at
   `http://localhost:1313/repositories-settings/`.
4. Run `make docs-check`, and fix what it reports.

A new page needs the same `translationKey` in both languages. Link between
pages with relative paths, such as `../../reference/api/#api-authentication`;
a heading that another page links to keeps an explicit `{#id}`, so the
anchor is the same in English and French.

## Edit a Helm chart page

The pages under Integrations, Helm chart, live in
[repositories-settings-helm](https://github.com/Depthmark/repositories-settings-helm)
under `docs/content/`, and this site mounts them at the commit `go.mod` pins.

1. Change the page in a checkout of the chart repository.
2. Run `make docs-check HELM_DOCS=<that checkout's root>` here.
3. Merge the change there, then move the pin here and commit `go.mod` and `go.sum`:
   `cd docs && hugo mod get github.com/Depthmark/repositories-settings-helm@<commit>`.

[`documentation-contract.md`](documentation-contract.md) gives the rules.

## What `make docs-check` enforces

| Check | Fails on |
| --- | --- |
| Hugo build, `--panicOnWarning` | A broken shortcode, front matter or reference |
| `scripts/check-translations.py` | A page without its translation or `translationKey`, a different heading count, or a French page under 75 % of the English word count |
| `scripts/check-links.py` | An internal link or anchor that leads nowhere in the built site, Helm chart pages included |
| `scripts/check-style.py` | An em or en dash in prose, a hype word such as "seamless", or generic filler such as "it is important to note" |
| `scripts/check-fields.py` | A settings reference table that lists a field its file's JSON Schema lacks, misses one it has, or lists one not supported yet |

The settings examples under `content/*/reference/settings/` must also load:
`TestReferenceExamples_Load` in `internal/config` reads the first YAML block of
every page, in both languages, and fails `make ci` on one the engine refuses.
