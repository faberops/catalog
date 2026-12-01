# Cilium Hubble Connector

Reads kernel-level network flows from Hubble Relay over gRPC for drop triage and postCheck flow verification.

- Connector type: `hubble`
- Priority: P0
- Capabilities: `read`, `trigger`
- Namespace default: yes

## Compatible backends

- Cilium 1.15 and newer with Hubble Relay enabled

## Install

```bash
faberctl catalog install connectors/hubble --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

Faber talks to Hubble Relay and never runs a privileged eBPF DaemonSet of its own. Use `grpcs://` plus `config.tlsServerName` when Relay serves TLS. `kubectl get fconn` lists this endpoint as part of the complete Faber egress inventory.
