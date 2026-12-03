# GKE Idle HPA and Over-Provisioned Floor Rightsizer

Audits non-production and low-traffic GKE HorizontalPodAutoscalers with oversized minReplicas floors, opening small HITL GitOps pull requests to lower idle replica floors safely without touching production critical services.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-gke-cost-idle-reaper-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 40 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `staging,dev` | Comma-separated namespaces eligible for idle HPA minReplicas rightsizing |
| `targetMinReplicas` | `2` | Safe default minimum replica floor for non-production replicated services |
| `excludeCriticalAnnotation` | `faberops.dev/skip-cost-reap` | Annotation that opts any HPA or Deployment out of automated floor reductions |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/gke-cost-idle-reaper --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
