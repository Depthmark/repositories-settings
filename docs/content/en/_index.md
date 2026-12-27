---
title: repositories-settings
description: "GitHub repository settings as code. Every change is reviewed in a pull request and applied on merge."
translationKey: home
---

# GitHub repository settings, reviewed like code

Describe a repository in `.github/settings/*.yml`. The App posts the planned changes on the pull request and applies them when it merges.

[Get started](get-started/) [View on GitHub](https://github.com/Depthmark/repositories-settings)

- **[Reviewed in a pull request.](get-started/manage-a-repository/)** A dry run comments the exact changes on the pull request. Nothing reaches GitHub until the merge.
- **[Only what you declare.](concepts/what-is-managed/)** A setting you never mention stays as it is. A list you declare is authoritative.
- **[Organization defaults and policy.](concepts/org-layering-and-policy/)** An admin repository layers defaults under every repository and refuses what its policy forbids.
- **[Drift reported, never reverted.](concepts/drift/)** A change made outside the App is logged and counted within a minute. Correcting it stays a merge.
- **[Strict YAML.](reference/settings/)** A misspelt key or a boolean written as yes is an error naming the field and its line.
- **[English and French.](reference/api/#errors-and-languages)** The pull request comment and every API error speak the language the deployment or the caller picks.
