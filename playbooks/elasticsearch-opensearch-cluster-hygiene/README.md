# Elasticsearch and OpenSearch Cluster JVM and Shard Hygiene

Audits ECK Elasticsearch manifests for missing JVM heap bounds, single-node production nodeSets, and disabled HTTP TLS, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-elasticsearch-opensearch-cluster-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 80 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `maxJvmHeapRatio` | `0.50` | Maximum JVM heap fraction of container memory limit |
| `enforceHttpTls` | `true` | Require HTTP TLS enabled on ECK Elasticsearch clusters |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/elasticsearch-opensearch-cluster-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
