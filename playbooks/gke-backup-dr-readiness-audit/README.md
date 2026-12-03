# Backup for GKE Disaster Recovery Readiness Auditor

Read-only audit verifying Backup for GKE BackupPlan coverage across stateful namespaces, VolumeSnapshot freshness, backup retention locks, and restore readiness ahead of DR drills.

## Safety Contract

- **Default trust**: `Observe` (ceiling `Auto`)
- **Rollback strategy**: `read-only`
- **Limits**: `maxSteps: 20`, `maxCostUsd: 0.08`, `timeout: 4m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `post-brief` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `criticalNamespaces` | `apps,payments,databases` | Comma-separated stateful namespaces expected to have active Backup for GKE BackupPlans |
| `maxSnapshotAgeHours` | `24` | Maximum allowed age in hours since the last successful VolumeSnapshot or backup |

## Install

```bash
faberctl catalog install playbooks/gke-backup-dr-readiness-audit --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
