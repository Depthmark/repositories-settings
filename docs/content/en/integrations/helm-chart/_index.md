---
title: Helm chart
description: Deploy repositories-settings on Kubernetes with the repo-settings Helm chart, published as a signed OCI package.
weight: 1
translationKey: helm-chart
---

The `repo-settings` chart packages repositories-settings for Kubernetes. It renders a Deployment, a Service, a ConfigMap holding the service's settings and, unless you bring your own, a Secret holding the App's credentials.

The chart refuses to render a configuration the service would refuse at startup. A missing webhook secret, an `/api` route with no credential, or an unknown language fails `helm install` with a message naming the value, instead of leaving a pod in a crash loop.

Each release of the service publishes the chart at the same version, at `oci://ghcr.io/depthmark/charts/repo-settings`, signed with cosign.

{{< cards >}}
{{< card link="quickstart" title="Quickstart" icon="play" subtitle="A running release from an empty namespace" >}}
{{< card link="installation" title="Installation" icon="download" subtitle="OCI or source, an existing Secret, the private key as a file, digest pinning" >}}
{{< card link="configuration" title="Configuration" icon="cog" subtitle="API credentials, the bot's language, org defaults and disabled resources" >}}
{{< card link="values" title="Values reference" icon="adjustments" subtitle="Every chart value, with its default and its effect" >}}
{{< card link="resources" title="Rendered resources" icon="cube" subtitle="What each template renders and the value that gates it" >}}
{{< card link="networking" title="Networking" icon="globe-alt" subtitle="Publish the webhook with Ingress or HTTPRoute, and restrict traffic" >}}
{{< card link="monitoring" title="Monitoring" icon="chart-bar" subtitle="Probes, the metrics token, ServiceMonitor and PodMonitor, helm test" >}}
{{< card link="upgrade" title="Upgrade" icon="arrow-circle-up" subtitle="Roll a new version, rotate the webhook secret, roll back" >}}
{{< card link="versioning" title="Versioning" icon="tag" subtitle="Chart version and app version, and how releases are produced" >}}
{{< /cards >}}

## Where this documentation ends {#where-this-documentation-ends}

This section documents the chart: its values, the Kubernetes objects it renders, and how to upgrade and pin it.

What the service does with the settings the chart writes lives in the rest of this site. Every environment variable is described in [Configuration]({{< relref "/reference/configuration" >}}), the App's permissions and events in [GitHub App]({{< relref "/reference/github-app" >}}), and the `/api` routes in [HTTP API]({{< relref "/reference/api" >}}).
