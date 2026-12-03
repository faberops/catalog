# Alibaba Cloud ACK Terway ENI and vSwitch IP Exhaustion

Matches Alibaba Cloud ACK Terway ENI IP allocation failures, vSwitch InsufficientIPCount errors, and trunk ENI attachment quota errors.

## Sources

`kubernetes`, `loki`, `prometheus`

## Install

```bash
faberctl catalog install signatures/alibaba-ack-terway-eni-exhausted --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
