# GKE Fleet Config Sync RootSync and RepoSync Fixer

Audits GKE Fleet Config Sync RootSync and RepoSync resources for KNV reconciliation errors, missing sourceFormat unstructured alignment, or stalled sync loops, opening small HITL GitOps pull requests to repair manifest drift.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-gke-fleet-config-sync-fixer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `configSyncNamespace` | `config-management-system` | Namespace hosting GKE Fleet Config Sync RootSync resources |
| `defaultSourceFormat` | `unstructured` | Expected RootSync spec.sourceFormat for modern GitOps repositories |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/gke-fleet-config-sync-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
