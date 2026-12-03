# Rancher RKE2 and Fleet GitRepo Drift Hygiene

Audits Rancher Fleet fleet.cattle.io/v1alpha1 GitRepo manifests for missing drift correction, unbounded pollingInterval, and unpinned branch targeting, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-rancher-rke2-fleet-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultPollingInterval` | `60s` | Default Fleet GitRepo pollingInterval |
| `fleetNamespace` | `fleet-default` | Default Rancher Fleet workspace namespace |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/rancher-rke2-fleet-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
