# Azure AKS Workload Identity Federation Token Failures

Matches Microsoft Entra ID federated identity credential mismatch errors, AADSTS70021 token exchange rejections, and missing azure.workload.identity/client-id annotations on Azure Kubernetes Service.

## Sources

`kubernetes`, `loki`, `victorialogs`

## Install

```bash
faberctl catalog install signatures/azure-aks-workload-identity-token-fail --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
