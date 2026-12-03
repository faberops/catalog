# Kubecost and OpenCost Idle Spend Rightsizer

Identifies over-provisioned non-production Kubernetes Deployments with excessive CPU and memory requests relative to observed utilization and opens small, headroom-safe HITL FinOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-kubecost-opencost-waste-rightsizer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetEnvironments` | `staging,dev,qa` | Non-production namespace prefixes eligible for automated rightsizing |
| `headroomMultiplier` | `1.35` | Safety headroom multiplier applied above observed p95 usage |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/kubecost-opencost-waste-rightsizer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
