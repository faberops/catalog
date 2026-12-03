# CoreDNS SERVFAIL and Node Conntrack Table Exhaustion

Matches CoreDNS upstream SERVFAIL and i/o timeout bursts alongside kernel nf_conntrack table full packet drops on Kubernetes nodes.

## Sources

`kubernetes`, `loki`, `prometheus`

## Install

```bash
faberctl catalog install signatures/coredns-servfail-conntrack-full --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
