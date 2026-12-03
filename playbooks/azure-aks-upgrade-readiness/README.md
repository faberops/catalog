# Azure AKS Minor Upgrade and Node Image Readiness Auditor

Read-only audit ahead of Azure Kubernetes Service minor upgrades and node image upgrades flagging zero-disruption PodDisruptionBudgets, NotReady nodes, kube-system add-on degradation, and blocking admission webhooks.

## Safety Contract

- **Default trust**: `Observe` (ceiling `Auto`)
- **Rollback strategy**: `read-only`
- **Limits**: `maxSteps: 20`, `maxCostUsd: 0.08`, `timeout: 4m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `post-brief` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetKubernetesVersion` | `1.31` | Planned AKS target Kubernetes minor version for pre-upgrade validation |
| `checkWebhookFailurePolicies` | `true` | Flag ValidatingWebhookConfigurations with FailurePolicy Fail that can block AKS system drains |

## Install

```bash
faberctl catalog install playbooks/azure-aks-upgrade-readiness --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
