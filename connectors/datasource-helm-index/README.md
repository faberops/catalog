# Helm Index Datasource Connector

Read-only Helm chart repository `index.yaml` datasource with conditional ETag caching for Flux `HelmRelease` and `Chart.yaml` version discovery.

- Connector type: `datasource`
- Datasource driver: `helm-index`
- Priority: P0
- Capabilities: `read`
- Namespace default: no

## Install

```bash
faberctl catalog install connectors/datasource-helm-index --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

Replace `https://charts.example.com` with your Helm chart repository base URL, or keep one connector per private chart repository with its own `secretRef`. Faber fetches `index.yaml` on the controller with bounded response sizes, SSRF dial checks and conditional `If-None-Match` ETag caching.

For OCI-hosted Helm charts (`oci://`), use `connectors/oci` instead. `kubectl get fconn` lists this endpoint in the cluster egress inventory.
