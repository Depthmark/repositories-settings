---
title: Get Started
description: "Three steps from nothing to a repository whose settings are applied from a pull request."
translationKey: get-started
weight: 1
---

Three steps from nothing to a repository whose settings are applied from a pull request.

1. [Register the App](register-the-app/): create the GitHub App from the manifest, and keep its ID, private key and webhook secret.
2. [Run the service](run-the-service/): build the image, start it with four variables, and let GitHub reach `/webhook`.
3. [Manage a repository](manage-a-repository/): install the App, open a pull request that adds `.github/settings/*.yml`, and merge it.

Then lock it down: [Hardened profiles](hardened-profiles/) gives copy-ready settings for a trunk-based or a git flow repository, with the reason behind each one.

Moving from an existing deployment instead? See [Migrate an existing deployment](../operations/migrating/).
