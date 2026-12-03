# SLO Multi-Window Error Budget Burn Triage

Read-only SRE triage that correlates fast and slow SLO error-budget burn alerts with recent Deployment rollouts, pod restarts, and Prometheus latency or 5xx metrics.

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
| `fastBurnThreshold` | `14.4` | Multi-window fast burn rate multiplier triggering critical escalation |
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from SLO burn triage |

## Install

```bash
faberctl catalog install playbooks/slo-error-budget-burn-triage --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
