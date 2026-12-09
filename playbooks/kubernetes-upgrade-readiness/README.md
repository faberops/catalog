# Self-Managed Kubernetes Upgrade Readiness Auditor

Read-only audit of self-managed Talos, kubeadm, k3s and RKE2 clusters ahead of a minor Kubernetes upgrade. Compiles one operator brief with every blocker and its fix before an upgrade starts.

## What it checks

- **Blocking PodDisruptionBudgets**: PDBs with `disruptionsAllowed == 0` that prevent node drains during control-plane or worker upgrades.
- **Removed APIs in repository manifests**: Git manifests using API versions removed in or before `targetVersion`. Because Helm release storage lives in Secrets and Faber never reads Secrets, removed APIs inside Helm releases are reported from rendered manifests in the repository, and human-run cleanup such as `helm mapkubeapis` is proposed rather than executed.
- **Fail-closed admission webhooks with no ready endpoints**: `ValidatingWebhookConfiguration` or `MutatingWebhookConfiguration` entries with `failurePolicy: Fail` whose backing Service has zero ready endpoints.
- **Kubelet version skew**: nodes whose `kubeletVersion` falls outside the supported Kubernetes version skew policy for the target minor version.

## Safety Contract

- **Default trust**: `Observe` (ceiling `Auto`)
- **Rollback strategy**: `read-only`
- **Limits**: `maxSteps: 20`, `maxCostUsd: 0.08`, `timeout: 4m`
- **Boundaries**: Never reads Secrets, never runs upgrade or shell commands, never modifies repository files, never changes IAM or RBAC, never deletes volumes or data, and never scales workloads cluster-wide.

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `post-brief` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource:

| Parameter | Default | Description |
| --- | --- | --- |
| `targetVersion` | `1.32` | Target Kubernetes minor version for deprecation and kubelet skew checks |
| `clusterDistribution` | `auto` | Self-managed distribution (`auto`, `talos`, `kubeadm`, `k3s`, or `rke2`) |
| `manifestPaths` | `kubernetes/**` | Glob of rendered Git manifests to inspect for removed Kubernetes APIs |

## Install

```bash
faberctl catalog install playbooks/kubernetes-upgrade-readiness --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
