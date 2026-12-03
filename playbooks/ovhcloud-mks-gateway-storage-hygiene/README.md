# OVHcloud MKS LoadBalancer, Cinder CSI and vRack Hardener

Audits OVHcloud Managed Kubernetes Service (MKS) LoadBalancer Services and Cinder CSI StorageClasses for missing Proxy Protocol, missing Octavia flavor annotations, and Immediate volume binding drift, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-ovhcloud-mks-gateway-storage-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `edge,apps` | Comma-separated namespaces audited on OVHcloud MKS |
| `ovhLbSize` | `small` | OVHcloud Octavia LoadBalancer size annotation (small, medium, large) |
| `enforceProxyProtocol` | `true` | Enable loadbalancer.openstack.org/proxy-protocol true on public OVHcloud LoadBalancer Services |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/ovhcloud-mks-gateway-storage-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
