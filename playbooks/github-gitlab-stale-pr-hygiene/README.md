# GitHub and GitLab Stale GitOps PR Hygiene Digest

Read-only governance digest summarizing stale GitOps pull requests, unmerged dependency upgrades, and blocked merge checks without auto-closing or merging PRs.

## Safety Contract

- **Default trust**: `Observe` (ceiling `Auto`)
- **Rollback strategy**: `read-only`
- **Limits**: `maxSteps: 20`, `maxCostUsd: 0.08`, `timeout: 4m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `post-brief` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `staleThresholdDays` | `14` | Days of PR inactivity before flagging a pull request as stale |
| `excludeLabels` | `do-not-close,wip` | Comma-separated PR labels excluded from stale digests |

## Install

```bash
faberctl catalog install playbooks/github-gitlab-stale-pr-hygiene --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
