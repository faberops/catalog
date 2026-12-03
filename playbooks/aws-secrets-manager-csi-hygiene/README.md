# AWS Secrets Manager CSI SecretProviderClass Hygiene

Audits Secrets Store CSI Driver SecretProviderClass manifests targeting AWS Secrets Manager for missing versionStage AWSCURRENT pinning, unmounted CSI volumes, or stale failoverAliases without ever reading Kubernetes Secret values.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-aws-secrets-manager-csi-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,payments` | Comma-separated namespaces scanned for AWS SecretProviderClass manifests |
| `awsRegion` | `eu-west-1` | Default AWS region configured in SecretProviderClass spec.parameters |
| `enforceReadOnlyMount` | `true` | Require readOnly true on CSI volumeMounts consuming AWS Secrets Manager |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/aws-secrets-manager-csi-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
