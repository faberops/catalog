# RabbitMQ Cluster Operator Quorum and Watermark Hygiene

Audits RabbitmqCluster manifests for missing vm_memory_high_watermark, disk_free_limit floors, and cluster_partition_handling settings, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-rabbitmq-cluster-operator-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `memoryWatermark` | `0.6` | Relative vm_memory_high_watermark.relative ceiling |
| `diskFreeLimit` | `2GB` | Minimum absolute disk_free_limit.absolute floor |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/rabbitmq-cluster-operator-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
