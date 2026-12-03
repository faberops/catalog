# k3s and Talos Edge Fleet Workload Hygiene

Audits edge Kubernetes workloads on k3s and Talos Linux nodes for missing memory limits, missing topology spread across edge sites, and missing priorityClassName protection, opening small HITL pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-k3s-talos-edge-fleet-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultEdgeMemoryLimit` | `256Mi` | Default memory limit applied to unbounded edge workloads |
| `edgeNodeLabel` | `node-role.kubernetes.io/edge` | Node label identifying constrained edge fleet nodes |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/k3s-talos-edge-fleet-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
