# Alibaba Cloud ACK ECI Virtual Node Spec Rightsizer

Audits Elastic Container Instance (ECI) virtual-kubelet pod specs on ACK for unaligned CPU-to-memory billing tiers, missing k8s.aliyun.com/eci-use-specs annotations, and missing Spot fallback limits, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-alibaba-ack-eci-virtual-node-rightsizer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,batch` | Comma-separated namespaces running ECI virtual-kubelet burst workloads |
| `defaultEciSpec` | `ecs.c7.large,ecs.g7.large` | Comma-separated ECI instance families for k8s.aliyun.com/eci-use-specs fallback |
| `enableImageCache` | `true` | Enable k8s.aliyun.com/eci-image-cache auto annotation for faster ECI cold starts |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/alibaba-ack-eci-virtual-node-rightsizer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
