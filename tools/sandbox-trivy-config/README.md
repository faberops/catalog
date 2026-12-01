# Offline Trivy Config and Security Sandbox Validator

Reusable `ToolProfile` selecting the zero-egress `security` gVisor sandbox image bundled with offline `trivy config`, `kyverno`, and `pluto` for manifest security validation before opening GitOps PRs.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ToolProfile` is installed |

## Install

```bash
faberctl catalog install tools/sandbox-trivy-config \
  --out-dir ./kubernetes/apps/faber/config
```
