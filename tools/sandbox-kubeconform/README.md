# Offline Kubeconform Sandbox Validator

Reusable `ToolProfile` selecting the zero-egress `base` gVisor sandbox image containing offline `kubeconform` with bundled Kubernetes and GitOps CRD schemas.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ToolProfile` is installed |

## Install

```bash
faberctl catalog install tools/sandbox-kubeconform \
  --out-dir ./kubernetes/apps/faber/config
```
