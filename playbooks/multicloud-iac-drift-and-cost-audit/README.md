# Multi-Cloud Terraform and OpenTofu Pinning and Cost Tag Auditor

Audits cross-cloud OpenTofu and Terraform modules across AWS, GCP, Azure, Hetzner, Scaleway, and Cloudflare for unpinned provider version constraints and missing FinOps cost-center tags, opening small HITL pull requests validated in the zero-egress IaC sandbox.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-multicloud-iac-drift-and-cost-audit-pr` | `open_pr` | `HITL` | Universal IaC and GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetPaths` | `terraform,tofu,infra` | Comma-separated repository directories containing multi-cloud Terraform or OpenTofu code |
| `requiredCostTags` | `owner,environment,cost-center` | Comma-separated FinOps tags enforced on cloud provider default_tags or resource labels |
| `repoLayout` | `auto` | Repository layout detection mode (auto, terraform, opentofu, terragrunt, or gitops) |

## Install

```bash
faberctl catalog install playbooks/multicloud-iac-drift-and-cost-audit --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
