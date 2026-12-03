# GKE Config Connector Reconciliation Failures

Matches GKE Config Connector (cnrm.cloud.google.com) UpdateFailed, DependencyNotFound, and IAM permission errors on managed GCP infrastructure resources.

## Sources

`kubernetes`, `loki`

## Install

```bash
faberctl catalog install signatures/gke-config-connector-drift --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
