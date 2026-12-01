# Slack Webhook Notification Profile

Reusable `NotificationProfile` posting Faber lifecycle alerts and triage reports to a Slack incoming webhook stored in a Kubernetes Secret.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `NotificationProfile` is installed |
| `secretName` | `faber-slack-webhook` | Secret holding the `webhookUrl` key |

## Install

```bash
faberctl catalog install outputs/notify-slack \
  --set secretName=faber-slack-webhook \
  --out-dir ./kubernetes/apps/faber/config
```
