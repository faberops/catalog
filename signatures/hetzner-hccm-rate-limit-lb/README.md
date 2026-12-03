# Hetzner Cloud Controller Manager Rate Limit and LB Sync Errors

Matches Hetzner Cloud Controller Manager (hcloud-cloud-controller-manager) API rate_limit_exceeded errors, LoadBalancer target sync failures, and private network attachment errors.

## Sources

`kubernetes`, `loki`

## Install

```bash
faberctl catalog install signatures/hetzner-hccm-rate-limit-lb --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
