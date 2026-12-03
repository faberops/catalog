# AWS Load Balancer Controller Target Health and 5xx Failures

Matches AWS Load Balancer Controller TargetGroupBinding reconciliation errors, unhealthy ALB target groups, WAF attachment errors, and HTTP 502/503/504 spikes on Amazon EKS.

## Sources

`kubernetes`, `prometheus`, `loki`

## Install

```bash
faberctl catalog install signatures/aws-alb-target-health-5xx --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
