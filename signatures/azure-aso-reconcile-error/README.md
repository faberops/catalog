# Azure Service Operator v2 Reconciliation Failures

Matches Azure Service Operator v2 Ready=False reconciliation errors, AuthorizationFailed RBAC denials, and ARM quota or owner reference failures on managed Azure resources.

## Sources

`kubernetes`, `loki`

## Install

```bash
faberctl catalog install signatures/azure-aso-reconcile-error --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
