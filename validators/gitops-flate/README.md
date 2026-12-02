# GitOps Flate Diff Validator

Offline GitOps pull request diff rendering and manifest validation with flate, kubeconform, pluto, yq, rg and fd in the zero-egress `faber-sandbox-gitops` image.

- Variant: `gitops`
- Image: `ghcr.io/faberops/faber-sandbox-gitops:2.1.0`
- Profiles: `kubeconform`
- Tools: `git`, `flate`, `kubeconform`, `pluto`, `yq`, `rg`, `fd`

## What it validates

- **Rendered before and after Helm and Kustomize diffs:** `flate` renders Flux HelmReleases and Kustomizations offline against the base and pull request revisions so reviewers inspect the real Kubernetes objects instead of guessing from template values.
- **Destructive manifest detection:** Comparing rendered output with `yq`, `rg` and `fd` exposes CustomResourceDefinition edits, PersistentVolumeClaim or StatefulSet volumeClaimTemplates mutations, RBAC changes and selector or immutable field breaks before merge.
- **Offline schema and deprecated API checks:** `kubeconform` validates manifests against bundled Kubernetes and GitOps CRD schemas with zero network access, and `pluto` flags deprecated or removed API versions.

## Security posture

The sandbox image runs `sandboxd` as non-root UID and GID `65532` with `HOME=/tmp`, a read-only root filesystem, `automountServiceAccountToken: false`, zero mounted Secrets and `egress: []`. Any controller-fetched upstream release notes are mounted read-only at `/workspace/.faber-context/release-notes.md` and excluded from diff extraction.

## Use it

Bind the `gitops` validator on a `Repository` or select `spec.requires.validator.variant: gitops` on a `Playbook` such as `playbooks/pr-change-reviewer`.

```bash
faberctl catalog install validators/gitops-flate --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```
