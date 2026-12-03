# GKE Managed Prometheus Scrape and Cardinality Guard

Audits Google Cloud Managed Service for Prometheus PodMonitoring and ClusterPodMonitoring manifests for aggressive scrape intervals and unguarded high-cardinality metrics, opening small HITL GitOps pull requests to cap telemetry spend.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-gke-gmp-telemetry-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 50 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `minScrapeInterval` | `30s` | Minimum allowed scrape interval for non-critical application PodMonitoring targets |
| `sampleLimit` | `5000` | Per-scrape sampleLimit guard against cardinality explosions |
| `targetNamespaces` | `apps,monitoring` | Comma-separated namespaces to scan for GMP PodMonitoring manifests |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/gke-gmp-telemetry-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
