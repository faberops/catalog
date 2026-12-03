# Vultr VKE LoadBalancer and Block Storage CSI Hygiene

Hardens Vultr Kubernetes Engine LoadBalancer Services with Proxy Protocol and explicit health checks, and enforces volume expansion on Vultr Block Storage CSI StorageClasses.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-vultr-vke-loadbalancer-storage-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `enableProxyProtocol` | `true` | Enable service.beta.kubernetes.io/vultr-loadbalancer-proxy-protocol on public LBs |
| `healthCheckInterval` | `15` | Default Vultr LoadBalancer health check interval in seconds |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/vultr-vke-loadbalancer-storage-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
