# Azure CNI Powered by Cilium NetworkPolicy Hardener

Audits application namespaces on AKS Azure CNI Powered by Cilium for missing default-deny CiliumNetworkPolicies, opening small HITL GitOps pull requests that preserve CoreDNS egress and block unintended lateral traffic.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-azure-aks-cilium-netpol-hardening-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 2 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,payments` | Comma-separated namespaces requiring CiliumNetworkPolicy default-deny coverage |
| `dnsNamespace` | `kube-system` | Namespace running CoreDNS allowed on UDP and TCP port 53 |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/azure-aks-cilium-netpol-hardening --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
