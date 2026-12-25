---
title: Rendered resources
description: Every Kubernetes object the chart renders, the value that gates it, and the API group it needs.
weight: 5
translationKey: helm-chart-resources
---

This page maps each template of the chart to the object it renders. It is checked against the chart's `templates/` directory on every pull request, so every template is listed here.

Render the set for your values file before you apply it:

```bash
helm template repo-settings oci://ghcr.io/depthmark/charts/repo-settings \
  --version "$CHART_VERSION" --values values.yaml
```

A default install renders a Deployment, a Service, a ConfigMap, a Secret, a ServiceAccount and a PodDisruptionBudget.

<!-- resources:begin -->

## Always rendered {#always-rendered}

| Template | Kind | API | Notes |
| --- | --- | --- | --- |
| `deployment.yaml` | Deployment | `apps/v1` | The service. Its pod template carries the ConfigMap's checksum, so a settings change rolls it. |
| `service.yaml` | Service | `v1` | Exposes `service.port`, which forwards to the container's `service.targetPort`. |
| `configmap.yaml` | ConfigMap | `v1` | The service's settings, as environment variables. Named `<release>-config`. |

## Rendered by a value {#rendered-by-a-value}

| Template | Kind | API | Rendered when |
| --- | --- | --- | --- |
| `secret.yaml` | Secret | `v1` | `app.existingSecret` is empty. Holds the credentials set under `app`. |
| `serviceaccount.yaml` | ServiceAccount | `v1` | `serviceAccount.create`, `true` by default. |
| `poddisruptionbudget.yaml` | PodDisruptionBudget | `policy/v1` | `pdb.enabled`, `true` by default. |
| `hpa.yaml` | HorizontalPodAutoscaler | `autoscaling/v2` | `autoscaling.enabled`. |
| `ingress.yaml` | Ingress | `networking.k8s.io/v1` | `ingress.enabled`. |
| `httproute.yaml` | HTTPRoute | `gateway.networking.k8s.io/v1` | `httproute.enabled`. Needs the Gateway API CRDs. |
| `networkpolicy.yaml` | NetworkPolicy | `networking.k8s.io/v1` | `networkPolicy.native.enabled`. |
| `ciliumnetworkpolicy.yaml` | CiliumNetworkPolicy | `cilium.io/v2` | `networkPolicy.cilium.enabled`. Needs Cilium. |
| `servicemonitor.yaml` | ServiceMonitor | `monitoring.coreos.com/v1` | `serviceMonitor.enabled`. Needs the Prometheus Operator CRDs. |
| `podmonitor.yaml` | PodMonitor | `monitoring.coreos.com/v1` | `podMonitor.enabled`. Needs the Prometheus Operator CRDs. |

## Test pods {#test-pods}

`helm test` creates these pods, and Helm deletes each one when it passes. `helm install` does not render them.

| Template | Pod | Checks | Rendered when |
| --- | --- | --- | --- |
| `tests/test-connection.yaml` | `<release>-test-health` | `/healthz` answers without an HTTP error | Always |
| `tests/test-readiness.yaml` | `<release>-test-ready` | `/readyz` answers without an HTTP error | Always |
| `tests/test-metrics.yaml` | `<release>-test-metrics` | `/metrics` answers without an HTTP error. When the pods require a token, it accepts the token and refuses a request without it | `serviceMonitor.enabled` or `podMonitor.enabled` |

<!-- resources:end -->

Object names use the release's full name: `repo-settings` for a release named `repo-settings`, and `<release>-repo-settings` for any other name. `fullnameOverride` replaces it.
