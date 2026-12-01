# Kubernetes OOMKill and CrashLoop Signature

Matches containers killed by the kernel OOM killer or stuck in CrashLoopBackOff, plus runtime heap exhaustion lines that precede an OOMKill.

- Sources: `kubernetes`, `loki`, `prometheus`, `victorialogs`
- Log patterns: 6 RE2 expressions, each proven by the `samples.match` and `samples.noMatch` lines that catalog CI replays
- Ready queries: `victorialogs`, `loki`, `promql`

## Kubernetes matchers

- `v1` `Pod`
- `v1` `Pod`

## Use from a Playbook

Reference the pack by name from a connector trigger:

```yaml
triggers:
  - name: signature-hit
    connector:
      connectorType: loki
      signaturePack: k8s-oom-crashloop
      window: 10m
      minMatches: 3
```

Signatures only describe what to look for. They never grant a Playbook any permission or action.
