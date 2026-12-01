# VictoriaLogs and Prometheus Read-Only Tools

Reusable `ToolProfile` wiring read-only VictoriaLogs MCP, Prometheus MCP, and core Kubernetes pod and event inspection.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ToolProfile` is installed |
| `victoriaLogsURL` | `http://victoria-logs-mcp.monitoring.svc.cluster.local:8081/mcp` | VictoriaLogs MCP endpoint |
| `prometheusURL` | `http://prometheus-mcp.monitoring.svc.cluster.local:8080/mcp` | Prometheus MCP endpoint |

## Install

```bash
faberctl catalog install tools/observability-victoria \
  --out-dir ./kubernetes/apps/faber/config
```
