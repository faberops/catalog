# SOC 2 and ISO 27001 Kubernetes Control Drift Audit

Read-only continuous compliance audit checking Kubernetes namespaces, RBAC cluster-admin bindings, NetworkPolicy coverage, and ConfigAuditReports against SOC 2 CC6 and ISO 27001 A.8 controls.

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
| `framework` | `soc2-cc6,iso27001-a8` | Compliance control families evaluated in the drift brief |
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from tenant compliance drift checks |

## Install

```bash
faberctl catalog install playbooks/compliance-soc2-iso27001-drift-audit --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
