# Kubernetes DRA Stale CDI Device

`signatures/k8s-dra-stale-cdi-device` matches Kubernetes pods using Dynamic Resource Allocation (DRA) that fail container creation with both `CDI device injection failed` and `unresolvable CDI devices`.

## What it matches

- Kubernetes `Pod` objects referencing `spec.resourceClaims` with a container in `CreateContainerError` whose waiting message contains both `CDI device injection failed` and `unresolvable CDI devices`.
- Kubernetes `Warning` `Failed` `Event` objects whose message contains both `CDI device injection failed` and `unresolvable CDI devices`.
- Log entries in Loki and VictoriaLogs containing both CDI failure phrases across AMD (`gpu.amd.com`, `k8s.gpu.amd.com`), NVIDIA (`gpu.nvidia.com`), Intel (`gpu.intel.com`) and generic DRA drivers.

Waiting-reason-only signals such as `kube_pod_container_status_waiting_reason{reason="CreateContainerError"}` or `KubePodNotReady` alerts cannot distinguish CDI failures from missing ConfigMaps or Secrets. Treat them as triage candidates for the playbook rather than standalone signature matches.

## What it does not match

- `CreateContainerError` caused by missing ConfigMaps or Secrets.
- Image pull failures (`ErrImagePull` or `ImagePullBackOff`).
- Partial log lines missing `CDI device injection failed`.
- Normal container start events.

## Timestamp correlation

Comparing a pod's `ResourceClaim` `creationTimestamp` against the node's current `ResourceSlice` `creationTimestamp` spans two Kubernetes objects and is performed by the `dra-gpu-cdi-triage` playbook.
