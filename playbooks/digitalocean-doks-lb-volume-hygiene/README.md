# DigitalOcean DOKS LoadBalancer and Block Storage CSI Hardener

Audits DigitalOcean Kubernetes (DOKS) LoadBalancer Services for missing Proxy Protocol, HTTPS redirect, and health check tuning, plus do-block-storage CSI StorageClasses for missing WaitForFirstConsumer and expansion settings, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-digitalocean-doks-lb-volume-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `edge,apps` | Comma-separated namespaces audited on DigitalOcean DOKS |
| `enforceProxyProtocol` | `true` | Require service.beta.kubernetes.io/do-loadbalancer-enable-proxy-protocol true on DOKS LoadBalancer Services |
| `enforceHttpRedirect` | `true` | Require service.beta.kubernetes.io/do-loadbalancer-redirect-http-to-https true |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/digitalocean-doks-lb-volume-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
