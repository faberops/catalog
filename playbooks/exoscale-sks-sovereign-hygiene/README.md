# Exoscale SKS Sovereign Cloud NLB and Resilience Hygiene

Hardens Swiss and European sovereign Exoscale SKS Network Load Balancer Services with explicit NLB health check mode, externalTrafficPolicy Local, and service naming hygiene.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-exoscale-sks-sovereign-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultNlbStrategy` | `round-robin` | Default Exoscale NLB balancing strategy annotation |
| `preserveClientIp` | `true` | Enforce externalTrafficPolicy: Local on Exoscale NLB Services |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/exoscale-sks-sovereign-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
