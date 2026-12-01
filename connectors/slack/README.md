# Slack Connector

Delivers briefs and interactive HITL approval prompts to a Slack channel with signed callbacks.

- Connector type: `slack`
- Priority: P0
- Capabilities: `notify`
- Namespace default: yes

## Compatible backends

- Slack apps with chat:write and interactive components enabled

## Install

```bash
faberctl catalog install connectors/slack --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

Create the credential Secret in the Faber namespace first. The Connector only references it by name and key.

```bash
kubectl -n faber create secret generic faber-slack --from-literal=botToken=REPLACE_ME
```

## Notes

Approval buttons post back to the Faber interactive endpoint. Faber verifies every callback with the Slack signing secret stored under the `signingSecret` key of the same Secret and enforces quorum and distinct approvers from the TrustPolicy. `kubectl get fconn` lists this endpoint as part of the complete Faber egress inventory.
