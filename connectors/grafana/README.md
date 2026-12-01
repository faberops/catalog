# Grafana Alerting Connector

Ingests Grafana Alerting contact point webhooks and reads alert rule state through the Grafana HTTP API.

- Connector type: `grafana`
- Priority: P0
- Capabilities: `read`, `trigger`
- Namespace default: yes

## Compatible backends

- Grafana 10 and newer with unified alerting

## Install

```bash
faberctl catalog install connectors/grafana --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

Create the credential Secret in the Faber namespace first. The Connector only references it by name and key.

```bash
kubectl -n faber create secret generic faber-grafana --from-literal=serviceAccountToken=REPLACE_ME
```

## Notes

Use a Grafana service account with the Viewer role. Faber never edits dashboards or alert rules. `kubectl get fconn` lists this endpoint as part of the complete Faber egress inventory.
