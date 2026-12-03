# Alertmanager and PrometheusRule Flapping Alert Tuner

Audits PrometheusRule and AlertmanagerConfig manifests for zero-for flapping alert rules, missing runbook_url annotations, and aggressive repeat intervals, opening validated HITL pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-alertmanager-noisy-alert-tuner-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `minAlertForDuration` | `5m` | Minimum pending for duration for non-critical paging alerts |
| `defaultRepeatInterval` | `4h` | Default Alertmanager route repeatInterval for noisy notifications |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/alertmanager-noisy-alert-tuner --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
