# Terraform and OpenTofu Validator

Offline validation of Terraform and OpenTofu modules with tofu validate and tflint inside the zero-egress iac sandbox.

- Variant: `iac`
- Image: `ghcr.io/faberops/faber-sandbox-iac:2.0.0`
- Profiles: `opentofu`
- Tools: `tofu`, `tflint`, `git`

## Use it

Bind the validator on a `Repository`. Playbooks that open pull requests declare the variant they need under `spec.requires.validator`, and Faber refuses to open a pull request until the sandbox verdict passes.

```bash
faberctl catalog install validators/iac-opentofu-terraform --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

OpenTofu reads Terraform HCL, so one image validates both Terraform and OpenTofu repositories. Providers must be vendored or mirrored because the sandbox has no egress. Faber never runs plan or apply against real state. Every validator runs in an ephemeral gVisor sandbox with no Secrets, no service account token and no egress.
