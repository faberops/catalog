# OCI Registry Connector

Read-only Distribution Spec v2 registry endpoint for container image and OCI Helm chart tag discovery, digest resolution and image config inspection.

- Connector type: `oci`
- Priority: P0
- Capabilities: `read`
- Namespace default: no (create one Connector per allowlisted registry host)

## Compatible registries

- GitHub Container Registry (`https://ghcr.io`)
- Kubernetes Registry (`https://registry.k8s.io`)
- Quay (`https://quay.io`)
- Docker Hub (`https://registry-1.docker.io`)
- Harbor, Zot and other OCI Distribution Spec v2 registries

## Install

```bash
faberctl catalog install connectors/oci --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

## Notes

Replace `https://registry.example.com` with the exact registry host you want to allowlist. Faber adds each `type: oci` Connector host to its exact registry allowlist, rejects wildcard hosts and blocks private or loopback network dials.

Public registries work without credentials. For private registries or higher rate limits, attach a same-namespace `secretRef` holding `.dockerconfigjson`, `username:password` or a bearer token. `kubectl get fconn` lists every allowlisted registry in the cluster egress inventory.
