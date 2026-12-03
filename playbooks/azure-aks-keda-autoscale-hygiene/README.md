# Azure AKS KEDA ScaledObject Guardrails Auditor

Audits KEDA ScaledObject and TriggerAuthentication resources on AKS for missing fallback replica counts, aggressive zero cooldown periods causing thrashing, or missing maxReplicaCount caps, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-azure-aks-keda-autoscale-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,workers` | Comma-separated namespaces scanned for KEDA ScaledObject guardrails |
| `defaultCooldownPeriodSec` | `300` | Minimum cooldownPeriod in seconds to prevent rapid scale-to-zero oscillation |
| `defaultMaxReplicaCount` | `20` | Safe upper maxReplicaCount cap when a ScaledObject leaves it unset |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/azure-aks-keda-autoscale-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
