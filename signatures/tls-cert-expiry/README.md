# TLS Certificate Expiry Signature

Matches expired or untrusted certificate errors in logs, cert-manager Certificates that are not Ready, and certificates close to expiry.

- Sources: `kubernetes`, `loki`, `prometheus`, `victorialogs`
- Log patterns: 5 RE2 expressions, each proven by the `samples.match` and `samples.noMatch` lines that catalog CI replays
- Ready queries: `victorialogs`, `loki`, `promql`

## Kubernetes matchers

- `cert-manager.io/v1` `Certificate`
- `external-secrets.io/v1` `ExternalSecret`

## Use from a Playbook

Reference the pack by name from a connector trigger:

```yaml
triggers:
  - name: signature-hit
    connector:
      connectorType: loki
      signaturePack: tls-cert-expiry
      window: 10m
      minMatches: 3
```

Signatures only describe what to look for. They never grant a Playbook any permission or action.
