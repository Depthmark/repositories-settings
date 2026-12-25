---
title: Versioning
description: How to pin the chart, what its version and its appVersion mean, and how a release is produced.
weight: 9
translationKey: helm-chart-versioning
---

## Choose a reference {#choose-a-reference}

| Reference | Example | Use when |
| --- | --- | --- |
| Chart version | `--version 0.1.1` | By default. You review each upgrade. |
| Chart digest | `oci://ghcr.io/depthmark/charts/repo-settings@sha256:...` | A policy engine verifies the chart artifact, or you need a reference nobody can move. |
| No version | none | Never. Helm installs the newest chart, so what runs depends on the day you ran the command. |

The chart deploys a GitHub App that changes repository settings across an organization. Pin it like any other privileged dependency, in your values and in the CD tool that applies them.

While the major version is `0`, a breaking change raises the minor version. Read the [changelog](https://github.com/Depthmark/repositories-settings/blob/main/CHANGELOG.md) for every version you cross, not only the one you land on. It covers the service and the chart. The chart's own changes up to 0.1.0 are in its [former changelog](https://github.com/Depthmark/repositories-settings-helm/blob/main/charts/repo-settings/CHANGELOG.md).

## Chart version and app version {#chart-version-and-app-version}

The chart and the service are released together, at one version.

| Field of `Chart.yaml` | Meaning |
| --- | --- |
| `version` | The release of the chart. A change to the service or to the chart raises it. |
| `appVersion` | The release of repositories-settings the chart was tested with, always equal to `version`, and the default for `image.tag`. |

Pin both with `--version`. To run another image than the chart's, set `image.digest`, and read the [changelog](https://github.com/Depthmark/repositories-settings/blob/main/CHANGELOG.md) first.

## How a release is produced {#how-a-release-is-produced}

1. Pull requests are squash merged into `main` with a conventional commit title, such as `feat:` or `fix:`.
2. Release Please keeps a release pull request open with the changelog and the next version of the service and the chart.
3. Merging it creates the tag `vX.Y.Z` and a draft GitHub release.
4. The release workflow pushes the image, then the chart to `ghcr.io/depthmark/charts/repo-settings`. It signs each with cosign, keyless, through the GitHub Actions identity of the release.
5. The workflow attaches the chart to the GitHub release and publishes it. A published release therefore has its image and its chart.

## Check the source of a chart {#check-the-source-of-a-chart}

Two names in the signature's certificate say where a chart comes from:

| Name | Value |
| --- | --- |
| Signing identity | `https://github.com/Depthmark/reusable-workflows/.github/workflows/helm-package-push.yml@<commit>`, for every version |
| Source repository | `Depthmark/repositories-settings`. For 0.1.0 and earlier, `Depthmark/repositories-settings-helm`, where the chart used to live. |

A policy that checks the source repository refuses newer charts until it accepts `Depthmark/repositories-settings`.
