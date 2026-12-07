---
title: security.yml
description: "Alertes et correctifs Dependabot, analyse des secrets et protection à la poussée, et signalement privé de vulnérabilités."
translationKey: reference-settings-security
weight: 10
---

`security.yml` active ou désactive les fonctions de sécurité du dépôt.
Chaque champ que vous écrivez est envoyé au point d'accès qui le possède ;
un champ que vous omettez n'est pas géré.

## Exemple {#example}

```yaml
_version: 1
security:
  vulnerability_alerts: true
  automated_security_fixes: true
  secret_scanning: true
  secret_scanning_push_protection: true
  private_vulnerability_reporting: true
```

## Champs {#fields}

| Champ | Type | Valeurs |
| ----- | ---- | ------- |
| `vulnerability_alerts` | booléen | Alertes Dependabot |
| `automated_security_fixes` | booléen | Mises à jour de sécurité Dependabot |
| `secret_scanning` | booléen | |
| `secret_scanning_push_protection` | booléen | |
| `private_vulnerability_reporting` | booléen | |

## Politique de l'organisation {#org-policy}

Avec `security.locked: true` dans [`policy.yml`](../policy/), un dépôt qui
règle l'un de ces champs à `false` est refusé.

## Dérive {#drift}

Un événement `security_and_analysis` lance une [vérification de dérive](../../../concepts/drift/).
