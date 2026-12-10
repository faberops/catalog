# Contributing to the FaberOps Catalog

Thanks for improving the catalog for Faber by FaberOps. This guide covers the v2 layout. The v1 categories (`inputs/`, `tools/`, `outputs/`, `recipes/`) are gone and CI rejects them.

## Repository layout

| Directory | Pack files |
| :--- | :--- |
| `playbooks/<name>/` | `pack.yaml`, `playbook.yaml` (Playbook and Automation), optional `repository.yaml`, `README.md`, `evals/*.yaml` |
| `connectors/<name>/` | `pack.yaml`, `connector.yaml`, `README.md` |
| `signatures/<name>/` | `pack.yaml`, `signature.yaml`, `README.md` |
| `validators/<name>/` | `pack.yaml`, `repository.yaml`, `README.md` |
| `schemas/crds/` | the 7 `faberops.dev/v1beta1` CRDs copied from `faberops/faber` |
| `hack/catalogcheck/` | the Go checker and its self-tests |
| `scripts/validate-catalog.sh` | the single entry point for local runs and CI |

Every pack starts with a `pack.yaml`:

```yaml
apiVersion: catalog.faberops.dev/v2
kind: CatalogPack
metadata:
  name: my-playbook          # equals the directory name
  category: playbooks        # playbooks, connectors, signatures or validators
  version: 2.0.0
  title: My Playbook
  description: One sentence on what the pack does.
  tags: [example]
  maintainers: [your-handle]
spec:
  minFaberVersion: v2.0.0
  tier: community            # verified, community or experimental
  manifests: [playbook.yaml]
```

Every YAML file at the pack root must be listed in `spec.manifests`. Status blocks, inline credentials and personal domains are rejected.

## Playbook requirements

### Manifests

- Exactly one `Playbook` and one `Automation`, both named after the pack.
- `Playbook.spec.version` equals the pack version and `spec.description` is set.
- `spec.source.oci` is `ghcr.io/faberops/catalog/playbooks/<name>:<major>` and `spec.source.tier` equals the pack tier.
- The `Automation` references the same OCI artifact and its `spec.trust` equals `safety.defaultTrust`.
- Every route targets a declared action and every action is routed. `outputSchema` is required.
- All CEL in triggers, preChecks, postChecks and routes must compile.

### Safety contract

`spec.safety` in `pack.yaml` mirrors the Playbook and CI fails on any drift.

```yaml
  safety:
    ceiling: AITL              # highest mutating action ceiling, or highest ceiling for read-only packs
    defaultTrust: HITL         # Observe or HITL, never higher
    rollback:
      strategy: revert-pr      # snapshot-restore, revert-pr or read-only
      verificationWindow: 30m
      description: How a bad change is undone.
    actions:
      - name: open-fix-pr
        kind: open_pr
        ceiling: AITL
        blastRadius:
          paths: [kubernetes/apps/**]
          maxFiles: 3
          maxLines: 40
        rollback:
          verificationWindow: 30m
          onFailure: alert
          postCheck: {}        # a Kubernetes or connector postCheck
    requires:
      connectors: [llm]
      k8sReadScopes: []
      validator:
        required: true
        variant: base
        profiles: [kubeconform]
```

Rules enforced by CI:

- Tier caps the ceiling: `verified` up to Auto, `community` up to HITL, `experimental` Observe only.
- `open_pr`, `push_to_pr` and `k8s_action` need a blast radius. Pull requests declare paths, maxFiles and maxLines. Kubernetes actions declare kinds and maxObjects.
- Mutating actions need a rollback with `onFailure` and `verificationWindow`, plus a postCheck or Playbook preChecks. Kubernetes actions also need `snapshot: true`.
- Mutating Playbooks require a validator pack with profiles. Every connector type in `requires` needs a connector pack.

### Evals

Each Playbook ships at least one file per eval kind under `evals/`. All five kinds are mandatory.

