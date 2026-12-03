# Ingress-NGINX to Envoy Gateway API Migrator

Migrates legacy ingress-nginx networking.k8s.io/v1 Ingress manifests and nginx annotations into Gateway API HTTPRoute manifests targeting Envoy Gateway one service per HITL pull request.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-ingress-nginx-to-envoy-gateway-migrator-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 90 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetGatewayName` | `envoy-external` | Target Envoy Gateway resource name referenced by generated HTTPRoutes |
| `targetGatewayNamespace` | `envoy-gateway-system` | Namespace hosting the target Envoy Gateway |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/ingress-nginx-to-envoy-gateway-migrator --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
