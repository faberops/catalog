# GKE Cloud SQL Auth Proxy and Secret Manager CSI Migrator

Audits GKE workloads running legacy Cloud SQL Auth Proxy v1 sidecars or static database credential env vars, opening small HITL GitOps pull requests to upgrade to Cloud SQL Auth Proxy v2 native sidecars with IAM authentication and Secret Manager CSI.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-gke-cloudsql-secret-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `proxyImage` | `gcr.io/cloud-sql-connectors/cloud-sql-proxy:2.14.2` | Target Cloud SQL Auth Proxy v2 container image |
| `enableAutoIamAuthn` | `true` | Pass --auto-iam-authn and --structured-logs to Cloud SQL Auth Proxy v2 |
| `targetNamespaces` | `apps,payments` | Comma-separated namespaces to audit for legacy Cloud SQL sidecars |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/gke-cloudsql-secret-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
