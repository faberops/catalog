# Azure AKS CNI Subnet IP Exhaustion

Matches Azure CNI and Azure CNI Overlay pod IP allocation failures, CNS No available IPs in pool errors, and AKS virtual network subnet exhaustion events.

## Sources

`kubernetes`, `loki`, `prometheus`

## Install

```bash
faberctl catalog install signatures/azure-aks-cni-subnet-exhausted --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
