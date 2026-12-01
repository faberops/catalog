# PagerDuty Connector

Receives PagerDuty v3 webhooks as alert envelopes and posts briefs as incident notes through Events v2.

- Connector type: `pagerduty`
- Priority: P1
- Capabilities: `notify`, `trigger`
- Namespace default: yes

## Compatible backends

- PagerDuty Events API v2
- PagerDuty v3 webhook subscriptions

## Install

```bash
faberctl catalog install connectors/pagerduty --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

Create the credential Secret in the Faber namespace first. The Connector only references it by name and key.

```bash
kubectl -n faber create secret generic faber-pagerduty --from-literal=routingKey=REPLACE_ME
```

## Notes

Webhook signatures are verified with HMAC-SHA256 from the `X-PagerDuty-Signature` header. `kubectl get fconn` lists this endpoint as part of the complete Faber egress inventory.
