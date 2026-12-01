# SLO Burn Rate Incident Triage

Read-only `PolicyTemplate` recipe pairing a Prometheus fast-burn `metricQuery` trigger and cross-service `correlation` window with Kubernetes and observability inspection to deliver a concise, evidence-backed incident brief via `Notify`.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `targetNamespace` | `production` | Namespace containing the monitored service |
| `serviceName` | `checkout-api` | Service label in Prometheus metrics |
| `prometheusURL` | `http://prometheus-operated.monitoring.svc.cluster.local:9090` | Prometheus HTTP API base URL |

## Install

```bash
faberctl catalog install recipes/slo-burn-triage \
  --set targetNamespace=production \
  --set serviceName=checkout-api \
  --out-dir ./kubernetes/apps/faber/config
```
