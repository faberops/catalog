# Container Image Cosign Signature Verification Rejected

Matches admission controller and registry verification errors where an unsigned or untrusted container image fails Cosign, Sigstore, or Binary Authorization checks.

## Sources

`kubernetes`, `loki`, `victorialogs`

## Install

```bash
faberctl catalog install signatures/image-pull-signature-rejected --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
