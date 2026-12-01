# Security Issue Triage Action Profile

Reusable `ActionProfile` for security workflows that file deduplicated, blast-radius-annotated issues on GitHub, GitLab, Gitea, or Forgejo and open draft remediation PRs under `HITL` governance.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ActionProfile` is installed |
| `issueLabel` | `cve-triage` | Extra forge label applied to created security issues |

## Install

```bash
faberctl catalog install outputs/security-issue-triage \
  --set issueLabel=secops \
  --out-dir ./kubernetes/apps/faber/config
```
