# AWS EKS EBS gp2 to gp3 Storage Migrator

Audits Amazon EKS StorageClasses and PersistentVolumeClaims still using legacy gp2 EBS volumes or in-tree kubernetes.io/aws-ebs provisioners, opening small HITL GitOps pull requests to migrate to encrypted ebs.csi.aws.com gp3 classes.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-aws-eks-ebs-gp3-migrator-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetStorageClass` | `gp3-encrypted` | Target ebs.csi.aws.com gp3 StorageClass name |
| `gp3Iops` | `3000` | Baseline gp3 IOPS provisioned per volume |
| `gp3ThroughputMiB` | `125` | Baseline gp3 throughput in MiB per second |
| `requireEncryption` | `true` | Require encrypted parameter set to true on all gp3 StorageClasses |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/aws-eks-ebs-gp3-migrator --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
