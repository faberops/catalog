# Alertmanager Connector

Ingests Prometheus Alertmanager webhooks as normalized alert envelopes and reads active alerts and silences.

- Connector type: `alertmanager`
- Priority: P0
- Capabilities: `read`, `trigger`
- Namespace default: yes

## Compatible backends

- Prometheus Alertmanager v0.25 and newer

## Install

```bash
faberctl catalog install connectors/alertmanager --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

Create the credential Secret in the Faber namespace first. The Connector only references it by name and key.

```bash
kubectl -n faber create secret generic faber-alertmanager --from-literal=hmacSecret=REPLACE_ME
```

## Notes

Point an Alertmanager `webhook_config` at the Faber webhook server. The referenced Secret key signs requests with HMAC-SHA256 in the `X-Faber-Signature` header. `kubectl get fconn` lists this endpoint as part of the complete Faber egress inventory.
