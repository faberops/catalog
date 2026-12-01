# CIS ConfigAudit Security Hardening Fixer

End-to-end `PolicyTemplate` recipe watching Trivy `ConfigAuditReport` regressions and opening draft GitOps PRs to harden pod `securityContext` settings (`runAsNonRoot`, `allowPrivilegeEscalation: false`, `capabilities.drop: [ALL]`, `seccompProfile: RuntimeDefault`) with offline validation.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `targetNamespace` | `default` | Namespace containing Trivy `ConfigAuditReport` objects |
| `allowPath` | `kubernetes/apps/**` | Allowed repository path glob for hardening PRs |

## Install

```bash
faberctl catalog install recipes/cis-configaudit-fixer \
  --set targetNamespace=production \
  --out-dir ./kubernetes/apps/faber/config
```
