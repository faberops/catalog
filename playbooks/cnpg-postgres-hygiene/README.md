# CloudNativePG Backup and Reliability Hygiene

Audits CloudNativePG Cluster and ScheduledBackup manifests for missing backup schedules, retention policies, monitoring PodMonitor enablement, and safe WAL archiving configuration, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-cnpg-postgres-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `databases,platform` | Comma-separated namespaces running CloudNativePG Clusters |
| `backupSchedule` | `0 0 2 * * *` | Default 6-field cron schedule for CloudNativePG ScheduledBackup |
| `retentionPolicy` | `14d` | Minimum WAL and base-backup retention window |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/cnpg-postgres-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
