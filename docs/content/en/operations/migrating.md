---
title: Migrate an existing deployment
description: "The five steps that move a deployment of the TypeScript service, or an earlier one of this service, onto the current contract."
translationKey: operations-migrating
weight: 3
---

1. Build with Go 1.26.7 or newer and the digest-pinned images in
   `Dockerfile`. Set `APP_ID`, a valid App private key, and
   `WEBHOOK_SECRET`; leave `ALLOW_UNAUTHENTICATED` unset.
2. Choose the API credential for operator scripts. For OIDC, set
   `OIDC_AUDIENCE` and have callers request their token for that
   audience with `id-token: write`. Retain `API_TOKEN` only for clients
   that still require a static operator credential.
3. Remove any repo-settings workflow from managed repositories: the App
   dry-runs pull requests and applies merges. Update API scripts to
   handle validation HTTP `422`, authorization HTTP `401`/`403`, and
   failure fields in HTTP `200` reconcile reports.
4. If org policy is required, set a valid `ORG_ADMIN_REPO`, install the
   App there, and confirm it contains the intended `policy.yml` and
   defaults. Allow five minutes for cached admin changes to expire;
   leaving the variable unset intentionally disables org enforcement.
5. Run the [staging verification cases](https://github.com/Depthmark/repositories-settings/blob/16d76e3/docs/adr/0001-reconciliation-boundaries.md#staging-verification)
   in a disposable repository before enabling production mutation.
   Keep one active process for overlapping repository ownership until
   deployment-level coordination is provided.

[Configuration](../../reference/configuration/) lists every variable these
steps name.
