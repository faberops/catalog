# Azure AKS Spot Node Pool Resilience Hardener

Audits workloads scheduled on AKS Spot VM node pools for missing 30-second eviction termination grace periods, missing PodDisruptionBudgets, and missing soft preferredDuringScheduling affinity fallback, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-azure-aks-spot-nodepool-resilience-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,workers` | Comma-separated namespaces running AKS Spot workloads |
| `spotTerminationGraceSec` | `30` | Termination grace period aligned with the Azure Spot 30-second eviction notice |
| `enforceZoneSpread` | `true` | Add topologySpreadConstraints across topology.kubernetes.io/zone for Spot Deployments |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/azure-aks-spot-nodepool-resilience --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
