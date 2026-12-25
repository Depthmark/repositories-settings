---
title: Réseau
description: Publiez /webhook avec un Ingress ou une HTTPRoute pour que GitHub puisse livrer ses événements, et restreignez ce qui atteint les pods et ce qui en sort.
weight: 6
translationKey: helm-chart-networking
---

Une installation par défaut produit un Service `ClusterIP` et rien d'autre. GitHub livre ses événements par Internet : l'App ne fonctionne donc qu'une fois `/webhook` publié, et les pods peuvent joindre n'importe quelle destination tant qu'aucune politique n'est activée.

## Publier le webhook {#publish-the-webhook}

Activez `ingress` ou `httproute`. Par défaut, les deux publient `/webhook` et rien d'autre :

| Chemin | Pourquoi il reste privé par défaut |
| --- | --- |
| `/metrics` | Ouvert sans `app.metricsToken`, il porte les comptes de réconciliations, de violations de politique, de dérive et de limites de débit |
| `/healthz`, `/readyz` | Toujours ouverts |
| `/api/` | Pour les scripts des opérateurs. Publiez-le seulement quand un script hors de la grappe l'appelle, et définissez d'abord `oidc.audience` |

Élargir un chemin à `/` les publie tous sur le nom d'hôte public.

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

Exige les CRD de Gateway API et une Gateway à laquelle s'attacher :

```yaml
httproute:
  enabled: true
  parentRefs:
    - name: public-gateway
      namespace: gateway-system
  hostnames:
    - repo-settings.example.com
```

`httproute.paths` vaut `/webhook` par défaut et ne peut pas être vide : Gateway API lit une règle sans correspondance de chemin comme correspondant à tous les chemins.

### Y pointer l'App {#point-the-app-at-it}

Définissez l'URL du webhook de l'App à `https://repo-settings.example.com/webhook` dans ses paramètres sur GitHub. Les notes de version qu'affiche `helm install` donnent l'URL qui correspond à vos valeurs. Voir [Laisser GitHub joindre le webhook]({{< relref "/get-started/run-the-service#let-github-reach-the-webhook" >}}).

## Restreindre le trafic {#restrict-traffic}

Le chart produit une NetworkPolicy native, une CiliumNetworkPolicy, ou les deux. Les pods ont besoin de trois destinations :

1. L'API REST de GitHub sur TCP 443, `api.github.com` ou votre `config.githubApiUrl`.
2. Les clés de l'émetteur OIDC sur TCP 443 quand `oidc.audience` est défini : `token.actions.githubusercontent.com` pour GitHub Actions.
3. kube-dns sur le port 53, autorisé par `networkPolicy.allowKubeDns`, `true` par défaut.

### NetworkPolicy {#networkpolicy}

Une politique native liste des plages d'adresses IP, pas des noms, et refuse ce qu'elle ne liste pas, dans les deux sens :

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
      - 140.82.112.0/20   # une des plages "api" de https://api.github.com/meta
```

Avec `native.from` vide, rien dans la grappe n'atteint les pods : ni le contrôleur d'Ingress, donc ni les livraisons de GitHub, ni Prometheus. Listez chaque plage sous `api` dans `https://api.github.com/meta`, ainsi que celles de l'émetteur, et revoyez-les quand GitHub les change.

### CiliumNetworkPolicy {#ciliumnetworkpolicy}

Cilium autorise la sortie par nom, ce qui convient aux adresses changeantes de GitHub :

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

La règle DNS qu'ajoute `allowKubeDns` permet à Cilium de voir les résolutions que `fqdns` reconnaît. Avec `fromEndpoints` et `extraIngress` tous deux vides, la politique n'a pas de section d'entrée, et Cilium laisse l'entrée vers les pods sans restriction.
