# Tetragon Runtime Security Signature

Matches Tetragon process and kprobe events for shells in containers, sensitive file reads and privilege changes that warrant a read-only runtime brief.

- Sources: `tetragon`
- Log patterns: 5 RE2 expressions, each proven by the `samples.match` and `samples.noMatch` lines that catalog CI replays
- Ready queries: `tetragon`

## Use from a Playbook

Reference the pack by name from a connector trigger:

```yaml
triggers:
  - name: signature-hit
    connector:
      connectorType: tetragon
      signaturePack: tetragon-runtime
      window: 10m
      minMatches: 3
```

Signatures only describe what to look for. They never grant a Playbook any permission or action.
