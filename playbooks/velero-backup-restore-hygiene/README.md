# Velero Backup Schedule and Storage Location Hygiene

Audits Velero Schedule, Backup, and BackupStorageLocation manifests for paused schedules, missing TTL retention windows, and disabled CSI snapshot flags, opening small HITL pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-velero-backup-restore-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultBackupTtl` | `720h0m0s` | Default Velero backup retention TTL (30 days) |
| `veleroNamespace` | `velero` | Namespace hosting Velero Schedules and BackupStorageLocations |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/velero-backup-restore-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
