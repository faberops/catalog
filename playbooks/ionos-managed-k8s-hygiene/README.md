# IONOS Cloud Managed Kubernetes Storage and LB Hygiene

Hardens German and European sovereign IONOS Cloud Managed Kubernetes StorageClasses for WaitForFirstConsumer and expansion, and LoadBalancer Services for Local traffic policy and explicit health probes.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-ionos-managed-k8s-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultReclaimPolicy` | `Retain` | Default reclaimPolicy enforced on IONOS stateful StorageClasses |
| `defaultVolumeBindingMode` | `WaitForFirstConsumer` | Expected volumeBindingMode for zonal IONOS SSD storage |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/ionos-managed-k8s-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
