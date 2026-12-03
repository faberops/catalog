# AWS ACK Controller Resource Drift and Deletion Policy Fixer

Audits AWS Controllers for Kubernetes (ACK) RDS DBInstance, S3 Bucket, and SQS Queue resources for ACK.ResourceSynced=False drift, missing deletion-policy retain annotations, or disabled encryption, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-aws-ack-resource-drift-fixer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `platform,apps` | Comma-separated namespaces containing ACK RDS, S3, and SQS manifests |
| `statefulDeletionPolicy` | `retain` | Required services.k8s.aws/deletion-policy value for production RDS DBInstances and S3 Buckets |
| `requireStorageEncrypted` | `true` | Enforce storageEncrypted true on ACK RDS DBInstance manifests |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/aws-ack-resource-drift-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
