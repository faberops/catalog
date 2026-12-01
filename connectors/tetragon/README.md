# Cilium Tetragon Connector

Streams kernel runtime security events from Tetragon over gRPC for read-only runtime triage.

- Connector type: `tetragon`
- Priority: P0
- Capabilities: `read`, `trigger`
- Namespace default: yes

## Compatible backends

- Tetragon 1.1 and newer with the gRPC export server enabled

## Install

```bash
faberctl catalog install connectors/tetragon --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

Tetragon events only ever feed read-only briefs. Runtime enforcement stays with your TracingPolicies. `kubectl get fconn` lists this endpoint as part of the complete Faber egress inventory.
