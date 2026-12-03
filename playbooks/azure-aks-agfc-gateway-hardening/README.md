# Azure Application Gateway for Containers Hardener

Audits Azure Application Gateway for Containers (AGFC) Gateway API Gateways, ApplicationLoadBalancer, and BackendTLSPolicy resources for missing end-to-end backend TLS, missing WAF policy references, or unready listeners, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-azure-aks-agfc-gateway-hardening-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `edge,apps` | Comma-separated namespaces containing AGFC Gateways and HTTPRoutes |
| `wafPolicyResourceId` | `/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/prod-rg/providers/Microsoft.Network/ApplicationGatewayWebApplicationFirewallPolicies/prod-waf` | Azure WAF policy ARM resource ID referenced by AGFC security policies |
| `enforceBackendTls` | `true` | Require alb.networking.azure.io/v1 BackendTLSPolicy on sensitive backend Services |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/azure-aks-agfc-gateway-hardening --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
