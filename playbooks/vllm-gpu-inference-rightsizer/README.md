# vLLM GPU Inference KV-Cache and Startup Probe Auditor

Read-only audit of vLLM GPU inference Deployments, HorizontalPodAutoscalers, and GPU pods flagging premature liveness kills during model weight loading, missing /dev/shm sizing for tensor parallelism, and suboptimal gpu-memory-utilization or replica bounds.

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
| `inferenceNamespaces` | `ai,inference` | Comma-separated namespaces hosting vLLM GPU inference workloads |
| `minStartupProbeSeconds` | `300` | Minimum startupProbe budget in seconds for cold model weight downloads and CUDA graph capture |
| `targetGpuMemoryUtilization` | `0.90` | Recommended vLLM --gpu-memory-utilization ceiling balancing KV-cache throughput and OOM safety |

## Install

```bash
faberctl catalog install playbooks/vllm-gpu-inference-rightsizer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
