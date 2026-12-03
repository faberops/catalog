# Redis and Valkey Maxmemory Policy and Eviction Guardrails Fixer

Audits Redis and Valkey StatefulSet and ConfigMap manifests for missing maxmemory caps relative to container memory limits (preventing kernel OOMKill storms), unsafe noeviction policies on cache tiers, and missing AOF fsync hygiene, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-redis-valkey-memory-eviction-triage-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `cache,apps` | Comma-separated namespaces running Redis or Valkey StatefulSets |
| `maxmemoryHeadroomRatio` | `0.75` | Maximum fraction of container memory limit allocated to Redis or Valkey maxmemory |
| `cacheEvictionPolicy` | `allkeys-lru` | Recommended maxmemory-policy for ephemeral cache tiers |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/redis-valkey-memory-eviction-triage --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
