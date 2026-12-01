# Grafana Loki and Prometheus Read-Only Tools

Reusable `ToolProfile` wiring read-only Grafana Loki MCP, Prometheus MCP, and core Kubernetes pod and event inspection.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ToolProfile` is installed |
| `lokiURL` | `http://loki-mcp.monitoring.svc.cluster.local:8081/mcp` | Grafana Loki MCP endpoint |
| `prometheusURL` | `http://prometheus-mcp.monitoring.svc.cluster.local:8080/mcp` | Prometheus MCP endpoint |

## Install

```bash
faberctl catalog install tools/observability-loki \
  --out-dir ./kubernetes/apps/faber/config
```
