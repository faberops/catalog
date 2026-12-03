# Rook-Ceph OSD Nearfull and Degraded Placement Groups

Matches Rook-Ceph HEALTH_WARN and HEALTH_ERR conditions for OSD_NEARFULL, OSD_FULL, PG_DEGRADED, and mon quorum loss.

## Sources

`kubernetes`, `prometheus`, `loki`

## Install

```bash
faberctl catalog install signatures/ceph-osd-nearfull-degraded --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
