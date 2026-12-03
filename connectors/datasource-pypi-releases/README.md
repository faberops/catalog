# PyPI Python Package Releases Datasource

Read-only Python Package Index (PyPI) JSON release metadata datasource with conditional caching for zero-cost Python dependency tracking.

## Details

- **Connector type**: `datasource`
- **Capabilities**: `read`
- **Default endpoint**: `https://pypi.org`

## Install

```bash
faberctl catalog install connectors/datasource-pypi-releases --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/connectors
```
