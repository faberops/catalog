# GKE Dataplane V2 NetworkPolicy Lockdown

Audits application namespaces on GKE Dataplane V2 for missing default-deny NetworkPolicies, verifies required DNS and ingress flows, and opens small HITL GitOps pull requests to lock down lateral movement safely.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-gke-dataplane-v2-netpol-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 2 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,payments` | Comma-separated namespaces to enforce default-deny NetworkPolicy coverage |
| `dnsNamespace` | `kube-system` | Namespace running kube-dns for explicit UDP/TCP 53 egress allow rules |
| `ingressNamespace` | `edge` | Namespace holding gateway or ingress proxy pods allowed to reach app ports |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/gke-dataplane-v2-netpol --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
