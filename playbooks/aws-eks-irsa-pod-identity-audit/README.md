# AWS EKS IRSA and Pod Identity Auditor

Audits Amazon EKS ServiceAccounts and workloads for legacy wildcard IRSA role annotations, missing eks.amazonaws.com/sts-regional-endpoints settings, or unnecessary automountServiceAccountToken mounts, opening small HITL GitOps pull requests to enforce least-privilege IAM and Pod Identity readiness.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-aws-eks-irsa-pod-identity-audit-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,payments` | Comma-separated namespaces scanned for IRSA and EKS Pod Identity compliance |
| `awsAccountId` | `123456789012` | Target AWS account ID expected in least-privilege IAM role ARNs |
| `enforceRegionalSts` | `true` | Require eks.amazonaws.com/sts-regional-endpoints set to true on IRSA ServiceAccounts |
| `disableUnusedAutomount` | `true` | Set automountServiceAccountToken false on ServiceAccounts that do not call the Kubernetes API |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/aws-eks-irsa-pod-identity-audit --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
