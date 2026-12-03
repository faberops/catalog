# Loki and VictoriaLogs Ingestion and Retention Fixer

Audits Grafana Loki and VictoriaLogs configuration manifests for unbounded log retention, missing per-stream ingestion rate caps, and reject_old_samples misconfigurations, opening small HITL pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-loki-victorialogs-ingestion-fixer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultRetentionPeriod` | `336h` | Default log retention period (14 days) enforced when unbounded |
| `ingestionRateMB` | `16` | Default per-tenant Loki ingestion_rate_mb limit |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/loki-victorialogs-ingestion-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
