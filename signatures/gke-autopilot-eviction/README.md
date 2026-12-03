# GKE Autopilot Eviction and Resource Ratio Failures

Matches GKE Autopilot pod eviction events, ephemeral storage exhaustion, Spot preemption notices, and Autopilot CPU-to-memory ratio rejection messages.

## Sources

`kubernetes`, `prometheus`

## Install

```bash
faberctl catalog install signatures/gke-autopilot-eviction --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
