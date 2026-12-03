# Falco and Tetragon eBPF Runtime Security Triage

Read-only eBPF runtime security triage that correlates Falco and Tetragon unexpected shell spawns, sensitive file reads, and privilege escalations with pod metadata and recent deployments.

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
| `lookbackWindow` | `30m` | Time window for correlating Falco and Tetragon runtime events |
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from runtime alert triage |

## Install

```bash
faberctl catalog install playbooks/falco-tetragon-runtime-triage --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
