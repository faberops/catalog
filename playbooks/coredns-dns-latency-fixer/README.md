# CoreDNS Cache, Loop Guard and Autoscaling Latency Fixer

Audits CoreDNS Corefile ConfigMaps and HPA manifests for missing negative caching, missing max_concurrent caps, and single-replica DNS bottlenecks, opening small HITL pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-coredns-dns-latency-fixer-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `dnsNamespace` | `kube-system` | Namespace hosting CoreDNS Deployment and ConfigMap |
| `cacheSuccessTtl` | `30` | Default CoreDNS positive cache TTL in seconds |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/coredns-dns-latency-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
