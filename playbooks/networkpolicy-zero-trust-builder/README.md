# Zero-Trust NetworkPolicy Default-Deny Builder

Identifies Kubernetes application namespaces lacking default-deny ingress and egress NetworkPolicies and opens validated HITL pull requests adding zero-trust policies with explicit kube-dns egress.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-networkpolicy-zero-trust-builder-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 80 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `dnsNamespace` | `kube-system` | Namespace hosting CoreDNS or kube-dns pods for allowed UDP/TCP 53 egress |
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from default-deny NetworkPolicy generation |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/networkpolicy-zero-trust-builder --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
