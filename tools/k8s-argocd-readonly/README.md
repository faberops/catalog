# Kubernetes and Argo CD Read-Only Tool Profile

Scoped read-only `ToolProfile` granting inspection of pods, logs, events, Deployments, StatefulSets, and Argo CD Applications and ApplicationSets without Secret access.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ToolProfile` is installed |

## Install

```bash
faberctl catalog install tools/k8s-argocd-readonly \
  --out-dir ./kubernetes/apps/faber/config
```
