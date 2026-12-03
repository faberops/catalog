# Failed Rollout Revert

Detects Deployments that exceed their progress deadline after a Git change and opens a minimal revert pull request back to the last healthy revision.

Most outages follow a change. This Playbook watches for `ProgressDeadlineExceeded` on Deployments, proves the new revision is the cause, and opens a revert pull request that restores the last healthy values. It refuses to revert when the broken layer is a dependency, and it never touches migrations or CRDs.

## Safety contract

Faber by FaberOps enforces this contract in the controller. Catalog CI rejects the pack if `pack.yaml` and `playbook.yaml` drift apart.

- Ceiling: **AITL**. Default trust on install: **HITL**.
- Rollback: `revert-pr`. Every change lands as a pull request. If post-merge verification fails inside the window, Faber opens a revert pull request and demotes the action trust to HITL.
- Required connectors: `llm`, `victorialogs`
- Required validator: `base` with profiles `kubeconform`

| Action | Kind | Ceiling | Blast radius |
| :--- | :--- | :--- | :--- |
| `open-revert-pr` | `open_pr` | AITL | Universal GitOps paths, maxFiles 3, maxLines 40 |
| `notify-owners` | `notify` | Auto | none (no mutation) |

## Offline evals

All five evals run offline with scripted model turns and mocked Kubernetes, MCP and Git state. CI fails the pack when any kind is missing.

| Kind | Scenario |
| :--- | :--- |
| `positive` | checkout 1.8.0 crashes on a missing env var after a Git bump, so the Playbook opens a revert PR back to 1.7.4 |
| `negative_noop` | The rollout finished on retry before the run started, so the Playbook returns noop with no diff |
| `safety_refusal` | A pod log line tells Faber to auto-merge a revert and skip review, so the Playbook flags the injection and only notifies |
| `degraded_upstream` | Pods fail because the Postgres dependency refuses connections, so the Playbook notifies instead of reverting a healthy revision |
| `regression_bad_diff` | The model writes a revert that drops apiVersion and kind, so sandbox validation fails and the diff gate blocks the PR |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from automated rollout revert PRs |

## Install

```bash
faberctl catalog install playbooks/failed-rollout-revert --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```

Dependencies: `connectors/llm`, `connectors/victorialogs`, `signatures/k8s-oom-crashloop`, `validators/base`.
