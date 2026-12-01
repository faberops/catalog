# Offline OpenTofu and TFLint Sandbox Validator

Reusable `ToolProfile` selecting the zero-egress `iac` gVisor sandbox image bundled with `tofu` and `tflint` for offline module syntax and lint verification.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ToolProfile` is installed |

## Install

```bash
faberctl catalog install tools/sandbox-opentofu \
  --out-dir ./kubernetes/apps/faber/config
```
