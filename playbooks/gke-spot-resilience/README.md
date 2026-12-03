# GKE Spot Workload Resilience Hardener

Audits workloads scheduled on GKE Spot VMs (cloud.google.com/gke-spot) for missing PodDisruptionBudgets, topologySpreadConstraints, graceful termination windows, and preStop hooks, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-gke-spot-resilience-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,workers` | Comma-separated namespaces containing GKE Spot workloads |
| `terminationGracePeriodSeconds` | `25` | Graceful termination window aligned with GKE Spot 30-second preemption notice |
| `minAvailablePercent` | `50%` | Default PodDisruptionBudget minAvailable for replicated Spot Deployments |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/gke-spot-resilience --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
