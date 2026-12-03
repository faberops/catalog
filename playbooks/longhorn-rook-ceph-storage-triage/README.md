# Longhorn and Rook-Ceph Distributed Storage Health Triage

Read-only storage reliability triage that inspects Rook-Ceph CephCluster health, Longhorn volume robustness, and stuck PersistentVolumeClaims, posting an actionable storage brief.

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
| `cephNamespace` | `rook-ceph` | Namespace hosting Rook-Ceph CephCluster resources |
| `longhornNamespace` | `longhorn-system` | Namespace hosting Longhorn Volume resources |

## Install

```bash
faberctl catalog install playbooks/longhorn-rook-ceph-storage-triage --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
