# Application Dependency Manifest and Lockfile Upgrader

Upgrades stale minor and patch dependencies across package.json, go.mod, pyproject.toml, and Cargo.toml in small, test-validated HITL pull requests respecting soak windows.

## Safety Contract

- **Default trust**: `HITL` (ceiling `HITL`)
- **Rollback strategy**: `revert-pr`
- **Limits**: `maxSteps: 50`, `maxCostUsd: 0.15`, `timeout: 8m`

## Actions

| Action | Kind | Ceiling | Scope |
| --- | --- | --- | --- |
| `open-app-dependency-lockfile-upgrader-pr` | `open_pr` | `HITL` | Universal App and Container paths, max 4 files, max 100 lines |
| `notify-owners` | `notify` | `Auto` | Read-only notification |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| --- | --- | --- |
| `soakHours` | `72` | Minimum release age in hours before upgrading a non-CVE dependency |
| `upgradePolicy` | `minor-and-patch` | Allowed semver bump scope (patch-only or minor-and-patch) |
| `repoLayout` | `auto` | Repository layout detection mode (auto, monorepo, polyrepo, docker, or gitops) |

## Install

```bash
faberctl catalog install playbooks/app-dependency-lockfile-upgrader --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```
