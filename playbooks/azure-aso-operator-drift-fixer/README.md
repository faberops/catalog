# Azure Service Operator v2 Drift and Reconcile Policy Fixer

Audits Azure Service Operator v2 FlexibleServer and StorageAccount resources for Ready=False drift, missing reconcile-policy detach-on-delete annotations, or insecure public blob access, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-azure-aso-operator-drift-fixer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `platform,apps` | Comma-separated namespaces containing ASO v2 managed Azure resources |
| `statefulReconcilePolicy` | `detach-on-delete` | Required serviceoperator.azure.com/reconcile-policy annotation on production databases and storage |
| `minimumTlsVersion` | `TLS1_2` | Minimum TLS version enforced on ASO StorageAccount manifests |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/azure-aso-operator-drift-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
