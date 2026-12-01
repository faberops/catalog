# Prometheus SLO Error Budget Burn Trigger

Reusable `PolicyTemplate` input evaluating a Prometheus fast-burn SLO PromQL query on a 2-minute cadence with a 5-minute `forDuration` guard and zero-cost recovery `preCheck`.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `prometheusURL` | `http://prometheus-operated.monitoring.svc.cluster.local:9090` | Prometheus HTTP API base URL |
| `serviceName` | `checkout-api` | Target service label |
| `burnRateThreshold` | `14.4` | Error-budget burn multiplier threshold |

## Install

```bash
faberctl catalog install inputs/prometheus-slo \
  --set serviceName=orders-api \
  --out-dir ./kubernetes/apps/faber/config
```
