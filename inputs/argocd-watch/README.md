# Argo CD Application Drift and Health Watch

Reusable `PolicyTemplate` input watching `argoproj.io/v1alpha1` `Application` resources for `Degraded` health or `OutOfSync` status.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `argocdNamespace` | `argocd` | Namespace containing Argo CD `Application` resources |

## Install

```bash
faberctl catalog install inputs/argocd-watch \
  --set argocdNamespace=argocd \
  --out-dir ./kubernetes/apps/faber/config
```
