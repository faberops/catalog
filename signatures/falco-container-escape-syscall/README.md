# Falco and Tetragon Container Escape Syscall Alert

Matches Falco and Tetragon kernel runtime alerts for container namespace escapes, privileged mount attempts, and unexpected host binary execution.

## Sources

`tetragon`, `loki`, `kubernetes`

## Install

```bash
faberctl catalog install signatures/falco-container-escape-syscall --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
