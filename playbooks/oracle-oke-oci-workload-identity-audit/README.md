# Oracle OKE OCI Workload Identity and Flexible LB Hardener

Audits Oracle Container Engine for Kubernetes (OKE) Services and workloads for legacy classic LoadBalancers missing OCI Flexible LB shape bounds, missing NSG security-rule-management-mode annotations, and unhardened ServiceAccounts, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-oracle-oke-oci-workload-identity-audit-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `edge,apps` | Comma-separated namespaces audited on Oracle OKE |
| `flexLbMinMbps` | `10` | OCI Flexible Load Balancer minimum bandwidth in Mbps |
| `flexLbMaxMbps` | `100` | OCI Flexible Load Balancer maximum bandwidth cap in Mbps |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/oracle-oke-oci-workload-identity-audit --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
