# AWS EKS Add-on and Minor Upgrade Readiness Auditor

Read-only audit ahead of Amazon EKS minor version upgrades checking VPC CNI, CoreDNS, kube-proxy, EBS CSI, and Pod Identity Agent DaemonSet/Deployment health, zero-disruption PDBs, and admission webhook blockers.

## Safety Contract

- **Default trust**: `Observe` (ceiling `Auto`)
- **Rollback strategy**: `read-only`
- **Limits**: `maxSteps: 20`, `maxCostUsd: 0.08`, `timeout: 4m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `post-brief` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetKubernetesVersion` | `1.32` | Planned Amazon EKS target minor version for upgrade readiness checks |
| `addonNamespaces` | `kube-system` | Comma-separated namespaces containing EKS managed add-on workloads |
| `requireZeroDisruptionPdbCheck` | `true` | Flag PodDisruptionBudgets with disruptionsAllowed equal to zero that stall node drains |

## Install

```bash
faberctl catalog install playbooks/aws-eks-addon-upgrade-readiness --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
