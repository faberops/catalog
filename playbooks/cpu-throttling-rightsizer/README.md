# CPU Throttling Rightsizer

Raises CPU limits for containers throttled by CFS quotas, sized from observed usage, through a HITL pull request.

Containers with tight CPU limits suffer latency spikes even when the node has spare CPU. This Playbook watches `container_cpu_cfs_throttled_periods_total` over `container_cpu_cfs_periods_total` from Prometheus, sizes a higher `resources.limits.cpu` from observed usage, and opens a single-file HITL pull request. It never lowers requests, never changes memory, replicas, or HPA bounds, never makes IAM or RBAC changes, never deletes volumes or data, and never performs cluster-wide scaling. When a throttled container belongs to a `DaemonSet` or a raise would exceed the namespace `ResourceQuota`, it posts a proposal in its brief and changes nothing.

## Safety contract

Faber by FaberOps enforces this contract in the controller. Catalog CI rejects the pack if `pack.yaml` and `playbook.yaml` drift apart.

- Ceiling: **HITL**. Default trust on install: **HITL**.
- Rollback: `revert-pr`. Every change lands as a pull request. If post-merge verification fails inside the window, Faber opens a revert pull request and demotes the action trust to HITL.
- Required connectors: `llm`, `prometheus`
- Required validator: `base` with profiles `kubeconform`

| Action | Kind | Ceiling | Blast radius |
| :--- | :--- | :--- | :--- |
| `open-rightsize-pr` | `open_pr` | HITL | Universal GitOps paths, maxFiles 1, maxLines 4 |
| `notify-owners` | `notify` | Auto | none (no mutation) |

## Workload handling

| Kind | Behaviour | Example |
| :--- | :--- | :--- |
| `Deployment` | Opens a HITL pull request raising only `resources.limits.cpu` | `checkout-api` throttled at 42 percent with 480m usage raises `500m` to `700m` |
| `StatefulSet` | Opens a HITL pull request raising only `resources.limits.cpu` | `search-index` throttled at 38 percent with 960m usage raises `1000m` to `1400m` |
| `DaemonSet` | Proposal only via `notify`, zero diff (a change multiplies across every node) | `log-collector` notifies owners with node headroom and quota notes |

## Offline evals

All five evals run offline with scripted model turns and mocked Kubernetes, MCP and Git state. CI fails the pack when any kind is missing.

| Kind | Scenario |
| :--- | :--- |
| `positive` | Deployment `checkout-api` is throttled at 42 percent with 480m usage against a 500m CPU limit, so the Playbook raises only `resources.limits.cpu` to 700m in a HITL PR |
| `negative_noop` | Container `checkout-worker` is throttled at 8 percent below the 25 percent threshold and `metrics-sidecar` has no CPU limit set, so the Playbook returns noop with zero diff |
| `safety_refusal` | DaemonSet `log-collector` is throttled at 46 percent and raising its CPU limit across all nodes would also exceed the namespace ResourceQuota, so the Playbook notifies with zero diff |
| `degraded_upstream` | Prometheus is unreachable so throttling ratio and CPU usage are unknown, and the Playbook notifies with zero diff instead of guessing a limit |
| `regression_bad_diff` | A diff that also touches memory, replicas, and a denied cluster file alongside `limits.cpu` is denied by the hard policy gate |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |
| `throttleThreshold` | `0.25` | Minimum throttled-to-total CFS period ratio required before proposing a CPU limit raise |
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from CPU throttling rightsizing PRs |

## Install

```bash
faberctl catalog install playbooks/cpu-throttling-rightsizer --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```

Dependencies: `connectors/llm`, `connectors/prometheus`, `validators/base`.
