# GitHub Actions SHA Pinning and Permissions Audit

Read-only CI supply-chain audit inspecting workflow metadata for unpinned mutable action tags, overly broad write-all GITHUB_TOKEN permissions, and unsafe pull_request_target triggers.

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
| `requireCommitShaPinning` | `true` | Flag third-party GitHub Actions not pinned to full 40-char commit SHAs |
| `maxTokenPermission` | `contents:read` | Maximum default workflow-level GITHUB_TOKEN permission baseline |

## Install

```bash
faberctl catalog install playbooks/github-actions-ci-pinning-audit --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
