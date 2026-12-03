# Kyverno Admission Policy Blocked Workload

Matches Kyverno validating webhook denials blocking pods or deployments that violate Pod Security Standards, image verification, or disallow-privileged policies.

## Sources

`kubernetes`, `loki`

## Install

```bash
faberctl catalog install signatures/kyverno-admission-blocked --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
