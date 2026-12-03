# Crossplane Composition and Provider Drift Fixer

Audits Crossplane Compositions and Provider packages for legacy PatchAndTransform drift, missing deletionPolicy Orphan on stateful managed resources, or unpinned provider package tags, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-crossplane-composition-drift-fixer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `requireOrphanOnStateful` | `true` | Require managementPolicies or deletionPolicy Orphan on production stateful Compositions |
| `pinProviderPackages` | `true` | Require explicit semantic version tags on pkg.crossplane.io/v1 Provider packages |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/crossplane-composition-drift-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
