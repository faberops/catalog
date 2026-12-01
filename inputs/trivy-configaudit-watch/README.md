# Trivy ConfigAuditReport Watch

Reusable `PolicyTemplate` input watching `aquasecurity.github.io/v1alpha1` `ConfigAuditReport` objects for security posture regressions.

## What It Detects

- Workloads with `criticalCount > 0` or `highCount > 0` in Trivy `ConfigAuditReport` summaries
- Deterministic `preChecks` short-circuit clean namespaces at zero cost

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `targetNamespace` | `default` | Namespace containing Trivy `ConfigAuditReport` resources |

## Install

```bash
faberctl catalog install inputs/trivy-configaudit-watch \
  --set targetNamespace=production \
  --out-dir ./kubernetes/apps/faber/config
```
