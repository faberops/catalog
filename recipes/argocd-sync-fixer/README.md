# Argo CD Sync and Health Failure Fixer

End-to-end `PolicyTemplate` recipe watching Argo CD `Application` resources for `Degraded` or `OutOfSync` status, inspecting live pod events and Git manifests, validating offline with `kubeconform`, and opening a surgical draft PR under `HITL` governance.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `argocdNamespace` | `argocd` | Namespace containing Argo CD `Application` objects |
| `allowPath` | `kubernetes/apps/**` | Allowed repository path glob for fix PRs |

## Install

```bash
faberctl catalog install recipes/argocd-sync-fixer \
  --out-dir ./kubernetes/apps/faber/config
```
