<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/static/images/logo-dark.svg">
    <img src="docs/static/images/logo.svg" alt="repositories-settings" width="480">
  </picture>
</p>

<p align="center"><strong>GitHub repository settings as code.</strong> Describe a repository in <code>.github/settings/*.yml</code>; a GitHub App comments the planned changes on the pull request and applies them when it merges.</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/Depthmark/repositories-settings?style=flat-square" alt="License"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go"></a>
  <a href="https://depthmark.github.io/repositories-settings/"><img src="https://img.shields.io/badge/docs-English%20%C2%B7%20Fran%C3%A7ais-2ea44f?style=flat-square" alt="Documentation"></a>
</p>

## Quick start

You need Docker, an organization where you can register a GitHub App, and
a public URL that reaches the service.

1. **Register the App.** Copy [`deploy/github-app/manifest.json`](deploy/github-app/manifest.json),
   set `name`, `hook_attributes.url` and `redirect_url`, and register it
   through GitHub's [manifest flow](https://docs.github.com/en/apps/sharing-github-apps/registering-a-github-app-from-a-manifest).
   Keep the App ID, private key and webhook secret it returns.
   [Step by step](https://depthmark.github.io/repositories-settings/get-started/register-the-app/).
2. **Run the service.** No image is published yet, so build one:

   ```bash
   make docker
   docker run -d --name repo-settings -p 8080:8080 \
     -e APP_ID=123456 \
     -e PRIVATE_KEY="$(cat private-key.pem)" \
     -e WEBHOOK_SECRET="the secret you chose" \
     -e API_TOKEN="$(openssl rand -hex 32)" \
     repo-settings:local
   curl -s http://localhost:8080/healthz   # {"status":"ok"}
   ```

   The App's webhook URL must reach `/webhook` on port 8080.
3. **Install the App** on a repository.
4. **Open a pull request** that adds these two files. The App comments the
   planned changes; merge it, and they are applied.

   ```yaml
   # .github/settings/repo.yml
   _version: 1
   repository:
     description: Payments API
     has_wiki: false
     allow_squash_merge: true
     allow_merge_commit: false
     allow_rebase_merge: false
     delete_branch_on_merge: true
   topics: [payments, api]
   ```

   ```yaml
   # .github/settings/branches.yml
   _version: 1
   branches:
     - pattern: main
       required_pull_request_reviews:
         required_approving_review_count: 1
         dismiss_stale_reviews: true
       required_linear_history: true
   ```

`branches.yml` owns the whole protection of each branch it lists: a setting
you leave out of a listed branch is turned off, and the comment shows it.
[Settings files](https://depthmark.github.io/repositories-settings/reference/settings/)
documents all 15 files.

## What it does

- **Reviewed in a pull request.** A dry run comments the exact changes; the
  merge applies them. `@repo-settings apply` re-applies the default branch.
- **Only what you declare.** A setting you never mention stays as it is. A
  list you declare, such as teams, rulesets or webhooks, is authoritative.
- **Organization defaults and policy.** An admin repository layers defaults
  under every repository and refuses a configuration its policy forbids.
- **Drift reported, never reverted.** A change made outside the App is
  logged and counted within a minute; correcting it stays a merge.
- **Strict YAML, English and French.** Every rule a settings file breaks, from
  a misspelt key to two entries with the same key, is reported at once with its
  line, its field and a stable code, in the language the deployment picks.

## Documentation

The full documentation is at
**[depthmark.github.io/repositories-settings](https://depthmark.github.io/repositories-settings/)**,
in English and [French](https://depthmark.github.io/repositories-settings/fr/):

| Section | Covers |
| --- | --- |
| [Get Started](https://depthmark.github.io/repositories-settings/get-started/) | Register the App, run the service, manage a first repository |
| [Concepts](https://depthmark.github.io/repositories-settings/concepts/) | Architecture, what is managed, org layering and policy, settings drift |
| [Operations](https://depthmark.github.io/repositories-settings/operations/) | Disabling resources, monitoring, migrating an existing deployment |
| [Reference](https://depthmark.github.io/repositories-settings/reference/) | Settings files, configuration, HTTP API, PR commands, App permissions, metrics |

## Development

Use Go 1.26.7 or newer. `make ci` also needs `golangci-lint`; tests use
local HTTP listeners. A development shell must permit loopback sockets.

```bash
make ci            # vet + fmt-check + lint + race tests + build
make test-race     # race-detector test run
make coverage      # coverage profile
make docker        # build container image locally
make docs-serve    # preview the site at http://localhost:1313/repositories-settings/
make docs-check    # build the site, then check French parity, links and writing rules
```

[`docs/README.md`](docs/README.md) explains how the site is built and how to
edit it.

## License

[MIT](LICENSE)
