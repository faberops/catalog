# VPA and HPA Autoscaling Conflict Resolver

Detects workloads targeted simultaneously by HorizontalPodAutoscaler and mutating VerticalPodAutoscaler on CPU or memory metrics, opening small HITL pull requests to eliminate autoscaling thrash.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-vpa-hpa-conflict-rightsizer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `conflictStrategy` | `vpa-memory-only-or-off` | Resolution strategy when HPA and VPA both target CPU (vpa-memory-only-or-off or vpa-off) |
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from VPA/HPA conflict checks |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/vpa-hpa-conflict-rightsizer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
