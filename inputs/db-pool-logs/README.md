# Database Connection Pool Exhaustion Logs

Reusable `PolicyTemplate` input watching workload pod logs against the built-in `db-pool-exhausted` RE2 signature pack (`SQLSTATE 08006`, `SQLSTATE 53300`, `connection pool exhausted`, `too many clients`, `HikariPool` timeout, `pgxpool` acquire timeout).

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `targetNamespace` | `default` | Namespace containing target workload pods |
| `appLabel` | `payments-api` | `app` label selector value |

## Install

```bash
faberctl catalog install inputs/db-pool-logs \
  --set targetNamespace=billing \
  --set appLabel=invoicer \
  --out-dir ./kubernetes/apps/faber/config
```
