# Cloudflare Zero Trust Tunnel and ExternalDNS GitOps Hardener

Audits cloudflared Zero Trust Tunnel Deployments and external-dns Cloudflare annotations for single-replica outage risks, missing topology spread, and unproxied or low-TTL DNS drift, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-cloudflare-tunnel-dns-gitops-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `network,edge` | Comma-separated namespaces running cloudflared and external-dns annotated Ingresses |
| `minTunnelReplicas` | `2` | Minimum cloudflared Deployment replicas for Zero Trust Tunnel high availability |
| `defaultCloudflareProxied` | `true` | Require external-dns.alpha.kubernetes.io/cloudflare-proxied true on public web Ingresses |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/cloudflare-tunnel-dns-gitops-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
