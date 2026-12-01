# Gatus Synthetic Health Probe Input

Reusable `PolicyTemplate` input accepting authenticated Gatus failure webhooks and verifying live HTTP status with a zero-cost `http` `preCheck` so self-recovered blips exit without LLM spend.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `webhookPath` | `/gatus-probe` | Webhook path on the Faber webhook server |
| `probeURL` | `https://service.example.com/healthz` | Endpoint verified by the HTTP preCheck |
| `authSecretName` | `faber-gatus-webhook` | Same-namespace Secret containing `token` |

## Install

```bash
faberctl catalog install inputs/gatus-probe \
  --set probeURL=https://api.example.com/healthz \
  --out-dir ./kubernetes/apps/faber/config
```
