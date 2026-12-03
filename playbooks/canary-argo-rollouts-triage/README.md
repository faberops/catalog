# Argo Rollouts Canary Analysis and Abort Hygiene

Audits Argo Rollouts Rollout and AnalysisTemplate manifests for missing canary analysis gates, zero pause windows, and missing abortScaleDownDelaySeconds, opening validated HITL pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-canary-argo-rollouts-triage-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `minCanaryPauseDuration` | `5m` | Minimum canary soak pause duration before increasing traffic weight |
| `defaultAnalysisFailureLimit` | `2` | Default AnalysisTemplate failureLimit before aborting a canary |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/canary-argo-rollouts-triage --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
