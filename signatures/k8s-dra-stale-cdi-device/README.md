# Kubernetes DRA Stale CDI Device Signature

Matches GPU and accelerator pods failing in `CreateContainerError` with `CDI device injection failed` and `unresolvable CDI devices` across AMD (`gpu.amd.com`, `k8s.gpu.amd.com`), NVIDIA (`gpu.nvidia.com`), Intel (`gpu.intel.com`) and generic Kubernetes DRA drivers.

- Sources: `alertmanager`, `kubernetes`, `loki`, `prometheus`, `victorialogs`
- Log patterns: 2 RE2 expressions, proven by the `samples.match` and `samples.noMatch` lines that catalog CI replays
- Ready queries: `victorialogs`, `loki`, `promql`

## Kubernetes matchers

- `v1` `Pod`: matches pods referencing `spec.resourceClaims` whose container waiting reason is `CreateContainerError`
- `v1` `Event`: matches kubelet `Warning` `Failed` events reporting `CDI device injection failed` and `unresolvable CDI devices`

Comparing `ResourceClaim` and `ResourceSlice` creation timestamps spans two objects and is performed by the `dra-gpu-cdi-triage` playbook.

## Use from a Playbook

Reference the pack by name from a connector trigger:

```yaml
triggers:
  - name: signature-hit
    connector:
      connectorType: loki
      signaturePack: k8s-dra-stale-cdi-device
      window: 10m
      minMatches: 1
```

Signatures only describe what to look for. They never grant a Playbook any permission or action.
