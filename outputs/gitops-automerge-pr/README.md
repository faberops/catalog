# GitOps Auto-Merge Pull Request Action Profile

Reusable `ActionProfile` configured for non-draft pull requests with forge `autoMerge: true` once required CI checks pass. Starts in `HITL` mode and includes a weekend `changeFreeze` window that downgrades autonomous runs to human approval.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ActionProfile` is installed |
| `timezone` | `UTC` | IANA timezone for evaluating the weekend change freeze window |

## Install

```bash
faberctl catalog install outputs/gitops-automerge-pr \
  --set timezone=UTC \
  --out-dir ./kubernetes/apps/faber/config
```
