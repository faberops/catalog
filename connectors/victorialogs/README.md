# VictoriaLogs Connector

Read-only LogsQL endpoint for log investigation and failure signature queries.

- Connector type: `victorialogs`
- Priority: P0
- Capabilities: `read`
- Namespace default: yes

## Compatible backends

- VictoriaLogs single node and cluster

## Install

```bash
faberctl catalog install connectors/victorialogs --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

Failure signature packs ship a ready LogsQL fragment under `queries.victorialogs`. `kubectl get fconn` lists this endpoint as part of the complete Faber egress inventory.
