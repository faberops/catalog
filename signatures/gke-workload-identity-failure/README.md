# GKE Workload Identity Federation Token Errors

Matches GKE Metadata Server token exchange errors, missing iam.gke.io/gcp-service-account annotations, and IAM workloadIdentityUser binding mismatches.

## Sources

`kubernetes`, `loki`, `victorialogs`

## Install

```bash
faberctl catalog install signatures/gke-workload-identity-failure --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
