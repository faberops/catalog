# Strimzi Kafka Topic Retention, ISR and Storage Hygiene

Audits Strimzi Kafka clusters and KafkaTopic resources for single-replica topics lacking min.insync.replicas durability, unbounded retention.bytes risking broker disk full outages, and missing deleteClaim protection, opening small HITL GitOps pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-kafka-strimzi-cluster-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 65 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `kafka,streaming` | Comma-separated namespaces containing Strimzi Kafka and KafkaTopic resources |
| `defaultMinInsyncReplicas` | `2` | Minimum min.insync.replicas enforced on production replicated KafkaTopics |
| `defaultRetentionMs` | `604800000` | Default 7-day retention.ms ceiling preventing unbounded broker disk exhaustion |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/kafka-strimzi-cluster-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
