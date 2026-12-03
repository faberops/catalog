# Crossplane Managed Resource and Provider Sync Failures

Matches Crossplane Provider unhealthy package revisions, ReconcileError Synced=False managed resources, and Composition patch failures.

## Sources

`kubernetes`, `loki`

## Install

```bash
faberctl catalog install signatures/crossplane-managed-resource-sync-fail --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
