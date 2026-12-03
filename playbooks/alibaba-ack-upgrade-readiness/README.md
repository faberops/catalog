# Alibaba Cloud ACK Pro Cluster Upgrade Readiness Auditor

Read-only audit ahead of Alibaba Cloud ACK Pro minor upgrades inspecting terway-eniip, csi-plugin, CoreDNS, zero-disruption PodDisruptionBudgets, and blocking admission webhooks.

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
| `targetKubernetesVersion` | `1.31` | Planned Alibaba Cloud ACK Pro minor version target |
| `checkSystemComponents` | `true` | Verify kube-system terway-eniip, csi-plugin, and coredns readiness before upgrades |

## Install

```bash
faberctl catalog install playbooks/alibaba-ack-upgrade-readiness --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
