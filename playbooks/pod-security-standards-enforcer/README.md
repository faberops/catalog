# Pod Security Standards Restricted Profile Enforcer

Audits Kubernetes Namespace labels for missing Pod Security Admission enforce, audit, and warn levels and opens validated HITL pull requests to enforce the restricted profile.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-pod-security-standards-enforcer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 50 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetProfile` | `restricted` | Target Pod Security Standards profile (baseline or restricted) |
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from Pod Security enforcement |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/pod-security-standards-enforcer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
