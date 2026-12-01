# Signed Linear Issue Webhook Action Profile

Reusable `ActionProfile` emitting HMAC-SHA256 signed CloudEvents (`dev.faberops.ticket.linear`) to a Linear intake webhook relay.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ActionProfile` is installed |
| `webhookURL` | `https://linear-relay.example.com/hooks/faber` | Linear intake webhook endpoint |
| `secretName` | `faber-linear-webhook` | Secret holding the `hmacSecret` key |
| `teamKey` | `PLAT` | Linear team key sent in `X-Linear-Team` |

## Install

```bash
faberctl catalog install outputs/webhook-linear \
  --set webhookURL=https://linear-relay.example.com/hooks/faber \
  --set teamKey=SRE \
  --out-dir ./kubernetes/apps/faber/config
```
