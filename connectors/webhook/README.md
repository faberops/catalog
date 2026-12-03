# Signed Webhook and CloudEvents Connector

Signed HTTP webhook and CloudEvents connector for Google Cloud Pub/Sub push alerts, Argo CD Notifications, GitHub webhooks, and GKE upgrade notices.

## Details

- **Connector type**: `webhook`
- **Capabilities**: `read, notify`
- **Default endpoint**: `https://events.example.com/webhooks/faber`

## Install

```bash
faberctl catalog install connectors/webhook --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/connectors
```
