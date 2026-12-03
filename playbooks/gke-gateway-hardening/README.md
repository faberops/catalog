# GKE Gateway API and Cloud Armor Hardener

Audits GKE Gateway API Gateways, GCPGatewayPolicy SSL profiles, and GCPBackendPolicy Cloud Armor security policies, opening small HITL GitOps pull requests to enforce TLS 1.3 SSL policies, Cloud Armor WAF attachment, and connection draining.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-gke-gateway-hardening-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `sslPolicyName` | `gke-tls13-restricted` | Google Cloud SSL policy name attached via GCPGatewayPolicy |
| `armorSecurityPolicy` | `prod-edge-armor` | Cloud Armor security policy name attached via GCPBackendPolicy |
| `connectionDrainingSec` | `30` | Backend connection draining timeout in seconds |
| `targetNamespaces` | `edge,network` | Comma-separated namespaces holding GKE Gateways and HTTPRoutes |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/gke-gateway-hardening --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
