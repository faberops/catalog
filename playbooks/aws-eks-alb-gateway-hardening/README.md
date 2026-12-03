# AWS Load Balancer Controller ALB Hardener

Audits AWS Load Balancer Controller Ingress and TargetGroupBinding resources for weak TLS policies, missing WAFv2 ACL attachment, insecure HTTP listeners without SSL redirect, and missing deregistration delay tuning, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-aws-eks-alb-gateway-hardening-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `sslPolicy` | `ELBSecurityPolicy-TLS13-1-2-Res-2021-06` | AWS ALB SSL security policy enforcing TLS 1.3 and strong TLS 1.2 ciphers |
| `wafAclArn` | `arn:aws:wafv2:eu-west-1:123456789012:regional/webacl/eks-prod-waf/00000000-0000-0000-0000-000000000001` | Regional AWS WAFv2 Web ACL ARN attached to internet-facing ALBs |
| `deregistrationDelaySec` | `30` | Target group deregistration_delay.timeout_seconds for zero-downtime pod drains |
| `targetNamespaces` | `edge,apps` | Comma-separated namespaces containing ALB Ingress resources |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/aws-eks-alb-gateway-hardening --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
