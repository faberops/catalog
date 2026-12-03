# OpenTelemetry Collector Pipeline Resilience Fixer

Audits OpenTelemetryCollector manifests for missing memory_limiter and batch processors, unbounded exporter queues, and missing resource limits, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-opentelemetry-collector-pipeline-fixer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 80 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `memoryLimitPercentage` | `75` | Default memory_limiter limit_percentage for OTel Collector pipelines |
| `batchSendSize` | `1024` | Default batch processor send_batch_size |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/opentelemetry-collector-pipeline-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
