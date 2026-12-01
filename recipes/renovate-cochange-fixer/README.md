# Renovate Co-Change and Schema Migration Fixer

End-to-end `PolicyTemplate` recipe triggered by failing `renovate[bot]` pull requests that require a manifest or Helm values co-change. Validates changes offline inside the zero-egress sandbox and opens a draft PR under `HITL` governance.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `webhookPath` | `/renovate-cochange` | Webhook path for failing Renovate PR events |
| `authSecretName` | `faber-renovate-webhook` | Secret holding the `secret` key |
| `allowPath` | `kubernetes/apps/**` | Allowed repository path glob for co-change PRs |

## Install

```bash
faberctl catalog install recipes/renovate-cochange-fixer \
  --out-dir ./kubernetes/apps/faber/config
```
