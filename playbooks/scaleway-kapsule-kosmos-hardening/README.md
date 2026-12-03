# Scaleway Kapsule and Kosmos LB, Cilium and SBS Hardener

Audits Scaleway Kapsule and Kosmos clusters for missing Proxy Protocol v2 LoadBalancer annotations, legacy b_ssd storage classes eligible for Scaleway Block Storage (sbs-default), and missing CiliumNetworkPolicies, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-scaleway-kapsule-kosmos-hardening-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `edge,apps` | Comma-separated namespaces audited on Scaleway Kapsule or Kosmos |
| `lbType` | `LB-S` | Scaleway LoadBalancer SKU configured via service.beta.kubernetes.io/scw-loadbalancer-type |
| `enforceProxyProtocolV2` | `true` | Enforce scw-loadbalancer-proxy-protocol-v2 on public Scaleway LoadBalancer Services |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/scaleway-kapsule-kosmos-hardening --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
