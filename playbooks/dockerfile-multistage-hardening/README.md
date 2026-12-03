# Dockerfile Multi-Stage and Non-Root Hardener

Audits application Dockerfiles for root runtime users, mutable latest base images, and missing multi-stage runtime separation, opening small HITL pull requests.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-dockerfile-multistage-hardening-pr` | `open_pr` | `HITL` | Universal App and Container paths, max 2 files, max 60 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `defaultRuntimeBase` | `gcr.io/distroless/static-debian12:nonroot` | Default minimal non-root runtime stage image for static binaries |
| `requireNonRootUser` | `true` | Require an explicit non-root USER directive in the final stage |
| `repoLayout` | `auto` | Repository layout detection mode (auto, monorepo, polyrepo, docker, or gitops) |

## Install

```bash
faberctl catalog install playbooks/dockerfile-multistage-hardening --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
