# GKE Release Channel Upgrade Readiness Auditor

Read-only audit of GKE clusters ahead of minor Kubernetes upgrades, flagging blocking PodDisruptionBudgets, deprecated APIs, fragile admission webhooks, and Gateway or Ingress version skew without mutating state.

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
| `targetMinorVersion` | `1.37` | Target GKE Kubernetes minor version for deprecation and compatibility checks |
| `releaseChannel` | `REGULAR` | GKE release channel (RAPID, REGULAR, or STABLE) |
| `checkWebhooks` | `true` | Flag ValidatingWebhookConfiguration or MutatingWebhookConfiguration with failurePolicy Fail on kube-system |

## Install

```bash
faberctl catalog install playbooks/gke-upgrade-readiness --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
