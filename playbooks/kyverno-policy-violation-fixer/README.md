# Kyverno PolicyReport Security Violation Remediator

Reads Kyverno PolicyReport failures across Pod Security Standards and compliance policies, opening small HITL GitOps pull requests to fix non-root, seccompProfile, drop ALL capabilities, and missing probes on offending workloads.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-kyverno-policy-violation-fixer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,payments` | Comma-separated namespaces scanned for Kyverno PolicyReport failures |
| `maxViolationsPerPR` | `1` | Maximum number of workloads remediated per pull request |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/kyverno-policy-violation-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
