# Secret Leak and Credential Exposure Triage

Read-only security audit that correlates credential scanner alerts, ConfigMap plaintext credential smells, and deployment env vars without ever reading Kubernetes Secrets, posting an actionable rotation brief.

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
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from plaintext credential triage |
| `rotationSlaHours` | `4` | Target credential rotation window cited in triage briefs |

## Install

```bash
faberctl catalog install playbooks/secret-leak-git-history-triage --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
