# AWS Karpenter NodeClaim Provisioning Failures

Matches Karpenter NodePool limit exhaustion, EC2NodeClass subnet or security group discovery errors, and EC2 InsufficientInstanceCapacity launch failures on Amazon EKS.

## Sources

`kubernetes`, `loki`, `prometheus`

## Install

```bash
faberctl catalog install signatures/aws-karpenter-provisioning-blocked --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
