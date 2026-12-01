# Base GitOps Validator

Offline Kubernetes manifest validation with kubeconform, kustomize, helm and flate in the zero-egress faber-sandbox image.

- Variant: `base`
- Image: `ghcr.io/faberops/faber-sandbox:2.0.0`
- Profiles: `helm-template`, `kubeconform`, `kustomize-build`
- Tools: `git`, `flate`, `helm`, `kustomize`, `kubeconform`, `yq`

## Use it

Bind the validator on a `Repository`. Playbooks that open pull requests declare the variant they need under `spec.requires.validator`, and Faber refuses to open a pull request until the sandbox verdict passes.

```bash
faberctl catalog install validators/base --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

The image bundles the Kubernetes JSON schemas and the faberops.dev CRD schemas, so kubeconform runs without network access. Every validator runs in an ephemeral gVisor sandbox with no Secrets, no service account token and no egress.
