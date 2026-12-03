# Alibaba Cloud ACK Terway ENI and PodNetworking Fixer

Audits Alibaba Cloud ACK Terway PodNetworking manifests and terway-eniip tuning for single-vSwitch IP exhaustion risk, missing backup vSwitch IDs, or oversized idle ENI pool hoarding, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-alibaba-ack-terway-eni-triage-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `backupVSwitchIds` | `vsw-eu-central-1a,vsw-eu-central-1b` | Comma-separated multi-zone vSwitch IDs configured on PodNetworking manifests |
| `allocationType` | `Elastic` | Default Terway ENI allocationType (Elastic or Fixed) |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/alibaba-ack-terway-eni-triage --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
