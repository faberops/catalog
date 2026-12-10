# Database Connection Pool Exhausted

Matches database connection pool exhaustion and `max_connections` errors across HikariCP, PostgreSQL, MySQL and Go SQL or pgx pools.

## Sources

`loki`, `prometheus`, `victorialogs`

## Install

```bash
faberctl catalog install signatures/db-connection-pool-exhausted --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
