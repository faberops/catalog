# GitHub Releases Datasource Connector

Read-only GitHub Releases and Tags datasource with conditional ETag caching for zero-cost dependency scanning and release note assembly.

- Connector type: `datasource`
- Datasource driver: `github-releases` (also serves `github-tags` and `github-actions` lookups)
- Priority: P0
- Capabilities: `read`
- Namespace default: no

## Install

```bash
faberctl catalog install connectors/datasource-github-releases --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

Faber polls `https://api.github.com` read-only with conditional `If-None-Match` ETag caching so unchanged repositories return `304 Not Modified` without consuming rate-limit budget. All fetches run on the controller with redirect-host validation and token stripping on cross-host redirects while sandboxes remain `egress: []`.

Unauthenticated requests work for small repositories. For larger estates, attach a same-namespace `secretRef` containing a read-only GitHub token to raise the API rate limit. `kubectl get fconn` lists this endpoint in the cluster egress inventory.
