# Memory Leak Triage

Read-only playbook that detects containers whose working-set memory grows monotonically over each pod lifetime and resets on restart, estimates time to the next OOMKill, identifies the release or image change where the growth began, and warns maintainers when raising memory limits would mask a leak rather than fix it.

## Safety contract

- Strictly read-only (`defaultTrust: Observe`, `ceiling: Auto`, no write actions).
- Never edits manifests, never raises memory limits, and never restarts or deletes pods.
