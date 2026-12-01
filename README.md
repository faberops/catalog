# FaberOps Official Catalog

Official Apache-2.0 catalog of curated, eval-verified **Inputs**, **Tools**, **Outputs**, and **Recipes** for [Faber](https://github.com/faberops/faber).

Published as keyless Cosign-signed OCI artifacts at `oci://ghcr.io/faberops/catalog`.

## Consume the Catalog

### 1. CLI (`faberctl catalog`)

Search, inspect, and render pure declarative GitOps YAML with pinned digest provenance and exact Helm RBAC deltas:

```bash
# Search packs across the embedded core and official OCI catalog
faberctl catalog search postgres --source oci://ghcr.io/faberops/catalog:v1

# Inspect parameters, trust mode, RBAC delta, and template preview
faberctl catalog inspect recipes/silent-db-pool-healer --source oci://ghcr.io/faberops/catalog:v1

# Render declarative YAML into your GitOps repository (never applies without --apply)
faberctl catalog install recipes/silent-db-pool-healer \
  --source oci://ghcr.io/faberops/catalog:v1 \
  --set targetNamespace=billing \
  --set appLabel=invoicer \
  --set databaseNamespace=database \
  --out-dir ./kubernetes/apps/faber/config

# Inspect and apply upstream pack updates
faberctl catalog diff ./kubernetes/apps/faber/config --source oci://ghcr.io/faberops/catalog:v1
faberctl catalog upgrade ./kubernetes/apps/faber/config --source oci://ghcr.io/faberops/catalog:v1
```

### 2. Flux `OCIRepository`

Subscribe directly to the signed OCI catalog artifact with keyless Cosign verification:

```yaml
apiVersion: source.toolkit.fluxcd.io/v1beta2
kind: OCIRepository
metadata:
  name: faberops-catalog
  namespace: flux-system
spec:
  interval: 1h
  url: oci://ghcr.io/faberops/catalog
  ref:
    semver: "^1.0.0"
  verify:
    provider: cosign
    matchOIDCIdentity:
      - issuer: "^https://token.actions.githubusercontent.com$"
        subject: "^https://github.com/faberops/catalog/.github/workflows/release.yaml@refs/tags/v.*$"
```

### 3. Faber Web GUI Catalog Browser

Enable the 4-tab Catalog Browser in the Faber operator via CLI flag or Helm values:

```bash
faber-controller --catalog-source=oci://ghcr.io/faberops/catalog:v1
```

Or in Helm `values.yaml`:

```yaml
catalog:
  sources:
    - oci://ghcr.io/faberops/catalog:v1
  refreshInterval: 15m
```

## Catalog Contents (37 Packs)

### Inputs (`inputs/`)

| Pack | Tier | Description |
| :--- | :--- | :--- |
| `inputs/trivy-vulnerability-watch` | `readonly` | Watches Trivy `VulnerabilityReport` CRDs for fixable CRITICAL and HIGH CVEs |
| `inputs/trivy-configaudit-watch` | `readonly` | Watches Trivy `ConfigAuditReport` CRDs for posture regressions |
| `inputs/cve-advisory-feed` | `readonly` | Cursor-tracked HTTP poll for OSV, GHSA, or NVD CVE disclosures |
| `inputs/db-pool-logs` | `readonly` | Watches pod logs using the `db-pool-exhausted` signature pack |
| `inputs/redis-failover-logs` | `readonly` | Watches pod logs using the `redis-readonly-failover` signature pack |
| `inputs/flux-v2-watch` | `readonly` | Watches Flux `Kustomization` and `HelmRelease` `Ready=False` transitions |
| `inputs/argocd-watch` | `readonly` | Watches Argo CD `Application` `Degraded` or `OutOfSync` transitions |
| `inputs/prometheus-slo` | `readonly` | Polls Prometheus for sustained SLO error-budget burn breaches |
| `inputs/gatus-probe` | `readonly` | Receives Gatus webhook alerts with a zero-cost HTTP health preCheck |

### Tools (`tools/`)

| Pack | Tier | Description |
| :--- | :--- | :--- |
| `tools/observability-victoria` | `readonly` | VictoriaLogs MCP, Prometheus MCP, and read-only pod and event scopes |
| `tools/observability-loki` | `readonly` | Grafana Loki MCP, Prometheus MCP, and read-only pod and event scopes |
| `tools/k8s-flux-readonly` | `readonly` | Read-only pods, events, workloads, and Flux CRDs |
| `tools/k8s-argocd-readonly` | `readonly` | Read-only pods, events, workloads, and Argo CD CRDs |
| `tools/k8s-security-posture` | `readonly` | Read-only Trivy reports, Ingress, HTTPRoute, NetworkPolicy, and OCI tag tools |
| `tools/sandbox-kubeconform` | `gitops-pr` | Zero-egress `base` sandbox with offline `kubeconform` validation |
| `tools/sandbox-trivy-config` | `gitops-pr` | Zero-egress `security` sandbox with offline Trivy config, Kyverno, and Pluto |
| `tools/sandbox-helm-kustomize` | `gitops-pr` | Zero-egress `base` sandbox with offline Helm and Kustomize rendering |
| `tools/sandbox-opentofu` | `gitops-pr` | Zero-egress `iac` sandbox with offline OpenTofu and TFLint validation |

### Outputs (`outputs/`)

| Pack | Tier | Default Trust | Description |
| :--- | :--- | :--- | :--- |
| `outputs/gitops-draft-pr` | `gitops-pr` | `HITL` | Draft pull requests with PR comments and deduplicated triage issues |
| `outputs/gitops-automerge-pr` | `gitops-pr` | `HITL` | Non-draft auto-merge PRs with weekend change-freeze downgrade |
| `outputs/k8s-safe-restart` | `rw` | `HITL` | Bounded `rollout-restart` with `postCheck` rollback and demotion |
| `outputs/k8s-safe-scale` | `rw` | `HITL` | Replica-bounded `scale` with `postCheck` rollback and demotion |
| `outputs/notify-matrix` | `readonly` | `Observe` | Matrix room notifications via Client-Server v3 API |
| `outputs/notify-slack` | `readonly` | `Observe` | Slack incoming webhook notifications |
| `outputs/webhook-jira` | `readonly` | `Observe` | HMAC-signed CloudEvents webhook for Jira Automation |
| `outputs/webhook-linear` | `readonly` | `Observe` | HMAC-signed CloudEvents webhook for Linear intake |
| `outputs/security-issue-triage` | `gitops-pr` | `HITL` | Deduplicated security issues and draft remediation PRs |

### Recipes (`recipes/`)

| Pack | Tier | Default Trust | Description |
| :--- | :--- | :--- | :--- |
| `recipes/trivy-cve-remediator` | `gitops-pr` | `HITL` | Blast-radius-aware Trivy CVE remediation PRs or security issues |
| `recipes/cis-configaudit-fixer` | `gitops-pr` | `HITL` | Pod `securityContext` hardening PRs for `ConfigAuditReport` findings |
| `recipes/cert-and-secret-watch` | `readonly` | `Observe` | Daily read-only audit of cert-manager Certificates and ExternalSecrets |
| `recipes/flux-failure-fixer` | `gitops-pr` | `HITL` | Diagnoses Flux `Ready=False` failures and opens validated fix PRs |
| `recipes/argocd-sync-fixer` | `gitops-pr` | `HITL` | Diagnoses Argo CD `Degraded` or `OutOfSync` apps and opens fix PRs |
| `recipes/ops-hygiene` | `gitops-pr` | `HITL` | Weekly expired Alertmanager silence and manifest hygiene cleanup |
| `recipes/renovate-cochange-fixer` | `gitops-pr` | `HITL` | Repairs schema or Helm values co-changes on failing Renovate PRs |
| `recipes/silent-db-pool-healer` | `rw` | `HITL` | Heals wedged DB connection pools after verifying DB health first |
| `recipes/redis-failover-healer` | `rw` | `HITL` | Heals stale Redis replica clients after verifying Redis health first |
| `recipes/slo-burn-triage` | `readonly` | `Observe` | Correlates fast SLO burn rate alerts into a concise root-cause brief |

## Security Invariants

- **Declarative only**: packs contain only `faberops.dev/v1alpha1` YAML CRDs, CEL predicates, RE2 regexes, and offline eval fixtures.
- **No Secret access**: read and write RBAC rules never request Kubernetes `Secret` objects or wildcard permissions.
- **Safe-by-default trust mode**: every `tier: rw` pack defaults to `Observe` or `HITL` (never `AITL` or `Auto`) and ships a negative do-not-act safety eval fixture.
- **Signed releases**: tagged OCI bundles are keyless Cosign-signed from GitHub Actions.

## Contributing and License

See [CONTRIBUTING.md](CONTRIBUTING.md) to add or improve packs. Licensed under [Apache-2.0](LICENSE).
