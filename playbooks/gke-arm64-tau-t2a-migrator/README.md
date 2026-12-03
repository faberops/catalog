# GKE Arm64 Tau T2A and C4A Multi-Arch Migrator

Audits stateless GKE Deployments running multi-arch container images on x86_64 pools and opens small HITL GitOps pull requests adding kubernetes.io/arch arm64 nodeSelector and C4A/T2A tolerations for price-performance savings.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-gke-arm64-tau-t2a-migrator-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,staging` | Comma-separated namespaces scanned for Arm64-eligible multi-arch Deployments |
| `arm64ComputeClass` | `Balanced` | Optional GKE Autopilot ComputeClass paired with kubernetes.io/arch arm64 |
| `requireMultiArchAnnotation` | `faberops.dev/multiarch-verified` | Annotation confirming the container image manifest list includes linux/arm64 |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/gke-arm64-tau-t2a-migrator --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
