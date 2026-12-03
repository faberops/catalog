# AWS EKS Idle LoadBalancer and Non-Prod Replica Cost Reaper

Audits non-production Amazon EKS namespaces for over-provisioned HPA minReplicas floors, unused LoadBalancer Services with zero endpoints, and orphaned storage templates, opening small HITL GitOps pull requests to cut idle AWS spend.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-aws-eks-cost-idle-reaper-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 50 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `staging,dev` | Comma-separated non-production namespaces eligible for idle cost cleanup |
| `targetNonProdMinReplicas` | `2` | Safe minimum replica floor for replicated non-production workloads |
| `optOutAnnotation` | `faberops.dev/skip-cost-reap` | Annotation opting any Service or HPA out of automated cost reduction |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/aws-eks-cost-idle-reaper --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
