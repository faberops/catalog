# Certificate and ExternalSecret Health Watch

Read-only `PolicyTemplate` recipe checking `cert-manager.io/v1` `Certificate` and `external-secrets.io/v1beta1` `ExternalSecret` readiness on a daily schedule. Zero-cost `preChecks` short-circuit healthy clusters without calling the LLM, and core `v1` `Secret` resources are never accessed.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `schedule` | `0 8 * * *` | Cron schedule expression |

## Install

```bash
faberctl catalog install recipes/cert-and-secret-watch \
  --out-dir ./kubernetes/apps/faber/config
```
