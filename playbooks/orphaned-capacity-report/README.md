# Orphaned Capacity Report

Weekly read-only report listing unused paid cluster capacity across any Kubernetes cluster: PVCs unmounted for 14+ days, Released PersistentVolumes with `Retain`, LoadBalancer Services with zero ready endpoints, and workloads scaled to 0 for 14+ days that still hold PVCs, with monthly cost estimates and human removal proposals.

## Safety contract

- Strictly read-only (`defaultTrust: Observe`, `ceiling: Auto`, no write actions).
- Never deletes volumes, Services, or workloads and never opens a pull request.
