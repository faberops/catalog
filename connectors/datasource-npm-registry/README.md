# npm Registry Package Metadata Datasource

Read-only npm registry package version and dist-tag datasource with conditional caching for zero-cost JavaScript and TypeScript dependency tracking.

## Details

- **Connector type**: `datasource`
- **Capabilities**: `read`
- **Default endpoint**: `https://registry.npmjs.org`

## Install

```bash
faberctl catalog install connectors/datasource-npm-registry --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/connectors
```
