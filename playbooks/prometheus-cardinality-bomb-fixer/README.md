# Prometheus ServiceMonitor and PodMonitor Cardinality Fixer

Audits Prometheus Operator ServiceMonitor and PodMonitor manifests for missing sampleLimit caps, overly aggressive scrape intervals, and unbounded high-cardinality labels, opening small HITL pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-prometheus-cardinality-bomb-fixer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultSampleLimit` | `10000` | Default per-scrape sampleLimit cap applied to uncapped ServiceMonitors |
| `minScrapeInterval` | `30s` | Minimum allowed scrape interval for non-critical workloads |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/prometheus-cardinality-bomb-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
