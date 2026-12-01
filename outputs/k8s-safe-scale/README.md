# Bounded Kubernetes Workload Scale (HITL)

Safe-by-default `ActionProfile` starting in `HITL` mode that permits bounded `scale` actions between 1 and 6 replicas on at most one `Deployment` or `StatefulSet` per run with a 15-minute cooldown and automated `postCheck` rollback and demotion.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ActionProfile` is installed |
| `targetNamespace` | `default` | Namespace permitted for scale operations |

## Install

```bash
faberctl catalog install outputs/k8s-safe-scale \
  --set targetNamespace=payments \
  --out-dir ./kubernetes/apps/faber/config
```
