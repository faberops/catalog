# Redis Failover Client Pool Healer

Safe-by-default `tier: rw` `PolicyTemplate` recipe that catches client applications pinned to a demoted read-only Redis replica after failover (`redis-readonly-failover`), verifies upstream Redis availability first, and executes a bounded `rollout-restart` under `HITL` approval.

## Safety Guarantees

- Starts strictly in `HITL` trust mode (never `AITL` or `Auto` by default)
- Deterministic CEL route guard requires `output.redisHealthy == true` before any `k8s_action`
- Verified by three offline golden evals: healthy short-circuit (`noop`), stale replica pool HITL restart (`k8s_action`), and negative Redis-cluster-down refusal (`notify`, zero cluster mutations)

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `targetNamespace` | `edge` | Namespace containing the client workload |
| `appLabel` | `session-gateway` | `app` label selector value |
| `redisNamespace` | `cache` | Namespace where upstream Redis runs |

## Install

```bash
faberctl catalog install recipes/redis-failover-healer \
  --set targetNamespace=edge \
  --set appLabel=session-gateway \
  --set redisNamespace=cache \
  --out-dir ./kubernetes/apps/faber/config
```
