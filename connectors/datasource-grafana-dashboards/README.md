# Grafana Dashboards Datasource Connector

Read-only Grafana.com dashboard revision datasource with conditional ETag caching for tracking pinned `GrafanaDashboard` JSON updates.

- Connector type: `datasource`
- Datasource driver: `grafana-dashboards`
- Priority: P1
- Capabilities: `read`
- Namespace default: no

## Install

```bash
faberctl catalog install connectors/datasource-grafana-dashboards --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

Faber queries `https://grafana.com/api/dashboards/<id>/revisions` read-only with conditional ETag caching to discover newer integer revisions for manifests extracted by the `grafana-dashboard` manager.

No credentials are required for public Grafana.com dashboards. `kubectl get fconn` lists this endpoint in the cluster egress inventory.
