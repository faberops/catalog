# GKE Gateway API and Cloud Load Balancer 5xx Failures

Matches GKE Gateway API backend health check failures, NEG attachment errors, Cloud Armor blocks, and 502/503/504 backend timeout surges.

## Sources

`kubernetes`, `prometheus`

## Install

```bash
faberctl catalog install signatures/gke-gateway-backend-5xx --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
