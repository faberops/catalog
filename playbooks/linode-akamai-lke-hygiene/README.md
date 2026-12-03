# Akamai Linode LKE NodeBalancer and CSI Storage Hygiene

Hardens Akamai Linode LKE LoadBalancer Services with NodeBalancer Proxy Protocol v2 and health checks, and enforces WaitForFirstConsumer and expansion on Linode Block Storage CSI StorageClasses.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-linode-akamai-lke-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `proxyProtocolVersion` | `v2` | Default Linode NodeBalancer proxy-protocol annotation value |
| `defaultThrottle` | `20` | Default NodeBalancer connection throttle cap |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/linode-akamai-lke-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
