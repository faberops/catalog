# Gatekeeper Violation Fixer

Reads OPA Gatekeeper audit violations (`constraints.gatekeeper.sh/v1beta1` `status.violations`) for common `gatekeeper-library` templates (such as `K8sRequiredLabels` and `K8sContainerLimits`) and opens small HITL pull requests fixing only the violating workload manifest in the GitOps repository.

## Safety contract

- Default trust: `HITL`, ceiling `HITL`, validator `security`.
- Only edits workload manifests under allowed application paths (max 3 files, max 50 lines).
- Never edits Gatekeeper `Constraint` or `ConstraintTemplate` objects, never weakens policies, and never modifies RBAC or grants privileged settings.
- Objects not tracked in the GitOps repository (such as controller-generated resources) produce an owner brief with zero diff.
