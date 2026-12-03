# Strimzi Kafka Under-Replicated Partitions and ISR Shrink

Matches Strimzi Kafka broker UnderReplicatedPartitions spikes, NotEnoughReplicasException producer failures, and KafkaTopic reconciliation errors.

## Sources

`kubernetes`, `loki`, `prometheus`

## Install

```bash
faberctl catalog install signatures/strimzi-kafka-under-replicated --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
