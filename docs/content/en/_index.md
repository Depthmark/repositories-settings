---
title: repositories-settings
layout: hextra-home
description: "GitHub repository settings as code. Every change is reviewed in a pull request and applied on merge."
translationKey: home
---

{{< hextra/hero-headline >}}
  GitHub repository settings,&nbsp;<br class="hx:sm:block hx:hidden" />reviewed like code
{{< /hextra/hero-headline >}}

<div class="hx:mt-6 hx:mb-6">
{{< hextra/hero-subtitle >}}
  Describe a repository in `.github/settings/*.yml`. The App posts the planned changes on the pull request and applies them when it merges.
{{< /hextra/hero-subtitle >}}
</div>

<div class="hx:mb-12">
{{< hextra/hero-button text="Get started" link="get-started/" >}}
{{< hextra/hero-button text="View on GitHub" link="https://github.com/Depthmark/repositories-settings" style="background: transparent; color: inherit; border: 1px solid currentColor;" >}}
</div>

{{< hextra/feature-grid >}}
  {{< hextra/feature-card title="Reviewed in a pull request" subtitle="A dry run comments the exact changes on the pull request. Nothing reaches GitHub until the merge." link="get-started/manage-a-repository/" >}}
  {{< hextra/feature-card title="Only what you declare" subtitle="A setting you never mention stays as it is. A list you declare is authoritative." link="concepts/what-is-managed/" >}}
  {{< hextra/feature-card title="Organization defaults and policy" subtitle="An admin repository layers defaults under every repository and refuses what its policy forbids." link="concepts/org-layering-and-policy/" >}}
  {{< hextra/feature-card title="Drift reported, never reverted" subtitle="A change made outside the App is logged and counted within a minute. Correcting it stays a merge." link="concepts/drift/" >}}
  {{< hextra/feature-card title="Strict YAML" subtitle="A misspelt key or a boolean written as yes is an error naming the field and its line." link="reference/settings/" >}}
  {{< hextra/feature-card title="English and French" subtitle="The pull request comment and every API error speak the language the deployment or the caller picks." link="reference/api/#errors-and-languages" >}}
{{< /hextra/feature-grid >}}
