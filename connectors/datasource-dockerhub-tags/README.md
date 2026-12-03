# Docker Hub Container Tags Datasource

Read-only Docker Hub image tag and digest discovery datasource with conditional caching for zero-cost container update tracking.

## Details

- **Connector type**: `datasource`
- **Capabilities**: `read`
- **Default endpoint**: `https://hub.docker.com`

## Install

```bash
faberctl catalog install connectors/datasource-dockerhub-tags --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/connectors
```
