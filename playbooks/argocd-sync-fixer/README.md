# Argo CD OutOfSync and Comparison Error Fixer

Diagnoses Argo CD Applications stuck in OutOfSync, Degraded, or ComparisonError state, validates fixes offline in a zero-egress sandbox, and opens small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-argocd-sync-fixer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 4 files, max 80 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `argocdNamespace` | `argocd` | Namespace where Argo CD Application custom resources live |
| `excludedProjects` | `default-system,cluster-bootstrap` | Comma-separated Argo CD AppProjects excluded from automated PRs |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/argocd-sync-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
