# ClickHouse Altinity Operator Memory and Shard Hygiene

Audits ClickHouseInstallation manifests for unbounded query max_memory_usage, missing PodDisruptionBudgets, and unpinned image tags, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-clickhouse-operator-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultMaxMemoryUsage` | `4000000000` | Default per-query max_memory_usage byte cap for ClickHouse default profile |
| `minReplicasPerShard` | `2` | Minimum replicas per shard for HA ClickHouse clusters |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/clickhouse-operator-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
