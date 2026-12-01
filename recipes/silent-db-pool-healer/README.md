# Silent DB Connection Pool Healer

Safe-by-default `tier: rw` `PolicyTemplate` recipe that catches silent database connection pool exhaustion in third-party application logs (`db-pool-exhausted`), verifies upstream database health before acting, and executes a bounded `rollout-restart` under `HITL` approval with automated `postCheck` rollback.

## Safety Guarantees

- Starts strictly in `HITL` trust mode (never `AITL` or `Auto` by default)
- Deterministic CEL route guard requires `output.databaseHealthy == true` before any `k8s_action`
- Verified by three offline golden evals: healthy short-circuit (`noop`), wedged pool HITL restart (`k8s_action`), and negative database-down refusal (`notify`, zero cluster mutations)

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `targetNamespace` | `billing` | Namespace containing the target workload |
| `appLabel` | `invoicer` | `app` label selector value |
| `databaseNamespace` | `database` | Namespace where upstream database pods run |

## Install

```bash
faberctl catalog install recipes/silent-db-pool-healer \
  --set targetNamespace=billing \
  --set appLabel=invoicer \
  --set databaseNamespace=database \
  --out-dir ./kubernetes/apps/faber/config
```
