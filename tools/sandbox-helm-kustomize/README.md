# Offline Helm and Kustomize Sandbox Validator

Reusable `ToolProfile` selecting the zero-egress `base` gVisor sandbox image for offline `helm template` and `kustomize build` rendering checks on GitOps pull requests.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ToolProfile` is installed |

## Install

```bash
faberctl catalog install tools/sandbox-helm-kustomize \
  --out-dir ./kubernetes/apps/faber/config
```
