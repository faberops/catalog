# OpenShift SecurityContextConstraints Admission Denied

Matches OpenShift SCC admission denials where pods specify hardcoded root UIDs, disallowed capabilities, or hostPath mounts rejected by restricted-v2.

## Sources

`kubernetes`, `loki`

## Install

```bash
faberctl catalog install signatures/openshift-scc-admission-denied --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
