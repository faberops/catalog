# Matrix Room Notification Profile

Reusable `NotificationProfile` delivering Faber lifecycle and triage notifications to a Matrix room via the Client-Server v3 API.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `NotificationProfile` is installed |
| `homeserverURL` | `https://matrix.example.com` | Matrix homeserver URL |
| `roomID` | `!ops-alerts:example.com` | Destination Matrix room ID |
| `secretName` | `faber-matrix-token` | Secret holding the `accessToken` key |

## Install

```bash
faberctl catalog install outputs/notify-matrix \
  --set homeserverURL=https://matrix.example.org \
  --set roomID="!sre:example.org" \
  --out-dir ./kubernetes/apps/faber/config
```
