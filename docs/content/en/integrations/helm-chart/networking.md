---
title: Networking
description: Publish /webhook with an Ingress or an HTTPRoute so GitHub can deliver events, and restrict what reaches and leaves the pods.
weight: 6
translationKey: helm-chart-networking
---

A default install renders a `ClusterIP` Service and nothing else. GitHub delivers events over the internet, so the App works only once you publish `/webhook`, and the pods can reach any destination until you enable a policy.

## Publish the webhook {#publish-the-webhook}

Enable one of `ingress` and `httproute`. Both publish `/webhook` and nothing else by default:

| Path | Why it stays private by default |
| --- | --- |
| `/metrics` | Open unless `app.metricsToken` is set, and it carries reconcile, policy-violation, drift and rate-limit counts |
| `/healthz`, `/readyz` | Always open |
| `/api/` | For operator scripts. Publish it only when a script outside the cluster calls it, and set `oidc.audience` first |

Widening a path to `/` publishes all of them on the public hostname.

### Ingress {#ingress}

```yaml
ingress:
  enabled: true
  className: nginx
  hosts:
    - host: repo-settings.example.com
      paths:
        - path: /webhook
          pathType: Prefix
  tls:
    - secretName: repo-settings-tls
      hosts:
        - repo-settings.example.com
```

### HTTPRoute {#httproute}

Needs the Gateway API CRDs and a Gateway to attach to:

```yaml
httproute:
  enabled: true
  parentRefs:
    - name: public-gateway
      namespace: gateway-system
  hostnames:
    - repo-settings.example.com
```

`httproute.paths` defaults to `/webhook` and may not be empty: Gateway API reads a rule with no path match as matching every path.

### Point the App at it {#point-the-app-at-it}

Set the App's webhook URL to `https://repo-settings.example.com/webhook` in its settings on GitHub. The release notes that `helm install` prints give the URL for your values. See [Let GitHub reach the webhook]({{< relref "/get-started/run-the-service#let-github-reach-the-webhook" >}}).

## Restrict traffic {#restrict-traffic}

The chart renders a native NetworkPolicy, a CiliumNetworkPolicy, or both. The pods need three destinations:

1. The GitHub REST API on TCP 443, `api.github.com` or your `config.githubApiUrl`.
2. The OIDC issuer's keys on TCP 443 when `oidc.audience` is set: `token.actions.githubusercontent.com` for GitHub Actions.
3. kube-dns on port 53, allowed by `networkPolicy.allowKubeDns`, `true` by default.

### NetworkPolicy {#networkpolicy}

A native policy lists IP ranges, not names, and denies what it does not list, in both directions:

```yaml
networkPolicy:
  native:
    enabled: true
    from:
      - namespaceSelector:
          matchLabels:
            kubernetes.io/metadata.name: ingress-nginx
      - namespaceSelector:
          matchLabels:
            kubernetes.io/metadata.name: monitoring
    cidrs:
      - 140.82.112.0/20   # one of the "api" ranges in https://api.github.com/meta
```

With `native.from` empty, nothing in the cluster reaches the pods: not the Ingress controller, so not GitHub's deliveries, and not Prometheus. List every range under `api` in `https://api.github.com/meta`, and the issuer's, and review them when GitHub changes them.

### CiliumNetworkPolicy {#ciliumnetworkpolicy}

Cilium allows egress by name, which fits GitHub's changing addresses:

```yaml
networkPolicy:
  cilium:
    enabled: true
    fromEndpoints:
      - matchLabels:
          io.kubernetes.pod.namespace: ingress-nginx
    fqdns:
      - matchName: api.github.com
      - matchName: token.actions.githubusercontent.com
```

The DNS rule that `allowKubeDns` adds lets Cilium see the lookups that `fqdns` matches. With `fromEndpoints` and `extraIngress` both empty, the policy has no ingress section, and Cilium leaves ingress to the pods unrestricted.
