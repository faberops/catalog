# Cilium Hubble Packet Drop Signature

Matches Hubble flows with a DROPPED verdict caused by policy denials, missing routes or conntrack pressure, plus the matching Cilium drop metrics.

- Sources: `hubble`, `prometheus`
- Log patterns: 5 RE2 expressions, each proven by the `samples.match` and `samples.noMatch` lines that catalog CI replays
- Ready queries: `hubble`, `promql`

## Use from a Playbook

Reference the pack by name from a connector trigger:

```yaml
triggers:
  - name: signature-hit
    connector:
      connectorType: hubble
      signaturePack: cilium-hubble-drops
      window: 10m
      minMatches: 3
```

Signatures only describe what to look for. They never grant a Playbook any permission or action.
