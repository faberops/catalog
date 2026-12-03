# GKE Sandbox gVisor and Binary Authorization Hardener

Audits internet-facing and untrusted GKE workloads for missing gVisor runtimeClassName, non-root readOnlyRootFilesystem securityContext, and mutable image tags that violate Binary Authorization, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-gke-sandbox-binauth-audit-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `runtimeClassName` | `gvisor` | RuntimeClass applied to untrusted or internet-facing GKE pods |
| `targetNamespaces` | `edge,apps` | Comma-separated namespaces to enforce gVisor and digest pinning |
| `requireReadOnlyRootFs` | `true` | Enforce readOnlyRootFilesystem true and drop ALL Linux capabilities |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/gke-sandbox-binauth-audit --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
