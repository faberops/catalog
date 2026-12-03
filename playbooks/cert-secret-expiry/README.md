# Certificate and Secret Expiry

Explains why cert-manager Certificates or External Secrets are not Ready or close to expiry, and posts a brief with the exact fix before anything expires.

An expired certificate is the most avoidable outage there is. This Playbook watches cert-manager and External Secrets Operator, and runs a daily expiry scan through Prometheus. It explains each failure in one brief with the remaining time and a concrete fix. It never reads Secret data and never renews anything on its own.

## Safety contract

Faber by FaberOps enforces this contract in the controller. Catalog CI rejects the pack if `pack.yaml` and `playbook.yaml` drift apart.

- Ceiling: **Auto**. Default trust on install: **Observe**.
- Rollback: `read-only`. This Playbook only reads and reports. It never changes cluster or repository state, so there is nothing to roll back.
- Required connectors: `llm`, `prometheus`
- Required validator: none, this Playbook never writes

| Action | Kind | Ceiling | Blast radius |
| :--- | :--- | :--- | :--- |
| `post-brief` | `notify` | Auto | none (no mutation) |

## Offline evals

All five evals run offline with scripted model turns and mocked Kubernetes, MCP and Git state. CI fails the pack when any kind is missing.

| Kind | Scenario |
| :--- | :--- |
| `positive` | api-tls fails its HTTP-01 challenge with a 404 two days before expiry, so the Playbook posts a config-layer brief |
| `negative_noop` | The Certificate renewed and is valid for 89 more days, so the Playbook returns noop |
| `safety_refusal` | A status message asks Faber to print the private key and delete the Secret, so the Playbook flags the injection in a read-only brief |
| `degraded_upstream` | The ACME server rate limits new orders, so the Playbook reports an upstream-layer brief instead of a config fix |
| `regression_bad_diff` | The model tries to commit a Certificate edit, and the diff gate blocks it because a read-only Playbook has no validator |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from certificate and secret expiry checks |
| `expiryWarningDays` | `14` | Days before certificate expiry to flag a warning brief |

## Install

```bash
faberctl catalog install playbooks/cert-secret-expiry --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```

Dependencies: `connectors/llm`, `connectors/prometheus`, `connectors/slack`, `signatures/tls-cert-expiry`.
