# Kubernetes and Flux Read-Only Tool Profile

Scoped read-only `ToolProfile` granting inspection of pods, logs, events, Deployments, StatefulSets, Flux Kustomizations, HelmReleases, and source repositories without Secret access.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ToolProfile` is installed |

## Install

```bash
faberctl catalog install tools/k8s-flux-readonly \
  --out-dir ./kubernetes/apps/faber/config
```
