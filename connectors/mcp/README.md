# Model Context Protocol (MCP) Streamable HTTP Connector

Read-only Streamable HTTP Model Context Protocol (MCP) server connector for exposing custom GKE, cloud telemetry, CMDB, or runbook tools to Faber playbooks.

## Details

- **Connector type**: `mcp`
- **Capabilities**: `read`
- **Default endpoint**: `http://mcp-server.faber.svc.cluster.local:8080/mcp`

## Install

```bash
faberctl catalog install connectors/mcp --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/connectors
```
