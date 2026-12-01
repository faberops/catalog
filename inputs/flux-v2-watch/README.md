# Flux v2 Reconciliation Failure Watch

Reusable `PolicyTemplate` input watching Flux `Kustomization` (`kustomize.toolkit.fluxcd.io/v1`) and `HelmRelease` (`helm.toolkit.fluxcd.io/v2`) objects transitioning to `Ready=False`.

## Parameters

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `namespace` | `faber` | Namespace where the `PolicyTemplate` is installed |
| `fluxNamespace` | `flux-system` | Namespace containing Flux resources |

## Install

```bash
faberctl catalog install inputs/flux-v2-watch \
  --set fluxNamespace=flux-system \
  --out-dir ./kubernetes/apps/faber/config
```
