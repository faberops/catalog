# Multi-Cloud CSI Volume Attachment and Multi-Attach Stuck Errors

Matches cross-cloud Kubernetes CSI FailedAttachVolume, Multi-Attach errors for ReadWriteOnce volumes, and VolumeAttachment timeout events across Hetzner, Scaleway, OVHcloud, DigitalOcean, AWS, Azure, and GCP.

## Sources

`kubernetes`, `loki`, `prometheus`

## Install

```bash
faberctl catalog install signatures/multicloud-csi-volume-attach-stuck --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/signatures
```
