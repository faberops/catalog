# Hetzner Cloud Controller Manager LB and Private Network Hardener

Audits Hetzner Cloud LoadBalancer Services for missing private IP routing, missing Proxy Protocol preservation, and missing explicit location or health check annotations, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-hetzner-hccm-lb-firewall-hardening-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `edge,ingress-system` | Comma-separated namespaces containing Hetzner LoadBalancer Services |
| `hcloudLocation` | `fsn1` | Default Hetzner Cloud location annotation (fsn1, nbg1, or hel1) |
| `enforcePrivateIp` | `true` | Enforce load-balancer.hetzner.cloud/use-private-ip true to keep worker traffic on private vSwitch networks |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/hetzner-hccm-lb-firewall-hardening --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
