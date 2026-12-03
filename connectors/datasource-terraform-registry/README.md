# Terraform and OpenTofu Registry Datasource

Read-only Terraform and OpenTofu provider and module registry datasource with conditional caching for zero-cost IaC version tracking.

## Details

- **Connector type**: `datasource`
- **Capabilities**: `read`
- **Default endpoint**: `https://registry.terraform.io`

## Install

```bash
faberctl catalog install connectors/datasource-terraform-registry --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/connectors
```
