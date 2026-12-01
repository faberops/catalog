# Matrix Connector

Delivers briefs and approval reactions to a Matrix room through a homeserver bot account.

- Connector type: `matrix`
- Priority: P0
- Capabilities: `notify`
- Namespace default: no

## Compatible backends

- Synapse
- Conduit
- Dendrite

## Install

```bash
faberctl catalog install connectors/matrix --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

Create the credential Secret in the Faber namespace first. The Connector only references it by name and key.

```bash
kubectl -n faber create secret generic faber-matrix --from-literal=accessToken=REPLACE_ME
```

## Notes

Invite the bot account to the room named by `config.roomId` before enabling the connector. `kubectl get fconn` lists this endpoint as part of the complete Faber egress inventory.
