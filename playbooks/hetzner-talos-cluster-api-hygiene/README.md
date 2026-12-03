# Hetzner Cluster API and Talos MachineTemplate Parity Auditor

Audits Cluster API Provider Hetzner (CAPH) HetznerCluster and HCloudMachineTemplate manifests for missing placement groups, missing public IPv4/IPv6 firewall discipline, and Talos image version drift across worker pools, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-hetzner-talos-cluster-api-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `capi-clusters,default` | Comma-separated namespaces containing Cluster API HetznerCluster resources |
| `placementGroupName` | `workers-spread` | Hetzner spread placement group preventing single-host failure domains |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/hetzner-talos-cluster-api-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
