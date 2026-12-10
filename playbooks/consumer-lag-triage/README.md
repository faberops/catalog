# Consumer Lag Triage

Explains growing consumer lag on Kafka consumer groups (`kafka_consumergroup_lag`) and Redis Streams pending entry lists, and opens a small HITL pull request when consumer configuration (such as `max.poll.interval.ms` or `max.poll.records`) is causing rebalance loops.

## Safety contract

- Default trust: `HITL`, ceiling `HITL`.
- Only edits consumer workload or consumer configuration files under allowed application paths (max 2 files, max 30 lines).
- Never modifies Kafka brokers, topics, IAM/RBAC, or deletes messages, offsets, or volumes.
- When remediation requires an offset reset, dead consumer claim (`XCLAIM` / `XAUTOCLAIM`), additional partitions, or scaling beyond an HPA `maxReplicas` ceiling, the playbook posts an evidence brief with human commands and zero diff.
