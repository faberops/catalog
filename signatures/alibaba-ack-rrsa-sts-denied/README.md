# Alibaba Cloud ACK RRSA OIDC STS Token Denials

Matches Alibaba Cloud RAM Roles for Service Accounts (RRSA) AssumeRoleWithOIDC 403 denials, OIDC issuer mismatch errors, and missing projected service account token mounts.

## Sources

`kubernetes`, `loki`, `victorialogs`

## Install

```bash
faberctl catalog install signatures/alibaba-ack-rrsa-sts-denied --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
