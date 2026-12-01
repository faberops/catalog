# Signed Jira Automation Webhook Action Profile

Reusable `ActionProfile` emitting HMAC-SHA256 signed CloudEvents (`dev.faberops.ticket.jira`) to a Jira Automation incoming webhook or internal ticket relay.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ActionProfile` is installed |
| `webhookURL` | `https://automation.atlassian.com/pro/hooks/example-hook` | Jira Automation webhook endpoint |
| `secretName` | `faber-jira-webhook` | Secret holding the `hmacSecret` key |
| `projectKey` | `OPS` | Jira project key sent in `X-Jira-Project` |

## Install

```bash
faberctl catalog install outputs/webhook-jira \
  --set webhookURL=https://jira-relay.example.com/hooks/faber \
  --set projectKey=SEC \
  --out-dir ./kubernetes/apps/faber/config
```
