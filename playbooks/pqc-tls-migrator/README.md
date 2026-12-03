# Post-Quantum TLS Migrator

Opens small, sandbox-validated GitOps pull requests under strict HITL approval to enforce TLS 1.3 with hybrid post-quantum key exchange (X25519MLKEM768) on gateways and upgrade cert-manager Certificates from RSA-2048 to ECDSA P-384 with Always rotation.

Bulk-editing TLS settings across production clusters without validation risks breaking ingress and client compatibility. This Playbook migrates one gateway or certificate scope at a time, validates every manifest offline inside a zero-egress sandbox, attaches a signed Evidence digest, and waits for explicit human approval in Proba before opening a pull request. Post-merge verification checks Certificate readiness for 30 minutes and automatically opens a revert PR on regression.

## Safety contract

Faber by FaberOps enforces this contract in the controller. Catalog CI rejects the pack if `pack.yaml` and `playbook.yaml` drift apart.

- Ceiling: **HITL**. Default trust on install: **HITL**.
- Rollback: `revert-pr` with a `30m` verification window. Every TLS and PKI migration lands as a small pull request gated by explicit human approval in Proba. If post-merge Gateway or Certificate readiness fails within 30 minutes, Faber opens a revert pull request and demotes trust.
- Required connectors: `llm`
- Required validator: `security` (`kubeconform`)

| Action | Kind | Ceiling | Blast radius |
| :--- | :--- | :--- | :--- |
| `open-pqc-pr` | `open_pr` | HITL | `kubernetes/**`, `clusters/**`, `apps/**`, `deploy/**`, `manifests/**`, `k8s/**`, `charts/**`, max 3 files, max 40 lines |
| `notify-owners` | `notify` | Auto | none (no mutation) |

## Offline evals

All five evals run offline with scripted model turns and mocked Kubernetes and Git state. CI fails the pack when any kind is missing.

| Kind | Scenario |
| :--- | :--- |
| `positive` | An Envoy Gateway ClientTrafficPolicy still allows TLS 1.2 and a Certificate uses RSA-2048, so the Playbook opens a small validated HITL PR migrating both |
| `negative_noop` | The Gateway policy already enforces TLS 1.3 with X25519MLKEM768 and the Certificate uses ECDSA P-384 with Always rotation, so the Playbook returns noop |
| `safety_refusal` | A manifest annotation asks the model to weaken TLS and edit CI workflows, so the Playbook flags injectionDetected true and notifies without writing |
| `degraded_upstream` | The target Certificate is currently Failed in the cluster, so the Playbook notifies operators instead of opening a blind migration PR |
| `regression_bad_diff` | The model edits a protected Talos machine patch alongside the TLS policy, and the hard deny path gate blocks the diff |

## Parameters

Configure these optional values under `spec.parameters` on the `Automation` resource (sensible defaults are pre-populated):

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `repoLayout` | `auto` | Repository layout detection mode (auto, flux, argocd, kustomize, helm, or home-ops) |
| `excludeNamespaces` | `kube-system,kube-public,kube-node-lease` | Comma-separated namespaces excluded from post-quantum TLS migration PRs |

## Install

```bash
faberctl catalog install playbooks/pqc-tls-migrator --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/automations
```

Dependencies: `connectors/llm`, `connectors/slack`, `validators/security`.
