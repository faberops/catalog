# OpenShift Route TLS and restricted-v2 SCC Hygiene

Audits OpenShift route.openshift.io/v1 Routes for plaintext HTTP exposure without TLS Redirect and Deployments incompatible with restricted-v2 SCC, opening small HITL pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-openshift-ocp-route-scc-hygiene-pr` | `open_pr` | `HITL` | Universal GitOps paths, max 3 files, max 70 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultTlsTermination` | `edge` | Default OpenShift Route TLS termination mode (edge or reencrypt) |
| `insecurePolicy` | `Redirect` | Default insecureEdgeTerminationPolicy enforced on OpenShift Routes |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/openshift-ocp-route-scc-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
