# Talos Image Factory Datasource Connector

Read-only Talos Image Factory version datasource with conditional ETag caching for Talos Linux installer image and schematic upgrades.

- Connector type: `datasource`
- Datasource driver: `talos-factory`
- Priority: P1
- Capabilities: `read`
- Namespace default: no

## Install

```bash
faberctl catalog install connectors/datasource-talos-factory --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

Faber queries `https://factory.talos.dev/versions` read-only with conditional ETag caching to discover stable Talos releases for manifests extracted by the `talos` manager.

No credentials are required for public Talos Image Factory version lookups. Keep Talos upgrade paths under HITL review via `protectedPaths`. `kubectl get fconn` lists this endpoint in the cluster egress inventory.
