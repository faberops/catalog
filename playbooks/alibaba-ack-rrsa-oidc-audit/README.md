# Alibaba Cloud ACK RRSA OIDC Workload Identity Auditor

Audits Alibaba Cloud ACK workloads for missing RAM Roles for Service Accounts (RRSA) pod-identity labels, missing OIDC token expiration bounds, or unnecessary automountServiceAccountToken mounts, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-alibaba-ack-rrsa-oidc-audit-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,payments` | Comma-separated namespaces scanned for ACK RRSA OIDC compliance |
| `alibabaAccountId` | `1234567890123456` | Target Alibaba Cloud account UID used in least-privilege RAM role ARNs |
| `oidcTokenExpirationSec` | `3600` | Maximum projected OIDC token expirationSeconds for RRSA pods |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/alibaba-ack-rrsa-oidc-audit --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
