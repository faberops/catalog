# DRA GPU CDI Stale Device Triage

Diagnoses GPU pods failing in `CreateContainerError` with `CDI device injection failed` and `unresolvable CDI devices` when a pod's `ResourceClaim` predates the node's current `ResourceSlice` after a DRA kubelet plugin restart.

## What it does

- Reads failing `Pod` status and `ownerReferences`, kubelet `Warning` events, `ResourceClaim` and `ResourceSlice` creation timestamps, and the DRA kubelet plugin `DaemonSet`.
- Checks backing `Service`, `EndpointSlice`, `HTTPRoute` and `Ingress` resources to flag user-facing routes with zero ready endpoints.
- In `Observe` mode (default), posts a structured incident brief naming the stale claims, root-cause timeline, affected routes and one-line `kubectl delete pod` recovery commands for controller-managed pods (`ReplicaSet` or `StatefulSet`). Pods without a controller receive no delete command, and the brief explains why.
- In `HITL` mode, when the DRA driver `HelmRelease` or Argo CD `Application` in Git is outdated or missing CDI persistence settings, opens a validated pull request scoped strictly to the DRA driver manifest.

## Safety contract

- Default trust: `Observe`
- Ceiling: `HITL` (pull requests for DRA driver manifests require human approval, while the incident brief routes independently so `Observe` mode still posts the brief)
- Repository edits are capped at 1 file and 30 lines, restricted to `helmrelease.yaml` or `application.yaml` under DRA driver paths, and must preserve `HelmRelease` or `Application` manifest identity
- Never deletes pods, never modifies workload manifests, and never edits RBAC, ClusterRoles, namespaces or GPU limits
- Never reads `Secret` objects

## Requirements

- Connectors: `llm`, `slack`
- Validator: `base` (`kubeconform`)
- Companion signature: `k8s-dra-stale-cdi-device`
