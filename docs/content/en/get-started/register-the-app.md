---
title: Register the App
description: "Create the GitHub App repositories-settings runs as, from the manifest or by hand, and keep its ID, private key and webhook secret."
translationKey: get-started-register-the-app
weight: 1
---

repositories-settings runs as a GitHub App that each organization registers for itself.
[`deploy/github-app/manifest.json`](https://github.com/Depthmark/repositories-settings/blob/main/deploy/github-app/manifest.json)
holds every permission and event the service needs, and
[GitHub App](../../reference/github-app/) explains each one.

## Register from the manifest {#register-from-the-manifest}

Copy [`deploy/github-app/manifest.json`](https://github.com/Depthmark/repositories-settings/blob/main/deploy/github-app/manifest.json) and change:

| Field                 | Set it to                                               |
| --------------------- | ------------------------------------------------------- |
| `name`                | A name no other GitHub App uses, such as `acme-repo-settings` |
| `hook_attributes.url` | The service's public `/webhook` URL                     |
| `redirect_url`        | A page you control, which receives GitHub's one-time `code` |
| `url`, `description`  | Optional: your own link and wording                     |

Then register it through GitHub's
[manifest flow](https://docs.github.com/en/apps/sharing-github-apps/registering-a-github-app-from-a-manifest):

1. From a browser, POST the JSON as the `manifest` form field, with a
   random `state`, to `https://github.com/organizations/<org>/settings/apps/new`.
2. After you confirm, GitHub redirects to `redirect_url` with `code` and
   `state`. Check that `state` is the one you sent.
3. Within one hour, exchange the code:
   `curl -X POST -H "Accept: application/vnd.github+json" https://api.github.com/app-manifests/<code>/conversions`.
   The answer holds the App's `id`, `pem` and `webhook_secret`: store them
   as `APP_ID`, `PRIVATE_KEY` and `WEBHOOK_SECRET`.

This service has no manifest callback route, so `redirect_url` must be a
page you control. Pointing it at GitHub's settings page does not perform
the exchange. A test keeps the file in step with the
[permission table](../../reference/github-app/#permissions) and with the
events the service handles.

## Register by hand {#register-by-hand}

Register the App manually for a deployment that has no separate manifest
registration service:

1. In the owning organization's **Settings > Developer settings > GitHub
   Apps**, create an App. Set its webhook URL to
   `https://repo-settings.example.com/webhook` and choose a webhook secret.
   Set the permissions and event subscriptions in
   [`deploy/github-app/manifest.json`](https://github.com/Depthmark/repositories-settings/blob/main/deploy/github-app/manifest.json),
   explained in [GitHub App](../../reference/github-app/). See
   [GitHub's registration instructions](https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app).
2. Record the App ID and generate a private key on the App's settings
   page. Store the downloaded PEM in the deployment's secret store. See
   [GitHub's private-key instructions](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/managing-private-keys-for-github-apps).
3. Configure `APP_ID`, `PRIVATE_KEY_PATH` or `PRIVATE_KEY`, and
   `WEBHOOK_SECRET` on the service, plus an API credential as described in
   [API authentication](../../reference/api/#api-authentication). Install
   the App on the target repositories and the configured admin repository.

## Where the secrets land {#where-the-secrets-land}

After the manifest exchange GitHub returns the App ID, PEM, and webhook
secret. Wire them in through the variables in
[Configuration](../../reference/configuration/):

| From manifest exchange | Env var                                            |
| ---------------------- | -------------------------------------------------- |
| `id`                   | `APP_ID`                                           |
| `pem`                  | `PRIVATE_KEY` inline, or written to `PRIVATE_KEY_PATH` |
| `webhook_secret`       | `WEBHOOK_SECRET`                                   |

Next: [Run the service](../run-the-service/).
