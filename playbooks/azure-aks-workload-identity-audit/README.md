# Azure AKS Workload Identity Federation Auditor

Audits Azure Kubernetes Service ServiceAccounts and workloads still using deprecated AAD Pod Identity labels or missing azure.workload.identity/client-id annotations, opening small HITL GitOps pull requests to enforce Microsoft Entra Workload Identity.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-azure-aks-workload-identity-audit-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,payments` | Comma-separated namespaces scanned for Azure Workload Identity compliance |
| `entraTenantId` | `00000000-0000-0000-0000-000000000001` | Default Microsoft Entra ID tenant ID annotated on ServiceAccounts when explicit tenant binding is used |
| `defaultClientId` | `11111111-1111-1111-1111-111111111111` | Fallback User-Assigned Managed Identity client ID placeholder replaced per workload |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/azure-aks-workload-identity-audit --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
