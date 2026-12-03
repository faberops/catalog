# GKE Config Connector Drift and Reconciliation Fixer

Diagnoses unready GKE Config Connector (cnrm.cloud.google.com) resources such as StorageBucket, SQLInstance, PubSubTopic, and IAMPolicyMember, opening small HITL GitOps pull requests to repair schema, reference, and immutable-field errors.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-gke-config-connector-fixer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `cnrm-system,platform` | Comma-separated namespaces containing Config Connector manifests |
| `allowDestructiveRecreate` | `false` | Never propose deletion or destructive recreate of stateful GCP resources |
| `maxResourcesPerPR` | `1` | Maximum number of Config Connector resources repaired per pull request |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/gke-config-connector-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
