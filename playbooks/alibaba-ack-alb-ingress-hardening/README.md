# Alibaba Cloud ACK ALB Ingress and AlbConfig Hardener

Audits ACK ALB Ingress Controller AlbConfig and Ingress resources for weak TLS cipher policies, missing HTTPS redirect, and missing health check tuning, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-alibaba-ack-alb-ingress-hardening-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `tlsSecurityPolicyId` | `tls_cipher_policy_1_2_strict_with_1_3` | Alibaba Cloud ALB TLS security policy enforcing TLS 1.3 and strict TLS 1.2 ciphers |
| `targetNamespaces` | `edge,apps` | Comma-separated namespaces containing ACK ALB Ingress resources |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/alibaba-ack-alb-ingress-hardening --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
