# Istio Ambient Mesh STRICT mTLS and AuthorizationPolicy Hardener

Audits Istio Ambient Mesh namespaces for PERMISSIVE PeerAuthentication drift or missing default-deny AuthorizationPolicies, opening small HITL GitOps pull requests to enforce STRICT mTLS and least-privilege waypoint identity rules.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-istio-ambient-mesh-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,payments` | Comma-separated ambient-enrolled namespaces enforcing STRICT mTLS |
| `mtlsMode` | `STRICT` | Required PeerAuthentication mtls mode for ambient namespaces |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/istio-ambient-mesh-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
