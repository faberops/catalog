# Ingress to Kubernetes Gateway API Migrator

Migrates legacy networking.k8s.io/v1 Ingress manifests to standard Kubernetes Gateway API HTTPRoute manifests one service at a time in small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-ingress-to-gateway-migrator-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 80 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetGatewayName` | `external-https` | Gateway metadata.name referenced in HTTPRoute spec.parentRefs |
| `targetGatewayNamespace` | `edge` | Namespace of the target Gateway resource |
| `targetNamespaces` | `apps,default` | Comma-separated namespaces to scan for legacy Ingress manifests |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/ingress-to-gateway-migrator --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
