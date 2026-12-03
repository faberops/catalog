# RabbitMQ Memory and Disk Resource Alarm Blocking Publishers

Matches RabbitMQ vm_memory_high_watermark and disk_free_limit alarms that throttle or block AMQP message publishers.

## Sources

`kubernetes`, `loki`, `prometheus`

## Install

```bash
faberctl catalog install signatures/rabbitmq-memory-alarm-blocked --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
