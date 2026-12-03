# Civo k3s Edge Ingress and Lean Resource Guardrails Auditor

Audits Civo k3s edge clusters for workloads missing CPU/memory bounds that risk starving compact edge nodes, plus Traefik/Cilium Ingress TLS redirect and securityContext hardening, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-civo-k3s-edge-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,edge` | Comma-separated namespaces audited on Civo k3s clusters |
| `defaultMemoryLimit` | `512Mi` | Default lean memory limit applied to unbounded Civo edge containers |
| `defaultCpuRequest` | `100m` | Default lean CPU request applied to unbounded Civo edge containers |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/civo-k3s-edge-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
