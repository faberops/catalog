# Redis Read-Only Failover Logs

Reusable `PolicyTemplate` input watching client pod logs against the built-in `redis-readonly-failover` RE2 signature pack (`READONLY You can not write against a read only replica`, `CLUSTERDOWN`, `MASTERDOWN`).

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `targetNamespace` | `default` | Namespace containing client workload pods |
| `appLabel` | `session-gateway` | `app` label selector value |

## Install

```bash
faberctl catalog install inputs/redis-failover-logs \
  --set targetNamespace=edge \
  --set appLabel=session-gateway \
  --out-dir ./kubernetes/apps/faber/config
```
