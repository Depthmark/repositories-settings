---
title: Run the service
description: "Build the container image, start it with the App's credentials and an API token, and let GitHub reach /webhook."
translationKey: get-started-run-the-service
weight: 2
---

No container image is published yet, so build one from this repository.
You need Docker and the three values from [Register the App](../register-the-app/).

## Build the image {#build-the-image}

```bash
git clone https://github.com/Depthmark/repositories-settings.git
cd repositories-settings
make docker        # builds repo-settings:local
```

## Start it {#start-it}

```bash
export APP_ID="123456"
export PRIVATE_KEY="$(cat /path/to/private-key.pem)"
export WEBHOOK_SECRET="the secret you chose when registering the App"
export API_TOKEN="$(openssl rand -hex 32)"

docker run -d --name repo-settings -p 8080:8080 \
  -e APP_ID -e PRIVATE_KEY -e WEBHOOK_SECRET -e API_TOKEN \
  repo-settings:local

curl -s http://localhost:8080/healthz   # {"status":"ok"}
```

The service stops at start when one of these is missing, rather than run
without authentication: see [Configuration](../../reference/configuration/#required).
`API_TOKEN` is the simplest API credential. For a workflow that calls the
API, prefer `OIDC_AUDIENCE`, which scopes each call to the repository it
runs in: see [API authentication](../../reference/api/#api-authentication).

## Let GitHub reach the webhook {#let-github-reach-the-webhook}

GitHub delivers events to the webhook URL you registered. That URL must
reach `/webhook` on port 8080 of the container: put the service behind your
ingress, or, for a trial, behind a tunnel to `localhost:8080`. A delivery
that does not carry a valid `X-Hub-Signature-256` for `WEBHOOK_SECRET` is
refused.

On Kubernetes, the [Helm chart](../../integrations/helm-chart/networking/#publish-the-webhook)
publishes `/webhook` with an Ingress or an HTTPRoute.

The App's **Advanced** settings page lists each delivery and the answer the
service gave, which is the quickest way to see that the two can talk.

Next: [Manage a repository](../manage-a-repository/).
