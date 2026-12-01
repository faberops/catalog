# Flux Reconciliation Failure Fixer

End-to-end `PolicyTemplate` recipe watching Flux `Kustomization` and `HelmRelease` objects transitioning to `Ready=False`, diagnosing schema or manifest errors, validating changes offline with `kubeconform`, and opening a draft PR under `HITL` governance.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `fluxNamespace` | `flux-system` | Namespace containing Flux resources |
| `allowPath` | `kubernetes/apps/**` | Allowed repository path glob for fix PRs |

## Install

```bash
faberctl catalog install recipes/flux-failure-fixer \
  --out-dir ./kubernetes/apps/faber/config
```
