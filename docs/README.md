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
| `static/` | The logo and its dark-theme variant under `images/`, and the favicon set that replaces Hextra's |
| `assets/css/custom.css` | The Depthmark accent colour and the logo's responsive size |
| `scripts/` | The checks `make docs-check` runs |
| `.hugo-version` | The Hugo version CI builds with |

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

## What `make docs-check` enforces

| Check | Fails on |
| --- | --- |
| Hugo build, `--panicOnWarning` | A broken shortcode, front matter or reference |
| `scripts/check-translations.py` | A page without its translation or `translationKey`, a different heading count, or a French page under 75 % of the English word count |
| `scripts/check-links.py` | An internal link or anchor that leads nowhere in the built site |
| `scripts/check-style.py` | An em or en dash in prose, a hype word such as "seamless", or generic filler such as "it is important to note" |

The settings examples under `content/*/reference/settings/` must also pass
`POST /api/validate`. Check a changed one against a local build before you
open the pull request.
