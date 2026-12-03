# Rancher Fleet GitRepo and Bundle Sync Error

Matches Rancher Fleet GitRepo Ready=False conditions, BundleDeployment Modified or ErrApplied errors, and Helm template failures across downstream RKE2 clusters.

## Sources

`kubernetes`, `loki`

## Install

```bash
faberctl catalog install signatures/rancher-fleet-bundle-err --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
