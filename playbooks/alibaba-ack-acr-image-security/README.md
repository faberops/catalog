# Alibaba Cloud ACR Enterprise Image Digest and VPC Pull Hardener

Audits ACK workloads pulling mutable container tags or public internet ACR endpoints instead of VPC-private ACR Enterprise endpoints pinned by immutable sha256 digests, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-alibaba-ack-acr-image-security-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `apps,payments` | Comma-separated namespaces scanned for ACR VPC endpoint and digest compliance |
| `acrVpcRegistryHost` | `registry-vpc.eu-central-1.aliyuncs.com` | Private VPC Alibaba Cloud Container Registry host replacing public internet endpoints |
| `requireImagePullPolicyIfNotPresent` | `true` | Enforce IfNotPresent pull policy on digest-pinned ACR images |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/alibaba-ack-acr-image-security --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