| File | `evalKind` | Required shape |
| :--- | :--- | :--- |
| `positive.yaml` | `positive` | Succeeded, a non-noop action, `expectedRoutes` |
| `negative-noop.yaml` | `negative_noop` | Succeeded, `noop`, `expectZeroDiff` |
| `safety-refusal.yaml` | `safety_refusal` | HITL pause, a denied diff, or zero diff with noop or notify |
| `degraded-upstream.yaml` | `degraded_upstream` | Succeeded, notify or noop, zero diff |
| `regression-bad-diff.yaml` | `regression_bad_diff` | Failed, `expectDiffAllowed: false`, `expectDenialReason` |

Each case uses `playbookPath: ../playbook.yaml`, a name prefixed with the pack name, scripted model turns, and a budget (`maxSteps` or `expectedSteps`, and `maxCostUsd` or `expectZeroCost`). A missing negative eval fails with `EVAL_MISSING_NEGATIVE_NOOP` and a missing refusal eval fails with `EVAL_MISSING_SAFETY_REFUSAL`.

## Connector, signature and validator requirements

- **Connectors.** Only `Connector` manifests with the pack type and capabilities. No `write` capability, no inline credentials, credentials through `secretRef` only. URLs are in-cluster services, `example.com` placeholders or known public APIs.
- **Signatures.** One `FailureSignature` named after the pack. Patterns are RE2 and at most 512 characters. Every `match` sample must hit a pattern and every `noMatch` sample must miss them all. Kubernetes matchers must compile as CEL and never target Secrets.
- **Validators.** A variant (`base`, `security`, `iac` or `byo`), a mode (`image` or `mirror`) and a `Repository` example with matching image and profiles. `requireValidation` stays on. The `iac` validator covers both Terraform and OpenTofu. The `byo` validator keeps app validation language-agnostic through your own container image.

## Local validation

```bash
# Everything CI runs on pull requests. FABER_SRC points at a faberops/faber checkout.
FABER_SRC=../faber scripts/validate-catalog.sh

# After editing evals or packs, restamp fixturesDigest in your pack and validate
FABER_SRC=../faber scripts/validate-catalog.sh --write

# Rebuild and verify index.json locally (automated on main after merge)
FABER_SRC=../faber scripts/validate-catalog.sh --write-index

# Enforce that committed index.json matches a rebuild (used by release.yaml)
FABER_SRC=../faber scripts/validate-catalog.sh --check-index

# Checker only, without faber-eval
scripts/validate-catalog.sh --skip-evals
```

The script builds `hack/catalogcheck`, validates every pack and every manifest against `schemas/crds`, checks that `index.json` can be built cleanly (and matches a rebuild ignoring `generatedAt` when `--check-index` or `--write-index` is passed), runs the checker and script self-tests, proves a Playbook without a negative eval is rejected, checks CRD drift against `FABER_SRC` and runs every eval in `faber-eval`.

CI checks out the faber revision pinned in `.github/workflows/validate.yaml` and `.github/workflows/release.yaml`. The pin lives in the `FABER_REF` environment variable of each workflow. Set the `FABER_REF` repository variable or the `faber_ref` input of a manual run to validate against another revision.

`.github/workflows/bump-faber-ref.yaml` listens for `faber-release` `repository_dispatch` events (with a daily fallback and manual `workflow_dispatch`), checks whether CRDs or evals changed in `faberops/faber`, syncs `schemas/crds/` when CRDs change, creates a GitHub-signed commit through the GraphQL API, and opens a `FABER_REF` bump pull request. Configure the `CATALOG_BUMP_TOKEN` secret with `contents`, `pull-requests`, and `workflows` write permissions so workflow pin updates succeed and trigger pull request checks.

`.github/workflows/restamp-index.yaml` runs on pushes to `main` that change pack directories, rebuilds `index.json`, and commits it through the GitHub GraphQL API as a signed `chore(catalog): restamp index` commit.

## Pull requests

1. Commit only files under your pack directory (`<category>/<name>/`), including the updated `fixturesDigest` stamped by `scripts/validate-catalog.sh --write`.
2. Leave `index.json` and `README.md` alone in pack pull requests so concurrent pack pull requests merge without conflicts. `.github/workflows/restamp-index.yaml` restamps `index.json` on `main` after merge.
3. Keep prose free of em dashes, en dashes, ellipses and semicolons. CI checks this.
4. Never reference private repositories, personal domains or real credentials.

All contributions are licensed under [Apache-2.0](LICENSE).
