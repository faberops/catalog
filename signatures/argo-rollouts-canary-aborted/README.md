# Argo Rollouts Canary Analysis Failed and Aborted

Matches Argo Rollouts AnalysisRun metric failures, RolloutDegraded status conditions, and automated canary abort events.

## Sources

`kubernetes`, `loki`, `prometheus`

## Install

```bash
faberctl catalog install signatures/argo-rollouts-canary-aborted --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
