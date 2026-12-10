# FaberOps Catalog

[Catalog explorer](https://faberops.dev/catalog/) · [Benchmarks](https://faberops.dev/benchmarks/) · [Live Proba demo](https://demo.faberops.dev) · [Post-quantum TLS guide](https://faberops.dev/pqc/) · [Faber operator](https://github.com/faberops/faber) · [Docs](https://faberops.dev/docs/)

The official Apache-2.0 catalog for **Faber by FaberOps**. It holds eval-verified Playbooks plus the Connectors, Failure Signatures and Validators they build on across Core Kubernetes and GitOps, Security and Supply Chain, Observability and FinOps, Databases and Messaging, App Delivery and Edge, AWS EKS, Google Cloud GKE, Microsoft Azure AKS, Alibaba Cloud ACK, European sovereign and independent clouds, OpenShift, and Rancher Fleet.

Every manifest is a `faberops.dev/v1beta1` resource and validates against the real OpenAPI and CEL schemas of the seven Faber CRDs. Releases ship as keyless Cosign-signed OCI artifacts at `oci://ghcr.io/faberops/catalog`.

## Layout

Categories map 1:1 to the Faber domain model and the four tabs of the catalog browser. Browse all packs and live counts in the [Catalog explorer](https://faberops.dev/catalog/) or inspect `index.json`.

| Directory | Holds |
| :--- | :--- |
| `playbooks/` | a `Playbook` plus a parameterized `Automation` template, a safety contract and five offline evals |
| `connectors/` | reusable `Connector` definitions, read-only or notify by default |
| `signatures/` | log, metric, flow and Kubernetes failure patterns with replayed samples |
| `validators/` | zero-egress sandbox images and a `Repository` example that binds them |

```text
playbooks/<name>/
  pack.yaml          metadata, dependsOn, safety contract, eval list
  playbook.yaml      Playbook and Automation (faberops.dev/v1beta1)
  README.md
  evals/
    positive.yaml
    negative-noop.yaml
    safety-refusal.yaml
    degraded-upstream.yaml
    regression-bad-diff.yaml
connectors/<name>/    pack.yaml, connector.yaml, README.md
signatures/<name>/    pack.yaml, signature.yaml, README.md
validators/<name>/    pack.yaml, repository.yaml, README.md
schemas/crds/         the 7 faberops.dev/v1beta1 CRDs used for validation
index.json            generated on main after merge, verified on release
```

## Categories

- **Playbooks (`playbooks/`).** Ceiling is the highest trust any action can ever reach. Faber installs every Playbook at its default trust (Observe or HITL), and only earned trust under a `TrustPolicy` moves it up toward the ceiling. Every mutating Playbook ships with universal GitOps, IaC, or App repository path globs and `repoLayout: auto` defaults so teams can install packs without editing `blastRadius.paths`.
- **Connectors (`connectors/`).** Reusable read-only and notification connectors referencing credentials through `secretRef` only, never inline credentials or write capabilities by default.
- **Failure signatures (`signatures/`).** RE2 and Kubernetes CEL failure matchers with replayed `match` and `noMatch` samples that never target Secrets.
- **Validators (`validators/`).** Zero-egress sandbox images bound through `Repository` examples. Infrastructure as code covers both Terraform and OpenTofu through the `iac` image. Application code stays language-agnostic: the `app-container-byo` validator runs your own container image, so Java, C/C++, Rust, Go, Python, Node and .NET projects all validate the same way.

For the full searchable catalog, category counts, safety contracts and offline evals, use the [Catalog explorer](https://faberops.dev/catalog/) or `index.json`.

## Consume the catalog

### CLI

```bash
faberctl catalog search flux --source oci://ghcr.io/faberops/catalog:v2
faberctl catalog inspect playbooks/flux-failure-fixer --source oci://ghcr.io/faberops/catalog:v2
faberctl catalog install playbooks/flux-failure-fixer \
  --source oci://ghcr.io/faberops/catalog:v2 \
  --out-dir ./kubernetes/apps/faber/automations
```

### Flux `OCIRepository`

```yaml
apiVersion: source.toolkit.fluxcd.io/v1
kind: OCIRepository
metadata:
  name: faberops-catalog
  namespace: flux-system
spec:
  interval: 1h
  url: oci://ghcr.io/faberops/catalog
  ref:
    semver: "^2.0.0"
  verify:
    provider: cosign
    matchOIDCIdentity:
      - issuer: "^https://token.actions.githubusercontent.com$"
        subject: "^https://github.com/faberops/catalog/.github/workflows/release.yaml@refs/tags/v.*$"
```

### Faber controller

```yaml
catalog:
  sources:
    - oci://ghcr.io/faberops/catalog:v2
  refreshInterval: 15m
```

## Validate locally

```bash
# Everything CI runs on pull requests. FABER_SRC points at a faberops/faber checkout for faber-eval and CRD drift.
FABER_SRC=../faber scripts/validate-catalog.sh

# After editing evals or packs, restamp fixturesDigest in your pack and validate
FABER_SRC=../faber scripts/validate-catalog.sh --write

# Rebuild and verify index.json locally (restamped automatically on main after merge)
FABER_SRC=../faber scripts/validate-catalog.sh --write-index
```

CI (`.github/workflows/validate.yaml`) fails a pull request when:

- a Playbook pack has no valid safety contract (ceiling, blast radius, rollback, requires) or the contract drifts from `playbook.yaml`
- any of the five eval kinds is missing or has the wrong shape, with explicit `EVAL_MISSING_NEGATIVE_NOOP` and `EVAL_MISSING_SAFETY_REFUSAL` failures
- any eval fails in `faber-eval`
- any manifest fails the `faberops.dev/v1beta1` OpenAPI or CEL rules
- `index.json` cannot be built from the current packs

After a pack pull request merges to `main`, `.github/workflows/restamp-index.yaml` rebuilds `index.json` and commits it through the GitHub API with a signed commit. Tagged releases in `.github/workflows/release.yaml` pass `--check-index` to verify `index.json` matches a rebuild before publishing.

Self-tests in `hack/catalogcheck` and in the script prove each of those rejections, including a Playbook with its negative eval removed.

## Security invariants

- **Declarative only.** Packs hold `faberops.dev/v1beta1` YAML, CEL, RE2 patterns and offline fixtures. No code runs from a pack.
- **No Secret access.** Read scopes never include Secrets, connectors reference credentials through `secretRef` only, and no connector grants `write` by default.
- **Safe defaults.** Default trust is Observe or HITL. Read-only briefs may reach Auto, writes are capped by their action ceiling and tier.
- **Hard diff gate.** Every pull request passes deny paths, size caps, secret scanning and a zero-egress sandbox validation before it opens.
- **Signed releases.** Tagged OCI bundles are keyless Cosign-signed from GitHub Actions.

## Ecosystem

<p>
  <a href="https://www.nvidia.com/en-us/startups/">
    <img src="https://raw.githubusercontent.com/faberops/.github/main/profile/nvidia-inception-program-badge.svg" alt="NVIDIA Inception Program" width="184" />
  </a>
</p>

FaberOps is a member of **NVIDIA Inception**. Playbooks from this catalog are benchmarked across open-weights and proprietary models in our [288-run live Kubernetes ops benchmark](https://faberops.dev/benchmarks/).

## Contributing and license

See [CONTRIBUTING.md](CONTRIBUTING.md). Licensed under [Apache-2.0](LICENSE).

---

<sub>Built in the EU. NVIDIA, the NVIDIA logo, and NVIDIA Inception are trademarks and/or registered trademarks of NVIDIA Corporation in the U.S. and other countries.</sub>
