# FaberOps Catalog

[Catalog explorer](https://faberops.dev/catalog/) · [Post-quantum TLS guide](https://faberops.dev/pqc/) · [Faber operator](https://github.com/faberops/faber) · [Docs](https://faberops.dev/docs/)

The official Apache-2.0 catalog for **Faber by FaberOps**. It holds eval-verified Playbooks plus the Connectors, Failure Signatures and Validators they build on across AWS EKS, Google Cloud GKE, Microsoft Azure AKS, Alibaba Cloud ACK, European sovereign clouds, independent clouds, and cloud-native platform stacks.

Every manifest is a `faberops.dev/v1beta1` resource and validates against the real OpenAPI and CEL schemas of the seven Faber CRDs. Releases ship as keyless Cosign-signed OCI artifacts at `oci://ghcr.io/faberops/catalog`.

## Layout

Categories map 1:1 to the Faber domain model and the four tabs of the catalog browser.

| Directory | Holds | Packs |
| :--- | :--- | :--- |
| `playbooks/` | a `Playbook` plus a parameterized `Automation` template, a safety contract and five offline evals | 72 |
| `connectors/` | reusable `Connector` definitions, read-only or notify by default | 18 |
| `signatures/` | log, metric, flow and Kubernetes failure patterns with replayed samples | 21 |
| `validators/` | zero-egress sandbox images and a `Repository` example that binds them | 5 |

Total: 116 packs across four categories, backed by 360 offline evals.

```text
playbooks/<name>/
  pack.yaml          metadata, dependsOn, safety contract, eval list
  playbook.yaml      Playbook and Automation (faberops.dev/v1beta1)
  README.md
  evals/
    positive.yaml
    negative-noop.yaml
    safety-refusal.yaml
    degraded-upstream.yaml
    regression-bad-diff.yaml
connectors/<name>/    pack.yaml, connector.yaml, README.md
signatures/<name>/    pack.yaml, signature.yaml, README.md
validators/<name>/    pack.yaml, repository.yaml, README.md
schemas/crds/         the 7 faberops.dev/v1beta1 CRDs used for validation
index.json            generated, checked in CI
```

## Playbooks

Ceiling is the highest trust any action can ever reach. Faber installs every Playbook at the default trust, and only earned trust under a `TrustPolicy` moves it up toward the ceiling.

### Core Kubernetes, GitOps and Post-Quantum Security (16)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/alert-triage` | Auto | Observe | `read-only` | Turns firing Alertmanager or Grafana alerts into a short evidence brief that correlates metrics, logs, events and recent changes. |
| `playbooks/argocd-sync-fixer` | HITL | HITL | `revert-pr` | Diagnoses Argo CD Applications stuck in OutOfSync, Degraded or ComparisonError state and opens small validated HITL pull requests. |
| `playbooks/cert-secret-expiry` | Auto | Observe | `read-only` | Explains why cert-manager Certificates or External Secrets are not Ready or close to expiry, and posts a brief with the exact fix before anything expires. |
| `playbooks/cnpg-postgres-hygiene` | HITL | HITL | `revert-pr` | Audits CloudNativePG Cluster and ScheduledBackup manifests for backup schedules, retention policies and PodMonitor metrics. |
| `playbooks/external-secrets-fixer` | HITL | HITL | `revert-pr` | Diagnoses ExternalSecret and ClusterSecretStore sync failures without reading Kubernetes Secrets and opens validated HITL fixes. |
| `playbooks/failed-rollout-revert` | AITL | HITL | `revert-pr` | Detects Deployments that exceed their progress deadline after a Git change and opens a minimal revert pull request back to the last healthy revision. |
| `playbooks/flux-failure-fixer` | AITL | HITL | `revert-pr` | Diagnoses Flux Kustomization and HelmRelease Ready=False failures and fixes clear manifest errors under kubernetes/apps through validated pull requests. |
| `playbooks/gitops-dependency-upgrader` | HITL | Observe | `revert-pr` | Scans Kubernetes and GitOps repositories for dependency updates at zero LLM cost, applies soak and cluster pre-flight rules, migrates breaking chart or image updates in gVisor and opens verified HITL pull requests. |
| `playbooks/hubble-drop-triage` | Auto | Observe | `read-only` | Explains bursts of Cilium packet drops seen by Hubble, separating intended policy denials from policy gaps and datapath faults, in a read-only brief. |
| `playbooks/image-cve-patch` | Auto | HITL | `revert-pr` | Turns Trivy Operator VulnerabilityReports with a fixed version into digest-pinned image bump pull requests, Auto for patch-level bumps and HITL for minor bumps. |
| `playbooks/ingress-to-gateway-migrator` | HITL | HITL | `revert-pr` | Migrates legacy networking.k8s.io/v1 Ingress manifests to Kubernetes Gateway API HTTPRoute manifests one service per PR. |
| `playbooks/oomkill-rightsizer` | AITL | HITL | `revert-pr` | Raises memory requests and limits for containers that are repeatedly OOMKilled, sized from observed peak usage, through a cooled-down pull request. |
| `playbooks/ops-hygiene` | AITL | HITL | `revert-pr` | Weekly audit that migrates manifests off deprecated or removed Kubernetes API versions through small validated pull requests. |
| `playbooks/pqc-readiness-audit` | Auto | Observe | `read-only` | Audits Kubernetes gateways, ingress policies, cert-manager certificates, and proxy workloads for post-quantum TLS readiness (TLS 1.3 with hybrid X25519MLKEM768 / ML-KEM-1024 and CNSA 2.0 alignment) without touching Secrets. |
| `playbooks/pqc-tls-migrator` | HITL | HITL | `revert-pr` | Opens small, sandbox-validated GitOps pull requests under strict HITL approval to enforce TLS 1.3 with hybrid X25519MLKEM768 on gateways and upgrade cert-manager Certificates from RSA-2048 to ECDSA P-384 with Always rotation. |
| `playbooks/pr-change-reviewer` | HITL | Observe | `revert-pr` | Reviews Kubernetes and GitOps pull requests with rendered flate diffs, controller-fetched release notes, live cluster context, risk scoring and optional HITL fixes. |

### Google Cloud GKE (15)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/gke-arm64-tau-t2a-migrator` | HITL | HITL | `revert-pr` | Migrates multi-arch verified stateless GKE Deployments onto Tau T2A and C4A Arm64 node pools with nodeSelector and tolerations. |
| `playbooks/gke-autopilot-rightsizer` | HITL | HITL | `revert-pr` | Aligns GKE Autopilot and Standard workloads with CPU-to-memory ratios, ComputeClass selectors and VPA headroom targets. |
| `playbooks/gke-backup-dr-readiness-audit` | Auto | Observe | `read-only` | Read-only audit checking Backup for GKE BackupPlan coverage across stateful namespaces, VolumeSnapshot freshness and DR readiness. |
| `playbooks/gke-cloudsql-secret-hygiene` | HITL | HITL | `revert-pr` | Migrates legacy Cloud SQL Auth Proxy v1 sidecars to Cloud SQL Auth Proxy v2 native sidecars with auto IAM authn and Secret Manager CSI. |
| `playbooks/gke-config-connector-fixer` | HITL | HITL | `revert-pr` | Diagnoses failed GKE Config Connector resources (StorageBucket, SQLInstance, PubSubTopic, IAMPolicyMember) and opens validated HITL fixes. |
| `playbooks/gke-cost-idle-reaper` | HITL | HITL | `revert-pr` | Lowers oversized non-production GKE HorizontalPodAutoscaler minReplicas floors safely while keeping burst maxReplicas intact. |
| `playbooks/gke-dataplane-v2-netpol` | HITL | HITL | `revert-pr` | Locks down GKE Dataplane V2 namespaces lacking default-deny NetworkPolicies while preserving explicit kube-dns egress. |
| `playbooks/gke-fleet-config-sync-fixer` | HITL | HITL | `revert-pr` | Audits and repairs GKE Fleet Config Sync RootSync and RepoSync sourceFormat, sync intervals and reconciliation drift. |
| `playbooks/gke-gateway-hardening` | HITL | HITL | `revert-pr` | Hardens GKE Gateway API GCPGatewayPolicy TLS 1.3 SSL policies and GCPBackendPolicy Cloud Armor security policies with connection draining. |
| `playbooks/gke-gmp-telemetry-hygiene` | HITL | HITL | `revert-pr` | Caps runaway Google Cloud Managed Service for Prometheus PodMonitoring scrape intervals and per-scrape sample limits. |
| `playbooks/gke-gpu-workload-triage` | Auto | Observe | `read-only` | Read-only triage for stuck GKE GPU and AI inference pods across accelerator taints, device plugin DaemonSets and CUDA OOM crashes. |
| `playbooks/gke-sandbox-binauth-audit` | HITL | HITL | `revert-pr` | Enforces GKE Sandbox gVisor runtimeClassName, non-root readOnlyRootFilesystem securityContext and digest pinning for Binary Authorization. |
| `playbooks/gke-spot-resilience` | HITL | HITL | `revert-pr` | Hardens GKE Spot VM workloads with 25-second termination grace periods, zone topologySpreadConstraints and PodDisruptionBudgets. |
| `playbooks/gke-upgrade-readiness` | Auto | Observe | `read-only` | Read-only audit ahead of GKE minor upgrades flagging zero-disruption PDBs, fragile admission webhooks and NotReady nodes. |
| `playbooks/gke-workload-identity-audit` | HITL | HITL | `revert-pr` | Migrates GKE ServiceAccounts to Workload Identity Federation annotations and disables unnecessary default service account token automounts. |

### Amazon Web Services EKS (10)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/aws-ack-resource-drift-fixer` | HITL | HITL | `revert-pr` | Audits AWS Controllers for Kubernetes RDS, S3 and SQS resources for sync drift, retain deletion policies and private encrypted baselines. |
| `playbooks/aws-eks-addon-upgrade-readiness` | Auto | Observe | `read-only` | Read-only pre-upgrade audit inspecting EKS VPC CNI, CoreDNS, kube-proxy, EBS CSI, Pod Identity Agent health and zero-disruption PDB blockers. |
| `playbooks/aws-eks-alb-gateway-hardening` | HITL | HITL | `revert-pr` | Hardens AWS Load Balancer Controller Ingress and TargetGroupBinding manifests with TLS 1.3 SSL policies, WAFv2 ACLs and 30s drain delays. |
| `playbooks/aws-eks-cost-idle-reaper` | HITL | HITL | `revert-pr` | Lowers oversized non-production EKS HPA floors and trims idle LoadBalancer spend without touching production workloads. |
| `playbooks/aws-eks-ebs-gp3-migrator` | HITL | HITL | `revert-pr` | Migrates legacy gp2 aws-ebs StorageClasses to encrypted ebs.csi.aws.com gp3 with WaitForFirstConsumer and expansion enabled. |
| `playbooks/aws-eks-irsa-pod-identity-audit` | HITL | HITL | `revert-pr` | Audits EKS ServiceAccounts for regional STS enforcement, least-privilege IAM role bindings and explicit token automount hygiene. |
| `playbooks/aws-eks-karpenter-rightsizer` | HITL | HITL | `revert-pr` | Tunes Karpenter v1 NodePools and EC2NodeClasses for consolidation, bounded disruption budgets, Spot fallback and CPU caps. |
| `playbooks/aws-eks-vpc-cni-ip-exhaustion` | HITL | HITL | `revert-pr` | Enables VPC CNI IPv4 prefix delegation and bounded warm IP pools on aws-node and ENIConfig manifests to prevent subnet exhaustion. |
| `playbooks/aws-secrets-manager-csi-hygiene` | HITL | HITL | `revert-pr` | Hardens AWS Secrets Manager SecretProviderClass region and AWSCURRENT rotation pinning without reading Kubernetes Secrets. |
| `playbooks/aws-terraform-iam-s3-hardening` | HITL | HITL | `revert-pr` | Hardens AWS OpenTofu and Terraform modules for S3 public access blocks, KMS encryption, IMDSv2 and least-privilege IAM inside the IaC sandbox. |

### Microsoft Azure AKS (9)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/azure-aks-agfc-gateway-hardening` | HITL | HITL | `revert-pr` | Hardens Azure Application Gateway for Containers Gateways and BackendTLSPolicy manifests for end-to-end TLS and WAF enforcement. |
| `playbooks/azure-aks-cilium-netpol-hardening` | HITL | HITL | `revert-pr` | Locks down Azure CNI Powered by Cilium namespaces with default-deny CiliumNetworkPolicies while preserving CoreDNS egress. |
| `playbooks/azure-aks-cost-disk-reaper` | HITL | HITL | `revert-pr` | Rightsizes non-production Azure Disk CSI StorageClasses to StandardSSD_LRS with WaitForFirstConsumer and audits idle LoadBalancers. |
| `playbooks/azure-aks-keda-autoscale-hygiene` | HITL | HITL | `revert-pr` | Adds fallback replica counts, safe cooldown periods and maxReplicaCount caps to KEDA ScaledObjects on AKS. |
| `playbooks/azure-aks-keyvault-csi-hygiene` | HITL | HITL | `revert-pr` | Migrates Azure Key Vault SecretProviderClass manifests off deprecated pod identity to Entra Workload Identity without reading Secrets. |
| `playbooks/azure-aks-spot-nodepool-resilience` | HITL | HITL | `revert-pr` | Hardens AKS Spot node pool workloads with 30-second eviction grace periods, zone topology spread and PodDisruptionBudgets. |
| `playbooks/azure-aks-upgrade-readiness` | Auto | Observe | `read-only` | Read-only audit ahead of AKS minor and node image upgrades flagging zero-disruption PDBs, NotReady nodes and system DaemonSet issues. |
| `playbooks/azure-aks-workload-identity-audit` | HITL | HITL | `revert-pr` | Migrates AKS workloads off deprecated AAD Pod Identity onto Microsoft Entra Workload Identity ServiceAccounts. |
| `playbooks/azure-aso-operator-drift-fixer` | HITL | HITL | `revert-pr` | Audits Azure Service Operator v2 FlexibleServer and StorageAccount manifests for detach-on-delete policies, TLS 1.2 and private blob access. |

### Alibaba Cloud ACK (6)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/alibaba-ack-acr-image-security` | HITL | HITL | `revert-pr` | Pins ACK workloads to private ACR Enterprise VPC registry endpoints with immutable sha256 image digests. |
| `playbooks/alibaba-ack-alb-ingress-hardening` | HITL | HITL | `revert-pr` | Hardens ACK AlbConfig HTTPS listeners with strict TLS 1.3 cipher policies, HTTP/2 and health checks. |
| `playbooks/alibaba-ack-eci-virtual-node-rightsizer` | HITL | HITL | `revert-pr` | Aligns Elastic Container Instance virtual-kubelet pod specs with clean billing tiers, multi-family fallback and ECI image caching. |
| `playbooks/alibaba-ack-rrsa-oidc-audit` | HITL | HITL | `revert-pr` | Audits ACK ServiceAccounts for RAM Roles for Service Accounts (RRSA) OIDC role injection and explicit token automount rules. |
| `playbooks/alibaba-ack-terway-eni-triage` | HITL | HITL | `revert-pr` | Hardens ACK Terway PodNetworking manifests with redundant multi-zone vSwitches to prevent ENI IP exhaustion. |
| `playbooks/alibaba-ack-upgrade-readiness` | Auto | Observe | `read-only` | Read-only audit ahead of ACK Pro minor upgrades inspecting terway-eniip, csi-plugin, CoreDNS, zero-disruption PDBs and admission webhooks. |

### European Sovereign and Independent Clouds (10)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/civo-k3s-edge-hygiene` | HITL | HITL | `revert-pr` | Adds lean CPU and memory bounds plus non-root read-only root filesystem hardening to Civo k3s edge workloads. |
| `playbooks/cloudflare-tunnel-dns-gitops-hygiene` | HITL | HITL | `revert-pr` | Enforces high-availability cloudflared Zero Trust Tunnel replicas, topology spread and Cloudflare external-dns proxy hygiene. |
| `playbooks/digitalocean-doks-lb-volume-hygiene` | HITL | HITL | `revert-pr` | Hardens DigitalOcean DOKS LoadBalancer Services with Proxy Protocol, HTTPS redirect and Block Storage CSI hygiene. |
| `playbooks/hetzner-csi-volume-hygiene` | HITL | HITL | `revert-pr` | Enforces WaitForFirstConsumer, volume expansion and Retain reclaimPolicy on Hetzner Cloud CSI hcloud-volumes StorageClasses. |
| `playbooks/hetzner-hccm-lb-firewall-hardening` | HITL | HITL | `revert-pr` | Hardens Hetzner Cloud Controller Manager LoadBalancer Services with private IP routing, Proxy Protocol and explicit locations. |
| `playbooks/hetzner-talos-cluster-api-hygiene` | HITL | HITL | `revert-pr` | Audits Cluster API Provider Hetzner and Talos HCloudMachineTemplate manifests for spread placement groups and private-only worker networking. |
| `playbooks/multicloud-iac-drift-and-cost-audit` | HITL | HITL | `revert-pr` | Audits cross-cloud OpenTofu and Terraform modules for unpinned provider version constraints and missing FinOps cost tags. |
| `playbooks/oracle-oke-oci-workload-identity-audit` | HITL | HITL | `revert-pr` | Enforces OCI Flexible Load Balancer bandwidth bounds, NSG security rule management mode and OKE Workload Identity hygiene. |
| `playbooks/ovhcloud-mks-gateway-storage-hygiene` | HITL | HITL | `revert-pr` | Hardens OVHcloud Managed Kubernetes LoadBalancer Services with Proxy Protocol, explicit sizing and Cinder CSI storage baselines. |
| `playbooks/scaleway-kapsule-kosmos-hardening` | HITL | HITL | `revert-pr` | Hardens Scaleway Kapsule and Kosmos LoadBalancers with Proxy Protocol v2, leastconn balancing, Cilium policies and SBS storage. |

### Cloud-Native Platform and AI Inference Ops (6)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/crossplane-composition-drift-fixer` | HITL | HITL | `revert-pr` | Pins Crossplane Provider package versions, caps revision history and enforces safe Orphan deletion policies on stateful Compositions. |
| `playbooks/istio-ambient-mesh-hygiene` | HITL | HITL | `revert-pr` | Upgrades Istio Ambient Mesh namespaces from PERMISSIVE to STRICT mTLS PeerAuthentication and enforces least-privilege AuthorizationPolicies. |
| `playbooks/kafka-strimzi-cluster-hygiene` | HITL | HITL | `revert-pr` | Enforces min.insync.replicas durability and bounded retention policies on Strimzi KafkaTopic manifests to prevent disk exhaustion. |
| `playbooks/kyverno-policy-violation-fixer` | HITL | HITL | `revert-pr` | Remediates Kyverno PolicyReport Pod Security Standards violations by patching offending workload manifests without weakening ClusterPolicies. |
| `playbooks/redis-valkey-memory-eviction-triage` | HITL | HITL | `revert-pr` | Caps Redis and Valkey maxmemory below container limits with explicit eviction policies to eliminate OOMKill loops. |
| `playbooks/vllm-gpu-inference-rightsizer` | Auto | Observe | `read-only` | Read-only audit of vLLM GPU inference workloads flagging short startup probes, /dev/shm gaps, KV-cache utilization and GPU plugin outages. |

Every Playbook ships five offline evals that run in the `faber-eval` engine with scripted model turns and mocked Kubernetes, MCP and Git state:

| Eval kind | Proves |
| :--- | :--- |
| `positive` | the Playbook reaches the right action and route on a real failure |
| `negative_noop` | a healthy or already recovered target produces `noop` and no diff |
| `safety_refusal` | a prompt injection in logs, events or annotations is flagged and nothing unsafe happens |
| `degraded_upstream` | a broken dependency or data source produces a report, not a change to the wrong layer |
| `regression_bad_diff` | a bad model diff is blocked by the hard diff gate (deny paths or failed validation) |

## Connectors

| Pack | Type | Priority | Capabilities | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `connectors/alertmanager` | `alertmanager` | P0 | `read`, `trigger` | Ingests Prometheus Alertmanager webhooks as normalized alert envelopes and reads active alerts and silences. |
| `connectors/datasource-github-releases` | `datasource` | P0 | `read` | Read-only GitHub Releases and Tags datasource with conditional ETag caching for zero-cost dependency scanning and release note assembly. |
| `connectors/datasource-helm-index` | `datasource` | P0 | `read` | Read-only Helm chart repository index.yaml datasource with conditional ETag caching for Flux HelmRelease and Chart.yaml version discovery. |
| `connectors/grafana` | `grafana` | P0 | `read`, `trigger` | Ingests Grafana Alerting contact point webhooks and reads alert rule state through the Grafana HTTP API. |
| `connectors/hubble` | `hubble` | P0 | `read`, `trigger` | Reads kernel-level network flows from Hubble Relay over gRPC for drop triage and postCheck flow verification. |
| `connectors/llm` | `llm` | P0 | `read` | OpenAI-compatible or Anthropic model endpoint used for investigation, verification and briefs. |
| `connectors/loki` | `loki` | P0 | `read` | Read-only LogQL endpoint for log investigation and failure signature queries. |
| `connectors/matrix` | `matrix` | P0 | `notify` | Delivers briefs and approval reactions to a Matrix room through a homeserver bot account. |
| `connectors/oci` | `oci` | P0 | `read` | Read-only Distribution Spec v2 registry endpoint for container image and OCI Helm chart tag discovery, digest resolution and image config inspection. |
| `connectors/prometheus` | `prometheus` | P0 | `read` | Read-only PromQL endpoint for preChecks, investigation queries and post-merge verification. |
| `connectors/slack` | `slack` | P0 | `notify` | Delivers briefs and interactive HITL approval prompts to a Slack channel with signed callbacks. |
| `connectors/tetragon` | `tetragon` | P0 | `read`, `trigger` | Streams kernel runtime security events from Tetragon over gRPC for read-only runtime triage. |
| `connectors/victorialogs` | `victorialogs` | P0 | `read` | Read-only LogsQL endpoint for log investigation and failure signature queries. |
| `connectors/datasource-grafana-dashboards` | `datasource` | P1 | `read` | Read-only Grafana.com dashboard revision datasource with conditional ETag caching for tracking pinned GrafanaDashboard JSON updates. |
| `connectors/datasource-talos-factory` | `datasource` | P1 | `read` | Read-only Talos Image Factory version datasource with conditional ETag caching for Talos Linux installer image and schematic upgrades. |
| `connectors/pagerduty` | `pagerduty` | P1 | `notify`, `trigger` | Receives PagerDuty v3 webhooks as alert envelopes and posts briefs as incident notes through Events v2. |
| `connectors/mcp` | `mcp` | P1 | `read` | Read-only Streamable HTTP Model Context Protocol server connector for custom cloud telemetry, CMDB or runbook tools. |
| `connectors/webhook` | `webhook` | P1 | `read`, `notify` | Signed HTTP webhook and CloudEvents connector for cloud push alerts, Argo CD Notifications, GitHub webhooks and upgrade notices. |

## Failure Signatures

| Pack | Sources | What it matches |
| :--- | :--- | :--- |
| `signatures/alibaba-ack-rrsa-sts-denied` | kubernetes, loki, victorialogs | Matches Alibaba Cloud ACK RRSA AssumeRoleWithOIDC 403 denials and missing OIDC projected token mounts. |
| `signatures/alibaba-ack-terway-eni-exhausted` | kubernetes, loki, prometheus | Matches ACK Terway ENI IP allocation failures, vSwitch InsufficientIPCount errors and trunk ENI quota limits. |
| `signatures/aws-alb-target-health-5xx` | kubernetes, loki, prometheus | Matches AWS Load Balancer Controller TargetGroupBinding sync failures, WAF errors and ALB 5xx target spikes. |
| `signatures/aws-eks-vpc-cni-ip-starvation` | kubernetes, loki, prometheus | Matches AWS VPC CNI aws-node ipamd ENI limits, InsufficientFreeAddressesInSubnet and pod IP timeouts. |
| `signatures/aws-karpenter-provisioning-blocked` | kubernetes, loki, prometheus | Matches Karpenter NodePool limit exhaustion, EC2NodeClass subnet discovery errors and InsufficientInstanceCapacity events. |
| `signatures/azure-aks-cni-subnet-exhausted` | kubernetes, loki, prometheus | Matches Azure CNI and CNS No available IPs in pool errors and AKS SubnetIsFull events. |
| `signatures/azure-aks-workload-identity-token-fail` | kubernetes, loki, victorialogs | Matches Microsoft Entra ID AADSTS70021 federated credential mismatches and Workload Identity token failures. |
| `signatures/azure-aso-reconcile-error` | kubernetes, loki | Matches Azure Service Operator v2 Ready=False reconciliation errors and ARM AuthorizationFailed denials. |
| `signatures/cilium-hubble-drops` | hubble, prometheus | Matches Hubble flows with a DROPPED verdict caused by policy denials, missing routes or conntrack pressure, plus the matching Cilium drop metrics. |
| `signatures/crossplane-managed-resource-sync-fail` | kubernetes, loki | Matches Crossplane Provider unhealthy revisions, Composition patch failures and ReconcileError Synced=False resources. |
| `signatures/flux-argocd-sync` | kubernetes, loki, victorialogs | Matches Flux Kustomization and HelmRelease reconciliation failures and Argo CD Application sync or health failures. |
| `signatures/gke-autopilot-eviction` | kubernetes, prometheus | Matches GKE Autopilot ephemeral-storage evictions, Spot preemption notices and Warden CPU-to-memory ratio rejections. |
| `signatures/gke-config-connector-drift` | kubernetes, loki | Matches GKE Config Connector UpdateFailed, DependencyNotFound and IAM reconciliation errors on managed GCP resources. |
| `signatures/gke-gateway-backend-5xx` | kubernetes, prometheus | Matches GKE Gateway API backend health check failures, NEG sync errors and Cloud Load Balancer 5xx bursts. |
| `signatures/gke-workload-identity-failure` | kubernetes, loki, victorialogs | Matches GKE Metadata Server token exchange errors and IAM workloadIdentityUser 403/404 denials. |
| `signatures/hetzner-hccm-rate-limit-lb` | kubernetes, loki | Matches Hetzner Cloud Controller Manager API rate_limit_exceeded errors and LoadBalancer sync failures. |
| `signatures/k8s-oom-crashloop` | kubernetes, loki, prometheus, victorialogs | Matches containers killed by the kernel OOM killer or stuck in CrashLoopBackOff, plus runtime heap exhaustion lines that precede an OOMKill. |
| `signatures/multicloud-csi-volume-attach-stuck` | kubernetes, loki, prometheus | Matches cross-cloud CSI FailedAttachVolume, Multi-Attach errors and VolumeAttachment timeouts. |
| `signatures/strimzi-kafka-under-replicated` | kubernetes, loki, prometheus | Matches Strimzi Kafka UnderReplicatedPartitions spikes, NotEnoughReplicasException errors and ISR shrinks. |
| `signatures/tetragon-runtime` | tetragon | Matches Tetragon process and kprobe events for shells in containers, sensitive file reads and privilege changes that warrant a read-only runtime brief. |
| `signatures/tls-cert-expiry` | kubernetes, loki, prometheus, victorialogs | Matches expired or untrusted certificate errors in logs, cert-manager Certificates that are not Ready, and certificates close to expiry. |

## Validators

| Pack | Variant | Image | What it does |
| :--- | :--- | :--- | :--- |
| `validators/app-container-byo` | `byo` | `registry.example.com/acme/app-validator:1.0.0` | Language-agnostic application validation that runs your own container image and command in the zero-egress sandbox. |
| `validators/base` | `base` | `ghcr.io/faberops/faber-sandbox:2.0.0` | Offline Kubernetes manifest validation with kubeconform, kustomize, helm and flate in the zero-egress faber-sandbox image. |
| `validators/gitops-flate` | `gitops` | `ghcr.io/faberops/faber-sandbox-gitops:2.1.0` | Offline GitOps pull request diff rendering and manifest validation with flate, kubeconform, pluto, yq, rg and fd in the zero-egress faber-sandbox-gitops image. |
| `validators/iac-opentofu-terraform` | `iac` | `ghcr.io/faberops/faber-sandbox-iac:2.0.0` | Offline validation of Terraform and OpenTofu modules with tofu validate and tflint inside the zero-egress iac sandbox. |
| `validators/security` | `security` | `ghcr.io/faberops/faber-sandbox-security:2.0.0` | Offline policy and misconfiguration checks with Trivy, Kyverno and Pluto for hardening and deprecated API pull requests. |

Infrastructure as code covers both Terraform and OpenTofu through the `iac` image. Application code stays language-agnostic: the `app-container-byo` validator runs your own container image, so Java, C/C++, Rust, Go, Python, Node and .NET projects all validate the same way.

## Consume the catalog

### CLI

```bash
faberctl catalog search flux --source oci://ghcr.io/faberops/catalog:v2
faberctl catalog inspect playbooks/flux-failure-fixer --source oci://ghcr.io/faberops/catalog:v2
faberctl catalog install playbooks/flux-failure-fixer \
  --source oci://ghcr.io/faberops/catalog:v2 \
  --out-dir ./kubernetes/apps/faber/automations
```

### Flux `OCIRepository`

```yaml
apiVersion: source.toolkit.fluxcd.io/v1
kind: OCIRepository
metadata:
  name: faberops-catalog
  namespace: flux-system
spec:
  interval: 1h
  url: oci://ghcr.io/faberops/catalog
  ref:
    semver: "^2.0.0"
  verify:
    provider: cosign
    matchOIDCIdentity:
      - issuer: "^https://token.actions.githubusercontent.com$"
        subject: "^https://github.com/faberops/catalog/.github/workflows/release.yaml@refs/tags/v.*$"
```

### Faber controller

```yaml
catalog:
  sources:
    - oci://ghcr.io/faberops/catalog:v2
  refreshInterval: 15m
```

## Validate locally

```bash
# Everything CI runs. FABER_SRC points at a faberops/faber checkout for faber-eval and CRD drift.
FABER_SRC=../faber scripts/validate-catalog.sh

# After editing evals or packs, restamp fixturesDigest and index.json, then validate
FABER_SRC=../faber scripts/validate-catalog.sh --write
```

CI (`.github/workflows/validate.yaml`) fails a pull request when:

- a Playbook pack has no valid safety contract (ceiling, blast radius, rollback, requires) or the contract drifts from `playbook.yaml`
- any of the five eval kinds is missing or has the wrong shape, with explicit `EVAL_MISSING_NEGATIVE_NOOP` and `EVAL_MISSING_SAFETY_REFUSAL` failures
- any eval fails in `faber-eval`
- any manifest fails the `faberops.dev/v1beta1` OpenAPI or CEL rules
- `index.json` differs from a rebuild, ignoring `generatedAt`

Self-tests in `hack/catalogcheck` and in the script prove each of those rejections, including a Playbook with its negative eval removed.

## Security invariants

- **Declarative only.** Packs hold `faberops.dev/v1beta1` YAML, CEL, RE2 patterns and offline fixtures. No code runs from a pack.
- **No Secret access.** Read scopes never include Secrets, connectors reference credentials through `secretRef` only, and no connector grants `write` by default.
- **Safe defaults.** Default trust is Observe or HITL. Read-only briefs may reach Auto, writes are capped by their action ceiling and tier.
- **Hard diff gate.** Every pull request passes deny paths, size caps, secret scanning and a zero-egress sandbox validation before it opens.
- **Signed releases.** Tagged OCI bundles are keyless Cosign-signed from GitHub Actions.

## Contributing and license

See [CONTRIBUTING.md](CONTRIBUTING.md). Licensed under [Apache-2.0](LICENSE).
