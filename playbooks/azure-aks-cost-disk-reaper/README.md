# Azure AKS Managed Disk and Idle LoadBalancer Cost Reaper

Audits AKS StorageClasses and non-production namespaces for oversized Premium_LRS disk templates eligible for PremiumV2_LRS or StandardSSD_LRS rightsizing, missing allowVolumeExpansion, and unused public LoadBalancer Services, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-azure-aks-cost-disk-reaper-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `staging,dev` | Comma-separated non-production namespaces eligible for Azure disk and LoadBalancer rightsizing |
| `nonProdStorageSku` | `StandardSSD_LRS` | Cost-effective Azure Disk CSI skuName recommended for non-production StorageClasses |
| `optOutAnnotation` | `faberops.dev/skip-cost-reap` | Annotation opting any StorageClass, PVC, or Service out of automated cost optimization |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/azure-aks-cost-disk-reaper --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
