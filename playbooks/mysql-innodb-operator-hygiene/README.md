# Percona MySQL InnoDB Operator Cluster Hygiene

Audits PerconaXtraDBCluster manifests for allowUnsafeConfigurations enabled, missing scheduled backups, and missing InnoDB buffer pool memory bounds, opening small HITL pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-mysql-innodb-operator-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `minPxcSize` | `3` | Minimum odd Galera/PXC node count for production MySQL clusters |
| `backupRetentionCount` | `7` | Minimum scheduled backup copies retained |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/mysql-innodb-operator-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
