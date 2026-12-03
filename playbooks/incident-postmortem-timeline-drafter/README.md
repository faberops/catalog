# Incident Postmortem Timeline and Root-Cause Drafter

Read-only SRE assistant that assembles a chronological blameless incident timeline from Kubernetes events, rollout revisions, pod restarts, and Loki logs after an outage.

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
| `timelineWindow` | `6h` | Lookback window used to assemble incident events and rollout transitions |
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from postmortem event collection |

## Install

```bash
faberctl catalog install playbooks/incident-postmortem-timeline-drafter --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
