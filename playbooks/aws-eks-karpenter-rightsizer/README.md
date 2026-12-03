# AWS EKS Karpenter NodePool Rightsizer

Audits Karpenter v1 NodePools and EC2NodeClasses for disabled consolidation, missing disruption budgets, uncapped CPU limits, or legacy instance family drift, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-aws-eks-karpenter-rightsizer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `consolidationPolicy` | `WhenEmptyOrUnderutilized` | Target Karpenter disruption consolidationPolicy |
| `consolidateAfter` | `5m` | Cooldown duration before Karpenter consolidates underutilized nodes |
| `maxDisruptionBudgetNodes` | `10%` | Default Karpenter disruption budget cap for safe voluntary evictions |
| `cpuLimit` | `200` | Default cluster-safe NodePool CPU limit ceiling when unset |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/aws-eks-karpenter-rightsizer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
