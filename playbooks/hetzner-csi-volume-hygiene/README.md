# Hetzner CSI Volume Sizing and ReclaimPolicy Hygiene

Audits Hetzner Cloud CSI (csi.hetzner.cloud) StorageClasses and PersistentVolumeClaims for missing WaitForFirstConsumer binding, missing allowVolumeExpansion, sub-10Gi Hetzner minimum sizing drift, and unsafe Delete reclaim policies on databases, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-hetzner-csi-volume-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultReclaimPolicy` | `Retain` | Required reclaimPolicy on production Hetzner CSI database StorageClasses |
| `minVolumeSizeGi` | `10` | Minimum Hetzner Cloud volume allocation size in GiB |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/hetzner-csi-volume-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
