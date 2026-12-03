# Azure Key Vault CSI SecretProviderClass Hygiene

Audits Secrets Store CSI Driver SecretProviderClass manifests targeting Azure Key Vault for legacy usePodIdentity flags, missing Workload Identity clientID settings, or stale hardcoded secret versions without ever reading Kubernetes Secret values.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-azure-aks-keyvault-csi-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,payments` | Comma-separated namespaces scanned for Azure Key Vault SecretProviderClass manifests |
| `entraTenantId` | `00000000-0000-0000-0000-000000000001` | Microsoft Entra ID tenant ID expected in SecretProviderClass spec.parameters.tenantId |
| `disableLegacyPodIdentity` | `true` | Replace deprecated usePodIdentity true with Workload Identity clientID authentication |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/azure-aks-keyvault-csi-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
