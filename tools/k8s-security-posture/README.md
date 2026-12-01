# Kubernetes Security Posture and OCI Inspection Tools

Read-only `ToolProfile` enabling blast-radius verification across Trivy `VulnerabilityReport` and `ConfigAuditReport` objects, Ingress and Gateway API `HTTPRoute` exposure, `NetworkPolicy` coverage, pod `securityContext`, and SSRF-guarded OCI registry digest resolution.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ToolProfile` is installed |

## Install

```bash
faberctl catalog install tools/k8s-security-posture \
  --out-dir ./kubernetes/apps/faber/config
```
