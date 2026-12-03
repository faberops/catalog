# GKE GPU and AI Inference Workload Triage

Read-only triage for stuck or failing GKE GPU and TPU inference pods, diagnosing accelerator taint mismatches, nvidia.com/gpu quota exhaustion, driver DaemonSet health, and CUDA OOM crashes with zero cluster mutations.

## Safety Contract

- **Default trust**: `Observe` (ceiling `Auto`)
- **Rollback strategy**: `read-only`
- **Limits**: `maxSteps: 20`, `maxCostUsd: 0.08`, `timeout: 4m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `post-brief` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `targetNamespaces` | `ai,ml-inference` | Comma-separated namespaces running GKE GPU or TPU workloads |
| `acceleratorResource` | `nvidia.com/gpu` | Extended resource name to inspect on pending pods and GPU nodes |

## Install

```bash
faberctl catalog install playbooks/gke-gpu-workload-triage --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
