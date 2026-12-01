# Prometheus Connector

Read-only PromQL endpoint for preChecks, investigation queries and post-merge verification.

- Connector type: `prometheus`
- Priority: P0
- Capabilities: `read`
- Namespace default: yes

## Compatible backends

- Prometheus
- Grafana Mimir
- Thanos Query
- VictoriaMetrics (vmselect or single node)

## Install

```bash
faberctl catalog install connectors/prometheus --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

No credentials are needed for in-cluster Prometheus. Add a `secretRef` with a bearer token key when the endpoint sits behind an authenticating proxy. `kubectl get fconn` lists this endpoint as part of the complete Faber egress inventory.
