# Prometheus TSDB OOM and High-Cardinality Sample Limit Failure

Matches Prometheus scrape sample_limit rejections, head series explosion warnings, and TSDB WAL compaction OOMKill failures.

## Sources

`kubernetes`, `prometheus`, `loki`

## Install

```bash
faberctl catalog install signatures/prometheus-tsdb-oom-cardinality --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
