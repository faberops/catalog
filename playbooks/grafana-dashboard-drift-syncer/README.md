# Grafana Dashboard GitOps Drift Syncer

Audits Grafana provisioned dashboard ConfigMaps for missing sidecar discovery labels, folder annotations, and immutable revision metadata, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-grafana-dashboard-drift-syncer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `dashboardLabelKey` | `grafana_dashboard` | Label key watched by the Grafana dashboard sidecar |
| `defaultFolderAnnotation` | `grafana_folder` | Annotation key setting the target Grafana folder |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/grafana-dashboard-drift-syncer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
