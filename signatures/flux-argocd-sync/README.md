# Flux and Argo CD Sync Failure Signature

Matches Flux Kustomization and HelmRelease reconciliation failures and Argo CD Application sync or health failures.

- Sources: `kubernetes`, `loki`, `victorialogs`
- Log patterns: 7 RE2 expressions, each proven by the `samples.match` and `samples.noMatch` lines that catalog CI replays
- Ready queries: `victorialogs`, `loki`

## Kubernetes matchers

- `kustomize.toolkit.fluxcd.io/v1` `Kustomization`
- `helm.toolkit.fluxcd.io/v2` `HelmRelease`
- `argoproj.io/v1alpha1` `Application`

## Use from a Playbook

Reference the pack by name from a connector trigger:

```yaml
triggers:
  - name: signature-hit
    connector:
      connectorType: loki
      signaturePack: flux-argocd-sync
      window: 10m
      minMatches: 3
```

Signatures only describe what to look for. They never grant a Playbook any permission or action.
