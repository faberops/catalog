# Weekly Ops Hygiene and Silence Cleanup

Scheduled `PolicyTemplate` recipe auditing GitOps workload directories for expired Alertmanager silences and stale temporary overrides, validating changes offline with `kubeconform`, and opening a clean draft PR under `HITL` governance.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `schedule` | `0 7 * * 1` | Cron schedule expression |
| `allowPath` | `kubernetes/apps/**` | Allowed repository path glob for hygiene PRs |

## Install

```bash
faberctl catalog install recipes/ops-hygiene \
  --out-dir ./kubernetes/apps/faber/config
```
