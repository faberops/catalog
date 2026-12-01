# Security Validator

Offline policy and misconfiguration checks with Trivy, Kyverno and Pluto for hardening and deprecated API pull requests.

- Variant: `security`
- Image: `ghcr.io/faberops/faber-sandbox-security:2.0.0`
- Profiles: `kubeconform`, `kyverno`
- Tools: `trivy`, `kyverno`, `pluto`, `kubeconform`, `yq`

## Use it

Bind the validator on a `Repository`. Playbooks that open pull requests declare the variant they need under `spec.requires.validator`, and Faber refuses to open a pull request until the sandbox verdict passes.

```bash
faberctl catalog install validators/security --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

Trivy runs with `TRIVY_SKIP_CHECK_UPDATE=true` and a bundled check database, so the sandbox keeps zero egress. Every validator runs in an ephemeral gVisor sandbox with no Secrets, no service account token and no egress.
