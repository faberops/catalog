# GitOps Draft Pull Request Action Profile

Reusable `ActionProfile` opening draft GitOps pull requests under `HITL` governance with auto-merge disabled and deduplicated triage issue creation enabled.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ActionProfile` is installed |

## Install

```bash
faberctl catalog install outputs/gitops-draft-pr \
  --out-dir ./kubernetes/apps/faber/config
```
