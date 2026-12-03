# AWS EKS VPC CNI Prefix Delegation and IP Exhaustion Remediator

Audits Amazon EKS VPC CNI aws-node configuration and ENIConfig custom networking manifests for disabled IPv4 prefix delegation or excessive warm IP hoarding, opening small HITL GitOps pull requests to prevent subnet IP exhaustion.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-aws-eks-vpc-cni-ip-exhaustion-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `enablePrefixDelegation` | `true` | Enable ENABLE_PREFIX_DELEGATION on aws-node to allocate /28 IPv4 prefixes per ENI |
| `warmPrefixTarget` | `1` | Number of warm /28 prefixes kept per node to balance launch latency against subnet usage |
| `minimumIpTarget` | `16` | Minimum warm IPv4 addresses maintained per node |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/aws-eks-vpc-cni-ip-exhaustion --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
