# GKE Workload Identity Federation Migrator

Audits GKE ServiceAccounts and workloads for missing iam.gke.io/gcp-service-account annotations or unnecessary automountServiceAccountToken mounts, opening small HITL GitOps pull requests to enforce least-privilege Workload Identity Federation.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-gke-workload-identity-audit-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 50 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,default` | Comma-separated namespaces to scan for Workload Identity compliance |
| `gcpProjectId` | `my-gcp-project` | Default GCP project ID used in iam.gke.io/gcp-service-account annotations |
| `disableDefaultAutomount` | `true` | Set automountServiceAccountToken false on workloads that do not call the Kubernetes API |
| `maxChangesPerPR` | `1` | Maximum number of workloads migrated per pull request |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/gke-workload-identity-audit --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
