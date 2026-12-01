# Contributing to the FaberOps Catalog

Contributions of new **Inputs**, **Tools**, **Outputs**, and **Recipes** are welcome under the repository's [Apache-2.0](LICENSE) license.

## Repository Layout

```text
inputs/<pack-name>/
  pack.yaml
  template.yaml
  README.md
tools/<pack-name>/
  pack.yaml
  template.yaml
  README.md
outputs/<pack-name>/
  pack.yaml
  template.yaml
  README.md
recipes/<pack-name>/
  pack.yaml
  template.yaml
  README.md
  evals/
    healthy-noop.yaml
    trigger-case.yaml
index.json
```

## Pack Requirements

1. **Valid metadata (`pack.yaml`)**:
   - `apiVersion: catalog.faberops.dev/v1alpha1` and `kind: CatalogPack`.
   - `metadata.name` must be lowercase DNS-1123 kebab-case matching the directory name.
   - `metadata.category` must match the parent directory (`inputs`, `tools`, `outputs`, or `recipes`).
   - `metadata.version` must be strict SemVer (for example `1.0.0`).
   - Declare every `{{ .param }}` placeholder used by `template.yaml` under `spec.parameters`.
   - Declare minimal `spec.requiredRBAC` with zero wildcard (`*`) entries and zero Kubernetes `Secret` access.
2. **Valid Faber CRDs (`template.yaml`)**:
   - Only `faberops.dev/v1alpha1` CRDs are allowed (`PolicyTemplate`, `MaintenancePolicy`, `ToolProfile`, `ActionProfile`, `NotificationProfile`, `ModelProfile`, `GitOpsRepository`, `TargetCluster`).
   - Every document must pass strict OpenAPI v3 schema validation, unknown-field pruning, CEL `XValidation` rules, and RE2 regex compilation.
3. **Safe-by-default write packs (`tier: rw`)**:
   - Every `tier: rw` pack must set `spec.defaultTrustMode` to `Observe` or `HITL` (never `AITL` or `Auto`).
   - Templates for `tier: rw` packs must not set `trustMode: AITL` or `trustMode: Auto` on the policy, action profile, or routes.
   - Every `tier: rw` recipe must include at least three offline eval fixtures under `evals/`:
     - A healthy `noop` case (short-circuiting at zero cost or returning `noop`).
     - A real trigger case exercising the remediation path under `HITL`.
     - A negative do-not-act safety fixture proving the recipe refuses to mutate when the wrong layer is broken (for example refusing to restart an app when its upstream database is down).
4. **Public hygiene**:
   - Never commit secrets, bearer tokens, private keys, internal corporate domains, or personal email addresses. Use `secretRef` and example placeholder domains (`example.com`).

## Local Validation Workflow

Run all checks locally before opening a pull request:

```bash
# 1. Validate every pack against CRD OpenAPI+CEL schemas, RBAC rules, secret scans, and RW safety invariants
faberctl catalog validate .

# 2. Execute all offline golden eval fixtures across recipes/*/evals/
faberctl catalog test .

# 3. Regenerate the deterministic root index.json
faberctl catalog build . --name catalog --out-index index.json
```

Pull requests must pass `.github/workflows/validate.yaml` with zero validation errors, 100% passing evals, and an up-to-date `index.json`.
