# NATS JetStream Cluster RAFT and Memory Hygiene

Audits NATS JetStream StatefulSet and ConfigMap manifests for missing max_mem/max_file JetStream limits and missing PodDisruptionBudgets, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-nats-jetstream-cluster-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultMaxMem` | `1Gi` | Default JetStream max_mem cap |
| `defaultMaxFile` | `20Gi` | Default JetStream max_file storage cap |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/nats-jetstream-cluster-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
