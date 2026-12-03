# OpenTelemetry Collector Queue Full and Dropped Telemetry

Matches OpenTelemetry Collector sending_queue full rejections, memory_limiter refused data points, and exporter timeout drops.

## Sources

`kubernetes`, `prometheus`, `loki`

## Install

```bash
faberctl catalog install signatures/otel-collector-queue-dropped --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
