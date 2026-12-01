# Grafana Loki Connector

Read-only LogQL endpoint for log investigation and failure signature queries.

- Connector type: `loki`
- Priority: P0
- Capabilities: `read`
- Namespace default: yes

## Compatible backends

- Grafana Loki single binary, simple scalable and microservices modes

## Install

```bash
faberctl catalog install connectors/loki --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

Multi-tenant Loki installs set the tenant through `config.tenantId`. `kubectl get fconn` lists this endpoint as part of the complete Faber egress inventory.
