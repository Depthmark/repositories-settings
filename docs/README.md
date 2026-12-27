# Documentation site

The site at [depthmark.github.io/repositories-settings](https://depthmark.github.io/repositories-settings/)
is built from this directory with [Hugo](https://gohugo.io/) and the
[kit](https://github.com/Depthmark/depthmark.github.io/tree/main/kit) that every
Depthmark site shares, which brings the [Hextra](https://imfing.github.io/hextra/)
theme. `deploy-github-page.yml` publishes it on every push to `main` that touches
`docs/` or the released version, and `docs-check.yml` runs `make docs-check` on
every pull request that touches `docs/` or the Helm chart in `deploy/helm/`.

| Path | Holds |
| --- | --- |
| `content/en/` | The English pages, the source of every translation |
| `content/fr/` | The French pages, one for each English page, at the same path |
| `hugo.yaml` | Site configuration |
| `static/` | The logo that the repository's README shows, under `images/`, and the settings files' JSON Schemas under `schemas/v1/`, which `make schemas` writes |
| `layouts/docs/home.html`, `assets/css/site.css` | The home page and its styles. The kit draws every other page |
| `scripts/` | The checks `make docs-check` runs |
| `.hugo-version` | The Hugo version CI builds with |
| `go.mod`, `go.sum` | The commit of the kit, and the Hextra theme |
| `documentation-contract.md` | Who owns which words, and the rules for links, anchors and languages |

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

## Change the look

The header, footer, fonts, colours and icons are the kit's, and change there. To
try a local change to it here, name its folder:

```bash
HUGO_MODULE_REPLACEMENTS="github.com/Depthmark/depthmark.github.io/kit -> $HOME/path/to/kit" make docs-serve
```

Once it is merged, move the pin and commit `go.mod` and `go.sum`:

```bash
cd docs && hugo mod get github.com/Depthmark/depthmark.github.io/kit@main
```

## Edit a Helm chart page

The pages under `content/*/integrations/helm-chart/` document the chart in
[`deploy/helm/repo-settings`](../deploy/helm/repo-settings). A pull request that
adds, renames or removes a value or a template updates `values.md` or
`resources.md` in both languages, and runs `make -C deploy/helm helm-docs`.

## What `make docs-check` enforces

| Check | Fails on |
| --- | --- |
| Hugo build, `--panicOnWarning` | A broken shortcode, front matter or reference |
| `scripts/check-translations.py` | A page without its translation or `translationKey`, a different heading count, or a French page under 75 % of the English word count |
| `scripts/check-links.py` | An internal link or anchor that leads nowhere in the built site |
| `scripts/check-style.py` | An em or en dash in prose, a hype word such as "seamless", or generic filler such as "it is important to note" |
| `scripts/check-fields.py` | A settings reference table that lists a field its file's JSON Schema lacks, misses one it has, or lists one not supported yet |
| `scripts/check-chart-docs.js` | A chart value or template missing from `values.md` or `resources.md` of the Helm chart pages, or listed there and gone from the chart |

The settings examples under `content/*/reference/settings/` must also load:
`TestReferenceExamples_Load` in `internal/config` reads the first YAML block of
every page, in both languages, and fails `make ci` on one the engine refuses.
