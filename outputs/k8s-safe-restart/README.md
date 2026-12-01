# Bounded Kubernetes Rollout Restart (HITL)

Safe-by-default `ActionProfile` starting in `HITL` mode that allows bounded `rollout-restart` mutations on at most one `Deployment` or `StatefulSet` per run with a 15-minute cooldown and automated `postCheck` rollback and demotion.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `ActionProfile` is installed |
| `targetNamespace` | `default` | Namespace permitted for rollout-restart operations |

## Install

```bash
faberctl catalog install outputs/k8s-safe-restart \
  --set targetNamespace=payments \
  --out-dir ./kubernetes/apps/faber/config
```
