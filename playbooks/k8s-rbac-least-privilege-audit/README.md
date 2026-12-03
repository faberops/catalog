# Kubernetes RBAC Least-Privilege Audit and Hardener

Audits Kubernetes Roles, ClusterRoles, and bindings for wildcard verbs, broad secret read grants, and unnecessary cluster-admin bindings, opening small HITL GitOps pull requests to scope down RBAC manifests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-k8s-rbac-least-privilege-audit-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `excludeSystemRoles` | `true` | Skip Kubernetes built-in system: ClusterRoles and ClusterRoleBindings |
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from RBAC least-privilege audits |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/k8s-rbac-least-privilege-audit --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
