# HorizontalPodAutoscaler Unable to Compute Metrics

Matches Kubernetes HorizontalPodAutoscaler FailedGetResourceMetric, FailedGetExternalMetric, and missing container resource request conditions.

## Sources

`kubernetes`, `prometheus`

## Install

```bash
faberctl catalog install signatures/hpa-unable-to-compute-metrics --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
