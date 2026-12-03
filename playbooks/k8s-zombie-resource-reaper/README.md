# Kubernetes Zombie Job and CronJob History Reaper

Audits batch/v1 CronJobs and Jobs for missing ttlSecondsAfterFinished, unbounded job history limits, and missing activeDeadlineSeconds, opening small HITL pull requests to eliminate etcd and pod clutter.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-k8s-zombie-resource-reaper-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 4 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultTtlSeconds` | `86400` | Default ttlSecondsAfterFinished applied to Jobs and CronJob templates |
| `successfulJobsHistoryLimit` | `3` | Maximum completed CronJob records retained in etcd |
| `failedJobsHistoryLimit` | `3` | Maximum failed CronJob records retained in etcd |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/k8s-zombie-resource-reaper --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
