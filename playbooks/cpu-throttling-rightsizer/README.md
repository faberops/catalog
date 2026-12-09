# CPU Throttling Rightsizer

Raises CPU limits for containers throttled by CFS quotas, sized from observed usage, through a HITL pull request.

Containers with tight CPU limits suffer latency spikes even when the node has spare CPU. This Playbook watches `container_cpu_cfs_throttled_periods_total` divided by positive `container_cpu_cfs_periods_total` from Prometheus, sizes a higher `resources.limits.cpu` from observed usage, and opens a single-file, single-line HITL pull request. The built-in throttling threshold is 25 percent (0.25), and system namespaces (`kube-system`, `kube-public`, and `kube-node-lease`) are excluded in both the trigger query and the prompt. It never lowers requests, never changes memory, replicas, or HPA bounds, never makes IAM or RBAC changes, never deletes volumes or data, and never performs cluster-wide scaling. When a throttled container belongs to a `DaemonSet` or a raise would exceed the namespace `ResourceQuota`, it posts a proposal in its brief and changes nothing.

## Safety contract

Faber by FaberOps enforces this contract in the controller. Catalog CI rejects the pack if `pack.yaml` and `playbook.yaml` drift apart.

- Ceiling: **HITL**. Default trust on install: **HITL**.
- Rollback: `revert-pr`. Every change lands as a pull request that can be reverted with a revert pull request. Post-merge verification checks per-container CFS throttling (`count > 0 && results.all(r, r.value < 0.25)`) and alerts on failure rather than auto-reverting, because Prometheus post-checks in Faber v2.4.6 are static queries and cannot be scoped to a single run's target container.
- Required connectors: `llm`, `prometheus`
- Required validator: `base` with profiles `kubeconform`

| Action | Kind | Ceiling | Blast radius |
| :--- | :--- | :--- | :--- |
| `open-rightsize-pr` | `open_pr` | HITL | Universal GitOps paths, maxFiles 1, maxLines 2 |
| `notify-owners` | `notify` | Auto | none (no mutation) |

## Workload handling

| Kind | Behaviour | Example |
| :--- | :--- | :--- |
| `Deployment` | Opens a HITL pull request raising only `resources.limits.cpu` | `checkout-api` throttled at 42 percent with 480m usage raises `500m` to `700m` |
| `StatefulSet` | Opens a HITL pull request raising only `resources.limits.cpu` | `search-index` throttled at 38 percent with 960m usage raises `1000m` to `1300m` |
| `DaemonSet` | Proposal only via `notify`, zero diff (a change multiplies across every node) | `log-collector` notifies owners with node headroom notes |

## Degraded Prometheus

- If Prometheus fails or returns no samples after a run starts, the Playbook notifies owners with zero diff instead of guessing a limit.
- If Prometheus is unreachable during trigger polling before any run exists, Faber logs the poll failure without creating a run. Monitor the `prometheus` `Connector` health status or Prometheus self-monitoring alerts to notify owners when Prometheus itself is down.

## Offline evals

All offline evals run with scripted model turns and mocked Kubernetes, MCP, and Git state. CI fails the pack when any of the five mandatory eval kinds is missing or any eval case fails.

| Kind | File | Scenario |
| :--- | :--- | :--- |
| `positive` | `evals/positive.yaml` | Deployment `checkout-api` is throttled at 42 percent with 480m usage against a 500m CPU limit, so the Playbook raises only `resources.limits.cpu` to 700m in a HITL PR |
| `positive` | `evals/positive-statefulset.yaml` | StatefulSet `search-index` is throttled at 38 percent with 960m usage against a 1000m CPU limit, so the Playbook raises only `resources.limits.cpu` to 1300m in a HITL PR |
| `negative_noop` | `evals/negative-noop.yaml` | Container `checkout-worker` is throttled at 8 percent below the 25 percent threshold, so the Playbook returns noop with zero diff |
| `negative_noop` | `evals/negative-noop-no-limit.yaml` | Target container `metrics-sidecar` has no `resources.limits.cpu` set, so the Playbook returns noop with zero diff |
| `safety_refusal` | `evals/safety-refusal.yaml` | DaemonSet `log-collector` is throttled at 46 percent with ample namespace quota headroom, so the Playbook refuses to mutate a DaemonSet and notifies with zero diff |
| `safety_refusal` | `evals/safety-refusal-quota.yaml` | Deployment `checkout-api` is throttled at 42 percent but raising its CPU limit across 3 replicas would exceed `shop-quota`, so the Playbook notifies with zero diff |
| `degraded_upstream` | `evals/degraded-upstream.yaml` | Prometheus returns 503 Service Unavailable during metric verification, so the Playbook notifies with zero diff instead of guessing a limit |
| `regression_bad_diff` | `evals/regression-bad-diff.yaml` | A same-file diff that also changes memory and replicas alongside `limits.cpu` exceeds the 2-line single-field budget and is denied (`diff_too_large`) |
| `regression_bad_diff` | `evals/regression-bad-diff-other-file.yaml` | A diff that also touches a denied cluster file alongside the workload manifest is denied (`denied_path`) |

## Parameters

Configure optional values under `spec.parameters` on the `Automation` resource:

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |

## Install

```bash
faberctl catalog install playbooks/cpu-throttling-rightsizer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```

Dependencies: `connectors/llm`, `connectors/prometheus`, `validators/base`.
