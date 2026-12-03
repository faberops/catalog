# AWS Terraform and OpenTofu IAM, S3 and IMDSv2 Hardener

Audits OpenTofu and Terraform AWS infrastructure modules for S3 buckets missing public access blocks or KMS encryption, EC2 launch templates allowing IMDSv1, and wildcard IAM statements, opening small HITL pull requests validated in the zero-egress IaC sandbox.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-aws-terraform-iam-s3-hardening-pr` | `open_pr` | `HITL` | Universal IaC and GitOps paths, max 3 files, max 80 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetPaths` | `terraform/aws,infra/aws` | Comma-separated repository directories containing AWS Terraform or OpenTofu modules |
| `enforceImdsv2` | `true` | Require metadata_options http_tokens set to required on EC2 launch templates |
| `kmsKeyAlias` | `alias/aws/s3` | Default KMS key alias or ARN used when enabling S3 server-side encryption |
| `repoLayout` | `auto` | Repository layout detection mode (auto, terraform, opentofu, terragrunt, or gitops) |

## Install

```bash
faberctl catalog install playbooks/aws-terraform-iam-s3-hardening --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
