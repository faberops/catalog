# GKE Autopilot Resource and ComputeClass Rightsizer

Audits GKE Autopilot and Standard workloads for suboptimal CPU-to-memory ratios, oversized requests, missing ComputeClass selectors, and ephemeral-storage pressure, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-gke-autopilot-rightsizer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,payments` | Comma-separated namespaces to scan for Autopilot resource rightsizing |
| `defaultComputeClass` | `Balanced` | Default GKE Autopilot compute class (Balanced, Scale-Out, Performance, or Autopilot-Spot) |
| `memoryHeadroomPercent` | `25` | Minimum headroom added above peak observed container working-set memory |
| `minCpuMillicores` | `250` | Floor CPU request aligned with GKE Autopilot billing minimums |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/gke-autopilot-rightsizer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
