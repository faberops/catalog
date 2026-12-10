# Database Connection Pool Fixer

Sizes application database connection pools to fit the database connection budget with headroom when pool exhaustion errors occur, through a HITL pull request.

## What it does

When an application hits database connection pool exhaustion (HikariCP timeouts, PostgreSQL `too many clients` or reserved slot errors, MySQL `Too many connections`, or Go pool acquire timeouts), this Playbook checks:

1. Whether pool exhaustion errors are active in logs. If absent, it returns `noop`.
2. Whether `replicas * currentPoolSize` exceeds the usable database connection budget (`floor(max_connections * 0.80)` to reserve 20 percent headroom for superuser sessions, migrations, monitoring and rolling-update surge).
3. If the total already fits inside the budget while pool errors occur, it reports a likely application connection leak as a brief with zero diff instead of resizing the pool.
4. If shrinking the pool per replica would drop below the minimum viable pool size (`2`), it notifies owners with a human proposal to raise `max_connections`, scale database resources or add a connection pooler, with zero diff.
5. Otherwise it opens a bounded HITL pull request adjusting only the application pool size in either the GitOps workload manifest env var or the application repository config file.

## Safety and limits

- Default trust is `HITL` and action ceiling is `HITL`.
- Never modifies database manifests, `max_connections`, Deployment `replicas`, IAM or RBAC policies, volumes, data or cluster-wide scaling settings.
- Use `validators/base` for GitOps manifest repositories and `validators/app-container-byo` for application repositories.

## Install

```bash
faberctl catalog install playbooks/db-connection-pool-fixer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/playbooks
```
