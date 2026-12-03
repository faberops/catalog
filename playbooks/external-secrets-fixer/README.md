# External Secrets Operator Sync Fixer

Diagnoses ExternalSecret and ClusterSecretStore SecretSyncedError failures without ever reading Kubernetes Secret values, opening small HITL GitOps pull requests for broken secretStoreRef, refreshInterval, or key reference paths.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-external-secrets-fixer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 50 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,platform` | Comma-separated namespaces to monitor for ExternalSecret sync failures |
| `defaultSecretStore` | `gcp-secret-manager` | Default ClusterSecretStore name expected for managed cloud secrets |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/external-secrets-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
