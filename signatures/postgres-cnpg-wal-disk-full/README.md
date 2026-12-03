# CloudNativePG PostgreSQL WAL Disk Exhaustion

Matches PostgreSQL and CloudNativePG WAL archive failures, pg_wal disk full panics, and barman-cloud backup backlog alerts.

## Sources

`kubernetes`, `loki`, `prometheus`

## Install

```bash
faberctl catalog install signatures/postgres-cnpg-wal-disk-full --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
