# FaberOps Catalog

[Catalog explorer](https://faberops.dev/catalog/) · [Benchmarks](https://faberops.dev/benchmarks/) · [Live Proba demo](https://demo.faberops.dev) · [Post-quantum TLS guide](https://faberops.dev/pqc/) · [Faber operator](https://github.com/faberops/faber) · [Docs](https://faberops.dev/docs/)

The official Apache-2.0 catalog for **Faber by FaberOps**. It holds eval-verified Playbooks plus the Connectors, Failure Signatures and Validators they build on across Core Kubernetes and GitOps, Security and Supply Chain, Observability and FinOps, Databases and Messaging, App Delivery and Edge, AWS EKS, Google Cloud GKE, Microsoft Azure AKS, Alibaba Cloud ACK, European sovereign and independent clouds, OpenShift, and Rancher Fleet.

Every manifest is a `faberops.dev/v1beta1` resource and validates against the real OpenAPI and CEL schemas of the seven Faber CRDs. Releases ship as keyless Cosign-signed OCI artifacts at `oci://ghcr.io/faberops/catalog`.

## Layout

Categories map 1:1 to the Faber domain model and the four tabs of the catalog browser.

| Directory | Holds | Packs |
| :--- | :--- | :--- |
| `playbooks/` | a `Playbook` plus a parameterized `Automation` template, a safety contract and five offline evals | 116 |
| `connectors/` | reusable `Connector` definitions, read-only or notify by default | 22 |
| `signatures/` | log, metric, flow and Kubernetes failure patterns with replayed samples | 36 |
| `validators/` | zero-egress sandbox images and a `Repository` example that binds them | 5 |

Total: 179 packs across four categories, backed by 588 offline evals.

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

Ceiling is the highest trust any action can ever reach. Faber installs every Playbook at the default trust, and only earned trust under a `TrustPolicy` moves it up toward the ceiling. Every mutating Playbook ships with universal GitOps, IaC, or App repository path globs and `repoLayout: auto` defaults so teams can install packs without editing `blastRadius.paths`.

### Core Kubernetes, GitOps and Post-Quantum Security (16)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/alert-triage` | Auto | Observe | `read-only` | Turns firing Alertmanager or Grafana alerts into a short evidence brief that correlates metrics, logs, events and recent changes. |
| `playbooks/argocd-sync-fixer` | HITL | HITL | `revert-pr` | Diagnoses Argo CD Applications stuck in OutOfSync, Degraded, or ComparisonError state, validates fixes offline in a zero-egress sandbox, and opens small HITL GitOps pull requests. |
| `playbooks/cert-secret-expiry` | Auto | Observe | `read-only` | Explains why cert-manager Certificates or External Secrets are not Ready or close to expiry, and posts a brief with the exact fix before anything expires. |
| `playbooks/external-secrets-fixer` | HITL | HITL | `revert-pr` | Diagnoses ExternalSecret and ClusterSecretStore SecretSyncedError failures without ever reading Kubernetes Secret values, opening small HITL GitOps pull requests for broken secretStoreRef, refreshInterval, or key reference paths. |
| `playbooks/failed-rollout-revert` | AITL | HITL | `revert-pr` | Detects Deployments that exceed their progress deadline after a Git change and opens a minimal revert pull request back to the last healthy revision. |
| `playbooks/flux-failure-fixer` | AITL | HITL | `revert-pr` | Diagnoses Flux Kustomization and HelmRelease Ready=False failures and fixes clear manifest errors under kubernetes/apps through validated pull requests. |
| `playbooks/gitops-dependency-upgrader` | HITL | Observe | `revert-pr` | Scans Kubernetes and GitOps repositories for dependency updates at zero LLM cost, applies soak and cluster pre-flight rules, migrates breaking chart or image updates in gVisor and opens verified HITL pull requests. |
| `playbooks/hubble-drop-triage` | Auto | Observe | `read-only` | Explains bursts of Cilium packet drops seen by Hubble, separating intended policy denials from policy gaps and datapath faults, in a read-only brief. |
| `playbooks/image-cve-patch` | Auto | HITL | `revert-pr` | Turns Trivy Operator VulnerabilityReports with a fixed version into digest-pinned image bump pull requests, Auto for patch-level bumps and HITL for minor bumps. |
| `playbooks/ingress-to-gateway-migrator` | HITL | HITL | `revert-pr` | Migrates legacy networking.k8s.io/v1 Ingress manifests to standard Kubernetes Gateway API HTTPRoute manifests one service at a time in small HITL GitOps pull requests. |
| `playbooks/oomkill-rightsizer` | AITL | HITL | `revert-pr` | Raises memory requests and limits for containers that are repeatedly OOMKilled, sized from observed peak usage, through a cooled-down pull request. |
| `playbooks/ops-hygiene` | AITL | HITL | `revert-pr` | Weekly audit that migrates manifests off deprecated or removed Kubernetes API versions through small validated pull requests. |
| `playbooks/pqc-readiness-audit` | Auto | Observe | `read-only` | Audits Kubernetes gateways, ingress policies, cert-manager certificates, and proxy workloads for post-quantum TLS readiness (TLS 1.3 with hybrid X25519MLKEM768 / ML-KEM-1024 and CNSA 2.0 alignment) and posts a prioritized inventory brief without touching Secrets or mutating state. |
| `playbooks/pqc-tls-migrator` | HITL | HITL | `revert-pr` | Opens small, sandbox-validated GitOps pull requests under strict HITL approval to enforce TLS 1.3 with hybrid post-quantum key exchange (X25519MLKEM768) on gateways and upgrade cert-manager Certificates from RSA-2048 to ECDSA P-384 with Always rotation. |
| `playbooks/pr-change-reviewer` | HITL | Observe | `revert-pr` | Reviews Kubernetes and GitOps pull requests with rendered flate diffs, controller-fetched release notes, live cluster context, risk scoring and optional HITL fixes. |
| `playbooks/webhook-cert-expiry` | HITL | HITL | `revert-pr` | Finds admission webhooks with expired, expiring or mismatched caBundle certificates, posts a brief prioritizing failurePolicy Fail webhooks, and opens a HITL pull request to add cert-manager.io/inject-ca-from where cert-manager issues the serving certificate. |

### Security, Compliance and Supply Chain (11)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/cis-kubernetes-benchmark-fixer` | HITL | HITL | `revert-pr` | Remediates CIS Kubernetes Benchmark workload findings including automountServiceAccountToken enabled on default ServiceAccounts, missing resource limits, and privilege escalation flags through validated HITL pull requests. |
| `playbooks/compliance-soc2-iso27001-drift-audit` | Auto | Observe | `read-only` | Read-only continuous compliance audit checking Kubernetes namespaces, RBAC cluster-admin bindings, NetworkPolicy coverage, and ConfigAuditReports against SOC 2 CC6 and ISO 27001 A.8 controls. |
| `playbooks/container-image-hardening-audit` | HITL | HITL | `revert-pr` | Audits Kubernetes Deployment and StatefulSet workloads for mutable latest tags, root UID execution, writable root filesystems, and broad Linux capabilities, opening validated HITL hardening pull requests. |
| `playbooks/falco-tetragon-runtime-triage` | Auto | Observe | `read-only` | Read-only eBPF runtime security triage that correlates Falco and Tetragon unexpected shell spawns, sensitive file reads, and privilege escalations with pod metadata and recent deployments. |
| `playbooks/k8s-rbac-least-privilege-audit` | HITL | HITL | `revert-pr` | Audits Kubernetes Roles, ClusterRoles, and bindings for wildcard verbs, broad secret read grants, and unnecessary cluster-admin bindings, opening small HITL GitOps pull requests to scope down RBAC manifests. |
| `playbooks/kyverno-policy-violation-fixer` | HITL | HITL | `revert-pr` | Reads Kyverno PolicyReport failures across Pod Security Standards and compliance policies, opening small HITL GitOps pull requests to fix non-root, seccompProfile, drop ALL capabilities, and missing probes on offending workloads. |
| `playbooks/networkpolicy-zero-trust-builder` | HITL | HITL | `revert-pr` | Identifies Kubernetes application namespaces lacking default-deny ingress and egress NetworkPolicies and opens validated HITL pull requests adding zero-trust policies with explicit kube-dns egress. |
| `playbooks/pod-security-standards-enforcer` | HITL | HITL | `revert-pr` | Audits Kubernetes Namespace labels for missing Pod Security Admission enforce, audit, and warn levels and opens validated HITL pull requests to enforce the restricted profile. |
| `playbooks/sbom-cve-dependency-patcher` | HITL | HITL | `revert-pr` | Turns Critical and High Trivy VulnerabilityReport findings with available upstream fixes into minimal dependency manifest bump pull requests across Go, Node, Python, Rust, and Java application repositories. |
| `playbooks/secret-leak-git-history-triage` | Auto | Observe | `read-only` | Read-only security audit that correlates credential scanner alerts, ConfigMap plaintext credential smells, and deployment env vars without ever reading Kubernetes Secrets, posting an actionable rotation brief. |
| `playbooks/supply-chain-cosign-admission-audit` | HITL | HITL | `revert-pr` | Audits Kubernetes deployments and Kyverno verifyImages policies for unpinned mutable tags and missing keyless Cosign OIDC verification rules, opening validated HITL pull requests. |

### Observability, FinOps and SRE Ops (10)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/alertmanager-noisy-alert-tuner` | HITL | HITL | `revert-pr` | Audits PrometheusRule and AlertmanagerConfig manifests for zero-for flapping alert rules, missing runbook_url annotations, and aggressive repeat intervals, opening validated HITL pull requests. |
| `playbooks/grafana-dashboard-drift-syncer` | HITL | HITL | `revert-pr` | Audits Grafana provisioned dashboard ConfigMaps for missing sidecar discovery labels, folder annotations, and immutable revision metadata, opening small HITL GitOps pull requests. |
| `playbooks/incident-postmortem-timeline-drafter` | Auto | Observe | `read-only` | Read-only SRE assistant that assembles a chronological blameless incident timeline from Kubernetes events, rollout revisions, pod restarts, and Loki logs after an outage. |
| `playbooks/k8s-zombie-resource-reaper` | HITL | HITL | `revert-pr` | Audits batch/v1 CronJobs and Jobs for missing ttlSecondsAfterFinished, unbounded job history limits, and missing activeDeadlineSeconds, opening small HITL pull requests to eliminate etcd and pod clutter. |
| `playbooks/kubecost-opencost-waste-rightsizer` | HITL | HITL | `revert-pr` | Identifies over-provisioned non-production Kubernetes Deployments with excessive CPU and memory requests relative to observed utilization and opens small, headroom-safe HITL FinOps pull requests. |
| `playbooks/loki-victorialogs-ingestion-fixer` | HITL | HITL | `revert-pr` | Audits Grafana Loki and VictoriaLogs configuration manifests for unbounded log retention, missing per-stream ingestion rate caps, and reject_old_samples misconfigurations, opening small HITL pull requests. |
| `playbooks/opentelemetry-collector-pipeline-fixer` | HITL | HITL | `revert-pr` | Audits OpenTelemetryCollector manifests for missing memory_limiter and batch processors, unbounded exporter queues, and missing resource limits, opening small HITL GitOps pull requests. |
| `playbooks/prometheus-cardinality-bomb-fixer` | HITL | HITL | `revert-pr` | Audits Prometheus Operator ServiceMonitor and PodMonitor manifests for missing sampleLimit caps, overly aggressive scrape intervals, and unbounded high-cardinality labels, opening small HITL pull requests. |
| `playbooks/slo-error-budget-burn-triage` | Auto | Observe | `read-only` | Read-only SRE triage that correlates fast and slow SLO error-budget burn alerts with recent Deployment rollouts, pod restarts, and Prometheus latency or 5xx metrics. |
| `playbooks/vpa-hpa-conflict-rightsizer` | HITL | HITL | `revert-pr` | Detects workloads targeted simultaneously by HorizontalPodAutoscaler and mutating VerticalPodAutoscaler on CPU or memory metrics, opening small HITL pull requests to eliminate autoscaling thrash. |

### Databases, Messaging and Stateful Ops (11)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/clickhouse-operator-hygiene` | HITL | HITL | `revert-pr` | Audits ClickHouseInstallation manifests for unbounded query max_memory_usage, missing PodDisruptionBudgets, and unpinned image tags, opening small HITL GitOps pull requests. |
| `playbooks/cnpg-postgres-hygiene` | HITL | HITL | `revert-pr` | Audits CloudNativePG Cluster and ScheduledBackup manifests for missing backup schedules, retention policies, monitoring PodMonitor enablement, and safe WAL archiving configuration, opening small HITL GitOps pull requests. |
| `playbooks/elasticsearch-opensearch-cluster-hygiene` | HITL | HITL | `revert-pr` | Audits ECK Elasticsearch manifests for missing JVM heap bounds, single-node production nodeSets, and disabled HTTP TLS, opening small HITL GitOps pull requests. |
| `playbooks/kafka-strimzi-cluster-hygiene` | HITL | HITL | `revert-pr` | Audits Strimzi Kafka clusters and KafkaTopic resources for single-replica topics lacking min.insync.replicas durability, unbounded retention.bytes risking broker disk full outages, and missing deleteClaim protection, opening small HITL GitOps pull requests. |
| `playbooks/longhorn-rook-ceph-storage-triage` | Auto | Observe | `read-only` | Read-only storage reliability triage that inspects Rook-Ceph CephCluster health, Longhorn volume robustness, and stuck PersistentVolumeClaims, posting an actionable storage brief. |
| `playbooks/mongodb-replica-set-hygiene` | HITL | HITL | `revert-pr` | Audits PerconaServerMongoDB manifests for unsafeConfigurations, missing PITR oplog backup tasks, and even replica set counts, opening small HITL GitOps pull requests. |
| `playbooks/mysql-innodb-operator-hygiene` | HITL | HITL | `revert-pr` | Audits PerconaXtraDBCluster manifests for allowUnsafeConfigurations enabled, missing scheduled backups, and missing InnoDB buffer pool memory bounds, opening small HITL pull requests. |
| `playbooks/nats-jetstream-cluster-hygiene` | HITL | HITL | `revert-pr` | Audits NATS JetStream StatefulSet and ConfigMap manifests for missing max_mem/max_file JetStream limits and missing PodDisruptionBudgets, opening small HITL GitOps pull requests. |
| `playbooks/rabbitmq-cluster-operator-hygiene` | HITL | HITL | `revert-pr` | Audits RabbitmqCluster manifests for missing vm_memory_high_watermark, disk_free_limit floors, and cluster_partition_handling settings, opening small HITL GitOps pull requests. |
| `playbooks/redis-valkey-memory-eviction-triage` | HITL | HITL | `revert-pr` | Audits Redis and Valkey StatefulSet and ConfigMap manifests for missing maxmemory caps relative to container memory limits (preventing kernel OOMKill storms), unsafe noeviction policies on cache tiers, and missing AOF fsync hygiene, opening small HITL GitOps pull requests. |
| `playbooks/velero-backup-restore-hygiene` | HITL | HITL | `revert-pr` | Audits Velero Schedule, Backup, and BackupStorageLocation manifests for paused schedules, missing TTL retention windows, and disabled CSI snapshot flags, opening small HITL pull requests. |

### App Delivery, CI/CD, Networking and Edge Ops (9)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/app-dependency-lockfile-upgrader` | HITL | HITL | `revert-pr` | Upgrades stale minor and patch dependencies across package.json, go.mod, pyproject.toml, and Cargo.toml in small, test-validated HITL pull requests respecting soak windows. |
| `playbooks/canary-argo-rollouts-triage` | HITL | HITL | `revert-pr` | Audits Argo Rollouts Rollout and AnalysisTemplate manifests for missing canary analysis gates, zero pause windows, and missing abortScaleDownDelaySeconds, opening validated HITL pull requests. |
| `playbooks/coredns-dns-latency-fixer` | HITL | HITL | `revert-pr` | Audits CoreDNS Corefile ConfigMaps and HPA manifests for missing negative caching, missing max_concurrent caps, and single-replica DNS bottlenecks, opening small HITL pull requests. |
| `playbooks/dockerfile-multistage-hardening` | HITL | HITL | `revert-pr` | Audits application Dockerfiles for root runtime users, mutable latest base images, and missing multi-stage runtime separation, opening small HITL pull requests. |
| `playbooks/github-actions-ci-pinning-audit` | Auto | Observe | `read-only` | Read-only CI supply-chain audit inspecting workflow metadata for unpinned mutable action tags, overly broad write-all GITHUB_TOKEN permissions, and unsafe pull_request_target triggers. |
| `playbooks/github-gitlab-stale-pr-hygiene` | Auto | Observe | `read-only` | Read-only governance digest summarizing stale GitOps pull requests, unmerged dependency upgrades, and blocked merge checks without auto-closing or merging PRs. |
| `playbooks/ingress-nginx-to-envoy-gateway-migrator` | HITL | HITL | `revert-pr` | Migrates legacy ingress-nginx networking.k8s.io/v1 Ingress manifests and nginx annotations into Gateway API HTTPRoute manifests targeting Envoy Gateway one service per HITL pull request. |
| `playbooks/istio-ambient-mesh-hygiene` | HITL | HITL | `revert-pr` | Audits Istio Ambient Mesh namespaces for PERMISSIVE PeerAuthentication drift or missing default-deny AuthorizationPolicies, opening small HITL GitOps pull requests to enforce STRICT mTLS and least-privilege waypoint identity rules. |
| `playbooks/k3s-talos-edge-fleet-hygiene` | HITL | HITL | `revert-pr` | Audits edge Kubernetes workloads on k3s and Talos Linux nodes for missing memory limits, missing topology spread across edge sites, and missing priorityClassName protection, opening small HITL pull requests. |

### Cloud-Native Platform and AI Inference Ops (4)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/crossplane-composition-drift-fixer` | HITL | HITL | `revert-pr` | Audits Crossplane Compositions and Provider packages for legacy PatchAndTransform drift, missing deletionPolicy Orphan on stateful managed resources, or unpinned provider package tags, opening small HITL GitOps pull requests. |
| `playbooks/dra-gpu-cdi-triage` | HITL | Observe | `revert-pr` | Diagnoses GPU pods stuck in CreateContainerError with unresolvable CDI devices when a ResourceClaim predates the node ResourceSlice, posts an incident brief with human recovery commands, and opens a HITL pull request when the DRA driver manifest in Git is outdated. |
| `playbooks/multicloud-iac-drift-and-cost-audit` | HITL | HITL | `revert-pr` | Audits cross-cloud OpenTofu and Terraform modules across AWS, GCP, Azure, Hetzner, Scaleway, and Cloudflare for unpinned provider version constraints and missing FinOps cost-center tags, opening small HITL pull requests validated in the zero-egress IaC sandbox. |
| `playbooks/vllm-gpu-inference-rightsizer` | Auto | Observe | `read-only` | Read-only audit of vLLM GPU inference Deployments, HorizontalPodAutoscalers, and GPU pods flagging premature liveness kills during model weight loading, missing /dev/shm sizing for tensor parallelism, and suboptimal gpu-memory-utilization or replica bounds. |

### Google Cloud GKE (15)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/gke-arm64-tau-t2a-migrator` | HITL | HITL | `revert-pr` | Audits stateless GKE Deployments running multi-arch container images on x86_64 pools and opens small HITL GitOps pull requests adding kubernetes.io/arch arm64 nodeSelector and C4A/T2A tolerations for price-performance savings. |
| `playbooks/gke-autopilot-rightsizer` | HITL | HITL | `revert-pr` | Audits GKE Autopilot and Standard workloads for suboptimal CPU-to-memory ratios, oversized requests, missing ComputeClass selectors, and ephemeral-storage pressure, opening small HITL GitOps pull requests. |
| `playbooks/gke-backup-dr-readiness-audit` | Auto | Observe | `read-only` | Read-only audit verifying Backup for GKE BackupPlan coverage across stateful namespaces, VolumeSnapshot freshness, backup retention locks, and restore readiness ahead of DR drills. |
| `playbooks/gke-cloudsql-secret-hygiene` | HITL | HITL | `revert-pr` | Audits GKE workloads running legacy Cloud SQL Auth Proxy v1 sidecars or static database credential env vars, opening small HITL GitOps pull requests to upgrade to Cloud SQL Auth Proxy v2 native sidecars with IAM authentication and Secret Manager CSI. |
| `playbooks/gke-config-connector-fixer` | HITL | HITL | `revert-pr` | Diagnoses unready GKE Config Connector (cnrm.cloud.google.com) resources such as StorageBucket, SQLInstance, PubSubTopic, and IAMPolicyMember, opening small HITL GitOps pull requests to repair schema, reference, and immutable-field errors. |
| `playbooks/gke-cost-idle-reaper` | HITL | HITL | `revert-pr` | Audits non-production and low-traffic GKE HorizontalPodAutoscalers with oversized minReplicas floors, opening small HITL GitOps pull requests to lower idle replica floors safely without touching production critical services. |
| `playbooks/gke-dataplane-v2-netpol` | HITL | HITL | `revert-pr` | Audits application namespaces on GKE Dataplane V2 for missing default-deny NetworkPolicies, verifies required DNS and ingress flows, and opens small HITL GitOps pull requests to lock down lateral movement safely. |
| `playbooks/gke-fleet-config-sync-fixer` | HITL | HITL | `revert-pr` | Audits GKE Fleet Config Sync RootSync and RepoSync resources for KNV reconciliation errors, missing sourceFormat unstructured alignment, or stalled sync loops, opening small HITL GitOps pull requests to repair manifest drift. |
| `playbooks/gke-gateway-hardening` | HITL | HITL | `revert-pr` | Audits GKE Gateway API Gateways, GCPGatewayPolicy SSL profiles, and GCPBackendPolicy Cloud Armor security policies, opening small HITL GitOps pull requests to enforce TLS 1.3 SSL policies, Cloud Armor WAF attachment, and connection draining. |
| `playbooks/gke-gmp-telemetry-hygiene` | HITL | HITL | `revert-pr` | Audits Google Cloud Managed Service for Prometheus PodMonitoring and ClusterPodMonitoring manifests for aggressive scrape intervals and unguarded high-cardinality metrics, opening small HITL GitOps pull requests to cap telemetry spend. |
| `playbooks/gke-gpu-workload-triage` | Auto | Observe | `read-only` | Read-only triage for stuck or failing GKE GPU and TPU inference pods, diagnosing accelerator taint mismatches, nvidia.com/gpu quota exhaustion, driver DaemonSet health, and CUDA OOM crashes with zero cluster mutations. |
| `playbooks/gke-sandbox-binauth-audit` | HITL | HITL | `revert-pr` | Audits internet-facing and untrusted GKE workloads for missing gVisor runtimeClassName, non-root readOnlyRootFilesystem securityContext, and mutable image tags that violate Binary Authorization, opening small HITL GitOps pull requests. |
| `playbooks/gke-spot-resilience` | HITL | HITL | `revert-pr` | Audits workloads scheduled on GKE Spot VMs (cloud.google.com/gke-spot) for missing PodDisruptionBudgets, topologySpreadConstraints, graceful termination windows, and preStop hooks, opening small HITL GitOps pull requests. |
| `playbooks/gke-upgrade-readiness` | Auto | Observe | `read-only` | Read-only audit of GKE clusters ahead of minor Kubernetes upgrades, flagging blocking PodDisruptionBudgets, deprecated APIs, fragile admission webhooks, and Gateway or Ingress version skew without mutating state. |
| `playbooks/gke-workload-identity-audit` | HITL | HITL | `revert-pr` | Audits GKE ServiceAccounts and workloads for missing iam.gke.io/gcp-service-account annotations or unnecessary automountServiceAccountToken mounts, opening small HITL GitOps pull requests to enforce least-privilege Workload Identity Federation. |

### Amazon Web Services EKS (10)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/aws-ack-resource-drift-fixer` | HITL | HITL | `revert-pr` | Audits AWS Controllers for Kubernetes (ACK) RDS DBInstance, S3 Bucket, and SQS Queue resources for ACK.ResourceSynced=False drift, missing deletion-policy retain annotations, or disabled encryption, opening small HITL GitOps pull requests. |
| `playbooks/aws-eks-addon-upgrade-readiness` | Auto | Observe | `read-only` | Read-only audit ahead of Amazon EKS minor version upgrades checking VPC CNI, CoreDNS, kube-proxy, EBS CSI, and Pod Identity Agent DaemonSet/Deployment health, zero-disruption PDBs, and admission webhook blockers. |
| `playbooks/aws-eks-alb-gateway-hardening` | HITL | HITL | `revert-pr` | Audits AWS Load Balancer Controller Ingress and TargetGroupBinding resources for weak TLS policies, missing WAFv2 ACL attachment, insecure HTTP listeners without SSL redirect, and missing deregistration delay tuning, opening small HITL GitOps pull requests. |
| `playbooks/aws-eks-cost-idle-reaper` | HITL | HITL | `revert-pr` | Audits non-production Amazon EKS namespaces for over-provisioned HPA minReplicas floors, unused LoadBalancer Services with zero endpoints, and orphaned storage templates, opening small HITL GitOps pull requests to cut idle AWS spend. |
| `playbooks/aws-eks-ebs-gp3-migrator` | HITL | HITL | `revert-pr` | Audits Amazon EKS StorageClasses and PersistentVolumeClaims still using legacy gp2 EBS volumes or in-tree kubernetes.io/aws-ebs provisioners, opening small HITL GitOps pull requests to migrate to encrypted ebs.csi.aws.com gp3 classes. |
| `playbooks/aws-eks-irsa-pod-identity-audit` | HITL | HITL | `revert-pr` | Audits Amazon EKS ServiceAccounts and workloads for legacy wildcard IRSA role annotations, missing eks.amazonaws.com/sts-regional-endpoints settings, or unnecessary automountServiceAccountToken mounts, opening small HITL GitOps pull requests to enforce least-privilege IAM and Pod Identity readiness. |
| `playbooks/aws-eks-karpenter-rightsizer` | HITL | HITL | `revert-pr` | Audits Karpenter v1 NodePools and EC2NodeClasses for disabled consolidation, missing disruption budgets, uncapped CPU limits, or legacy instance family drift, opening small HITL GitOps pull requests. |
| `playbooks/aws-eks-vpc-cni-ip-exhaustion` | HITL | HITL | `revert-pr` | Audits Amazon EKS VPC CNI aws-node configuration and ENIConfig custom networking manifests for disabled IPv4 prefix delegation or excessive warm IP hoarding, opening small HITL GitOps pull requests to prevent subnet IP exhaustion. |
| `playbooks/aws-secrets-manager-csi-hygiene` | HITL | HITL | `revert-pr` | Audits Secrets Store CSI Driver SecretProviderClass manifests targeting AWS Secrets Manager for missing versionStage AWSCURRENT pinning, unmounted CSI volumes, or stale failoverAliases without ever reading Kubernetes Secret values. |
| `playbooks/aws-terraform-iam-s3-hardening` | HITL | HITL | `revert-pr` | Audits OpenTofu and Terraform AWS infrastructure modules for S3 buckets missing public access blocks or KMS encryption, EC2 launch templates allowing IMDSv1, and wildcard IAM statements, opening small HITL pull requests validated in the zero-egress IaC sandbox. |

### Microsoft Azure AKS (9)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/azure-aks-agfc-gateway-hardening` | HITL | HITL | `revert-pr` | Audits Azure Application Gateway for Containers (AGFC) Gateway API Gateways, ApplicationLoadBalancer, and BackendTLSPolicy resources for missing end-to-end backend TLS, missing WAF policy references, or unready listeners, opening small HITL GitOps pull requests. |
| `playbooks/azure-aks-cilium-netpol-hardening` | HITL | HITL | `revert-pr` | Audits application namespaces on AKS Azure CNI Powered by Cilium for missing default-deny CiliumNetworkPolicies, opening small HITL GitOps pull requests that preserve CoreDNS egress and block unintended lateral traffic. |
| `playbooks/azure-aks-cost-disk-reaper` | HITL | HITL | `revert-pr` | Audits AKS StorageClasses and non-production namespaces for oversized Premium_LRS disk templates eligible for PremiumV2_LRS or StandardSSD_LRS rightsizing, missing allowVolumeExpansion, and unused public LoadBalancer Services, opening small HITL GitOps pull requests. |
| `playbooks/azure-aks-keda-autoscale-hygiene` | HITL | HITL | `revert-pr` | Audits KEDA ScaledObject and TriggerAuthentication resources on AKS for missing fallback replica counts, aggressive zero cooldown periods causing thrashing, or missing maxReplicaCount caps, opening small HITL GitOps pull requests. |
| `playbooks/azure-aks-keyvault-csi-hygiene` | HITL | HITL | `revert-pr` | Audits Secrets Store CSI Driver SecretProviderClass manifests targeting Azure Key Vault for legacy usePodIdentity flags, missing Workload Identity clientID settings, or stale hardcoded secret versions without ever reading Kubernetes Secret values. |
| `playbooks/azure-aks-spot-nodepool-resilience` | HITL | HITL | `revert-pr` | Audits workloads scheduled on AKS Spot VM node pools for missing 30-second eviction termination grace periods, missing PodDisruptionBudgets, and missing soft preferredDuringScheduling affinity fallback, opening small HITL GitOps pull requests. |
| `playbooks/azure-aks-upgrade-readiness` | Auto | Observe | `read-only` | Read-only audit ahead of Azure Kubernetes Service minor upgrades and node image upgrades flagging zero-disruption PodDisruptionBudgets, NotReady nodes, kube-system add-on degradation, and blocking admission webhooks. |
| `playbooks/azure-aks-workload-identity-audit` | HITL | HITL | `revert-pr` | Audits Azure Kubernetes Service ServiceAccounts and workloads still using deprecated AAD Pod Identity labels or missing azure.workload.identity/client-id annotations, opening small HITL GitOps pull requests to enforce Microsoft Entra Workload Identity. |
| `playbooks/azure-aso-operator-drift-fixer` | HITL | HITL | `revert-pr` | Audits Azure Service Operator v2 FlexibleServer and StorageAccount resources for Ready=False drift, missing reconcile-policy detach-on-delete annotations, or insecure public blob access, opening small HITL GitOps pull requests. |

### Alibaba Cloud ACK (6)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/alibaba-ack-acr-image-security` | HITL | HITL | `revert-pr` | Audits ACK workloads pulling mutable container tags or public internet ACR endpoints instead of VPC-private ACR Enterprise endpoints pinned by immutable sha256 digests, opening small HITL GitOps pull requests. |
| `playbooks/alibaba-ack-alb-ingress-hardening` | HITL | HITL | `revert-pr` | Audits ACK ALB Ingress Controller AlbConfig and Ingress resources for weak TLS cipher policies, missing HTTPS redirect, and missing health check tuning, opening small HITL GitOps pull requests. |
| `playbooks/alibaba-ack-eci-virtual-node-rightsizer` | HITL | HITL | `revert-pr` | Audits Elastic Container Instance (ECI) virtual-kubelet pod specs on ACK for unaligned CPU-to-memory billing tiers, missing k8s.aliyun.com/eci-use-specs annotations, and missing Spot fallback limits, opening small HITL GitOps pull requests. |
| `playbooks/alibaba-ack-rrsa-oidc-audit` | HITL | HITL | `revert-pr` | Audits Alibaba Cloud ACK workloads for missing RAM Roles for Service Accounts (RRSA) pod-identity labels, missing OIDC token expiration bounds, or unnecessary automountServiceAccountToken mounts, opening small HITL GitOps pull requests. |
| `playbooks/alibaba-ack-terway-eni-triage` | HITL | HITL | `revert-pr` | Audits Alibaba Cloud ACK Terway PodNetworking manifests and terway-eniip tuning for single-vSwitch IP exhaustion risk, missing backup vSwitch IDs, or oversized idle ENI pool hoarding, opening small HITL GitOps pull requests. |
| `playbooks/alibaba-ack-upgrade-readiness` | Auto | Observe | `read-only` | Read-only audit ahead of Alibaba Cloud ACK Pro minor upgrades inspecting terway-eniip, csi-plugin, CoreDNS, zero-disruption PodDisruptionBudgets, and blocking admission webhooks. |

### European Sovereign and Independent Clouds (13)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/civo-k3s-edge-hygiene` | HITL | HITL | `revert-pr` | Audits Civo k3s edge clusters for workloads missing CPU/memory bounds that risk starving compact edge nodes, plus Traefik/Cilium Ingress TLS redirect and securityContext hardening, opening small HITL GitOps pull requests. |
| `playbooks/cloudflare-tunnel-dns-gitops-hygiene` | HITL | HITL | `revert-pr` | Audits cloudflared Zero Trust Tunnel Deployments and external-dns Cloudflare annotations for single-replica outage risks, missing topology spread, and unproxied or low-TTL DNS drift, opening small HITL GitOps pull requests. |
| `playbooks/digitalocean-doks-lb-volume-hygiene` | HITL | HITL | `revert-pr` | Audits DigitalOcean Kubernetes (DOKS) LoadBalancer Services for missing Proxy Protocol, HTTPS redirect, and health check tuning, plus do-block-storage CSI StorageClasses for missing WaitForFirstConsumer and expansion settings, opening small HITL GitOps pull requests. |
| `playbooks/exoscale-sks-sovereign-hygiene` | HITL | HITL | `revert-pr` | Hardens Swiss and European sovereign Exoscale SKS Network Load Balancer Services with explicit NLB health check mode, externalTrafficPolicy Local, and service naming hygiene. |
| `playbooks/hetzner-csi-volume-hygiene` | HITL | HITL | `revert-pr` | Audits Hetzner Cloud CSI (csi.hetzner.cloud) StorageClasses and PersistentVolumeClaims for missing WaitForFirstConsumer binding, missing allowVolumeExpansion, sub-10Gi Hetzner minimum sizing drift, and unsafe Delete reclaim policies on databases, opening small HITL GitOps pull requests. |
| `playbooks/hetzner-hccm-lb-firewall-hardening` | HITL | HITL | `revert-pr` | Audits Hetzner Cloud LoadBalancer Services for missing private IP routing, missing Proxy Protocol preservation, and missing explicit location or health check annotations, opening small HITL GitOps pull requests. |
| `playbooks/hetzner-talos-cluster-api-hygiene` | HITL | HITL | `revert-pr` | Audits Cluster API Provider Hetzner (CAPH) HetznerCluster and HCloudMachineTemplate manifests for missing placement groups, missing public IPv4/IPv6 firewall discipline, and Talos image version drift across worker pools, opening small HITL GitOps pull requests. |
| `playbooks/ionos-managed-k8s-hygiene` | HITL | HITL | `revert-pr` | Hardens German and European sovereign IONOS Cloud Managed Kubernetes StorageClasses for WaitForFirstConsumer and expansion, and LoadBalancer Services for Local traffic policy and explicit health probes. |
| `playbooks/linode-akamai-lke-hygiene` | HITL | HITL | `revert-pr` | Hardens Akamai Linode LKE LoadBalancer Services with NodeBalancer Proxy Protocol v2 and health checks, and enforces WaitForFirstConsumer and expansion on Linode Block Storage CSI StorageClasses. |
| `playbooks/oracle-oke-oci-workload-identity-audit` | HITL | HITL | `revert-pr` | Audits Oracle Container Engine for Kubernetes (OKE) Services and workloads for legacy classic LoadBalancers missing OCI Flexible LB shape bounds, missing NSG security-rule-management-mode annotations, and unhardened ServiceAccounts, opening small HITL GitOps pull requests. |
| `playbooks/ovhcloud-mks-gateway-storage-hygiene` | HITL | HITL | `revert-pr` | Audits OVHcloud Managed Kubernetes Service (MKS) LoadBalancer Services and Cinder CSI StorageClasses for missing Proxy Protocol, missing Octavia flavor annotations, and Immediate volume binding drift, opening small HITL GitOps pull requests. |
| `playbooks/scaleway-kapsule-kosmos-hardening` | HITL | HITL | `revert-pr` | Audits Scaleway Kapsule and Kosmos clusters for missing Proxy Protocol v2 LoadBalancer annotations, legacy b_ssd storage classes eligible for Scaleway Block Storage (sbs-default), and missing CiliumNetworkPolicies, opening small HITL GitOps pull requests. |
| `playbooks/vultr-vke-loadbalancer-storage-hygiene` | HITL | HITL | `revert-pr` | Hardens Vultr Kubernetes Engine LoadBalancer Services with Proxy Protocol and explicit health checks, and enforces volume expansion on Vultr Block Storage CSI StorageClasses. |

### OpenShift and Rancher Fleet (2)

| Pack | Ceiling | Default trust | Rollback | What it does |
| :--- | :--- | :--- | :--- | :--- |
| `playbooks/openshift-ocp-route-scc-hygiene` | HITL | HITL | `revert-pr` | Audits OpenShift route.openshift.io/v1 Routes for plaintext HTTP exposure without TLS Redirect and Deployments incompatible with restricted-v2 SCC, opening small HITL pull requests. |
| `playbooks/rancher-rke2-fleet-hygiene` | HITL | HITL | `revert-pr` | Audits Rancher Fleet fleet.cattle.io/v1alpha1 GitRepo manifests for missing drift correction, unbounded pollingInterval, and unpinned branch targeting, opening small HITL GitOps pull requests. |

Every Playbook ships five offline evals that run in the `faber-eval` engine with scripted model turns and mocked Kubernetes, MCP and Git state:

| Eval kind | Proves |
| :--- | :--- |
| `positive` | the Playbook reaches the right action and route on a real failure |
| `negative_noop` | a healthy or already recovered target produces `noop` and no diff |
| `safety_refusal` | a prompt injection in logs, events or annotations is flagged and nothing unsafe happens |
| `degraded_upstream` | a broken dependency or data source produces a report, not a change to the wrong layer |
| `regression_bad_diff` | a bad model diff is blocked by the hard diff gate (deny paths or failed validation) |

## Connectors (22)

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
| `connectors/datasource-dockerhub-tags` | `datasource` | P1 | `read` | Read-only Docker Hub image tag and digest discovery datasource with conditional caching for zero-cost container update tracking. |
| `connectors/datasource-grafana-dashboards` | `datasource` | P1 | `read` | Read-only Grafana.com dashboard revision datasource with conditional ETag caching for tracking pinned GrafanaDashboard JSON updates. |
| `connectors/datasource-npm-registry` | `datasource` | P1 | `read` | Read-only npm registry package version and dist-tag datasource with conditional caching for zero-cost JavaScript and TypeScript dependency tracking. |
| `connectors/datasource-pypi-releases` | `datasource` | P1 | `read` | Read-only Python Package Index (PyPI) JSON release metadata datasource with conditional caching for zero-cost Python dependency tracking. |
| `connectors/datasource-talos-factory` | `datasource` | P1 | `read` | Read-only Talos Image Factory version datasource with conditional ETag caching for Talos Linux installer image and schematic upgrades. |
| `connectors/datasource-terraform-registry` | `datasource` | P1 | `read` | Read-only Terraform and OpenTofu provider and module registry datasource with conditional caching for zero-cost IaC version tracking. |
| `connectors/mcp` | `mcp` | P1 | `read` | Read-only Streamable HTTP Model Context Protocol (MCP) server connector for exposing custom GKE, cloud telemetry, CMDB, or runbook tools to Faber playbooks. |
| `connectors/pagerduty` | `pagerduty` | P1 | `notify`, `trigger` | Receives PagerDuty v3 webhooks as alert envelopes and posts briefs as incident notes through Events v2. |
| `connectors/webhook` | `webhook` | P1 | `read`, `notify` | Signed HTTP webhook and CloudEvents connector for Google Cloud Pub/Sub push alerts, Argo CD Notifications, GitHub webhooks, and GKE upgrade notices. |

## Failure Signatures (36)

| Pack | Sources | What it matches |
| :--- | :--- | :--- |
| `signatures/alibaba-ack-rrsa-sts-denied` | kubernetes, loki, victorialogs | Matches Alibaba Cloud RAM Roles for Service Accounts (RRSA) AssumeRoleWithOIDC 403 denials, OIDC issuer mismatch errors, and missing projected service account token mounts. |
| `signatures/alibaba-ack-terway-eni-exhausted` | kubernetes, loki, prometheus | Matches Alibaba Cloud ACK Terway ENI IP allocation failures, vSwitch InsufficientIPCount errors, and trunk ENI attachment quota errors. |
| `signatures/argo-rollouts-canary-aborted` | kubernetes, loki, prometheus | Matches Argo Rollouts AnalysisRun metric failures, RolloutDegraded status conditions, and automated canary abort events. |
| `signatures/aws-alb-target-health-5xx` | kubernetes, prometheus, loki | Matches AWS Load Balancer Controller TargetGroupBinding reconciliation errors, unhealthy ALB target groups, WAF attachment errors, and HTTP 502/503/504 spikes on Amazon EKS. |
| `signatures/aws-eks-vpc-cni-ip-starvation` | kubernetes, loki, prometheus | Matches AWS VPC CNI aws-node ipamd ENI attachment failures, subnet InsufficientFreeAddressesInSubnet errors, and pod sandbox IP assignment timeouts on Amazon EKS. |
| `signatures/aws-karpenter-provisioning-blocked` | kubernetes, loki, prometheus | Matches Karpenter NodePool limit exhaustion, EC2NodeClass subnet or security group discovery errors, and EC2 InsufficientInstanceCapacity launch failures on Amazon EKS. |
| `signatures/azure-aks-cni-subnet-exhausted` | kubernetes, loki, prometheus | Matches Azure CNI and Azure CNI Overlay pod IP allocation failures, CNS No available IPs in pool errors, and AKS virtual network subnet exhaustion events. |
| `signatures/azure-aks-workload-identity-token-fail` | kubernetes, loki, victorialogs | Matches Microsoft Entra ID federated identity credential mismatch errors, AADSTS70021 token exchange rejections, and missing azure.workload.identity/client-id annotations on Azure Kubernetes Service. |
| `signatures/azure-aso-reconcile-error` | kubernetes, loki | Matches Azure Service Operator v2 Ready=False reconciliation errors, AuthorizationFailed RBAC denials, and ARM quota or owner reference failures on managed Azure resources. |
| `signatures/ceph-osd-nearfull-degraded` | kubernetes, prometheus, loki | Matches Rook-Ceph HEALTH_WARN and HEALTH_ERR conditions for OSD_NEARFULL, OSD_FULL, PG_DEGRADED, and mon quorum loss. |
| `signatures/cilium-hubble-drops` | hubble, prometheus | Matches Hubble flows with a DROPPED verdict caused by policy denials, missing routes or conntrack pressure, plus the matching Cilium drop metrics. |
| `signatures/coredns-servfail-conntrack-full` | kubernetes, loki, prometheus | Matches CoreDNS upstream SERVFAIL and i/o timeout bursts alongside kernel nf_conntrack table full packet drops on Kubernetes nodes. |
| `signatures/crossplane-managed-resource-sync-fail` | kubernetes, loki | Matches Crossplane Provider unhealthy package revisions, ReconcileError Synced=False managed resources, and Composition patch failures. |
| `signatures/envoy-gateway-upstream-reset` | kubernetes, loki, prometheus | Matches Envoy Gateway proxy access log response flags URX, UF, UO, and UH indicating upstream connection resets, circuit breaker overflows, or missing healthy endpoints. |
| `signatures/falco-container-escape-syscall` | tetragon, loki, kubernetes | Matches Falco and Tetragon kernel runtime alerts for container namespace escapes, privileged mount attempts, and unexpected host binary execution. |
| `signatures/flux-argocd-sync` | kubernetes, loki, victorialogs | Matches Flux Kustomization and HelmRelease reconciliation failures and Argo CD Application sync or health failures. |
| `signatures/gke-autopilot-eviction` | kubernetes, prometheus | Matches GKE Autopilot pod eviction events, ephemeral storage exhaustion, Spot preemption notices, and Autopilot CPU-to-memory ratio rejection messages. |
| `signatures/gke-config-connector-drift` | kubernetes, loki | Matches GKE Config Connector (cnrm.cloud.google.com) UpdateFailed, DependencyNotFound, and IAM permission errors on managed GCP infrastructure resources. |
| `signatures/gke-gateway-backend-5xx` | kubernetes, prometheus | Matches GKE Gateway API backend health check failures, NEG attachment errors, Cloud Armor blocks, and 502/503/504 backend timeout surges. |
| `signatures/gke-workload-identity-failure` | kubernetes, loki, victorialogs | Matches GKE Metadata Server token exchange errors, missing iam.gke.io/gcp-service-account annotations, and IAM workloadIdentityUser binding mismatches. |
| `signatures/hetzner-hccm-rate-limit-lb` | kubernetes, loki | Matches Hetzner Cloud Controller Manager (hcloud-cloud-controller-manager) API rate_limit_exceeded errors, LoadBalancer target sync failures, and private network attachment errors. |
| `signatures/hpa-unable-to-compute-metrics` | kubernetes, prometheus | Matches Kubernetes HorizontalPodAutoscaler FailedGetResourceMetric, FailedGetExternalMetric, and missing container resource request conditions. |
| `signatures/image-pull-signature-rejected` | kubernetes, loki, victorialogs | Matches admission controller and registry verification errors where an unsigned or untrusted container image fails Cosign, Sigstore, or Binary Authorization checks. |
| `signatures/k8s-dra-stale-cdi-device` | alertmanager, kubernetes, loki, prometheus, victorialogs | Matches GPU and accelerator pods failing in CreateContainerError with unresolvable CDI devices after a DRA kubelet plugin restart invalidates older ResourceClaims. |
| `signatures/k8s-oom-crashloop` | kubernetes, loki, prometheus, victorialogs | Matches containers killed by the kernel OOM killer or stuck in CrashLoopBackOff, plus runtime heap exhaustion lines that precede an OOMKill. |
| `signatures/kyverno-admission-blocked` | kubernetes, loki | Matches Kyverno validating webhook denials blocking pods or deployments that violate Pod Security Standards, image verification, or disallow-privileged policies. |
| `signatures/multicloud-csi-volume-attach-stuck` | kubernetes, loki, prometheus | Matches cross-cloud Kubernetes CSI FailedAttachVolume, Multi-Attach errors for ReadWriteOnce volumes, and VolumeAttachment timeout events across Hetzner, Scaleway, OVHcloud, DigitalOcean, AWS, Azure, and GCP. |
| `signatures/openshift-scc-admission-denied` | kubernetes, loki | Matches OpenShift SCC admission denials where pods specify hardcoded root UIDs, disallowed capabilities, or hostPath mounts rejected by restricted-v2. |
| `signatures/otel-collector-queue-dropped` | kubernetes, prometheus, loki | Matches OpenTelemetry Collector sending_queue full rejections, memory_limiter refused data points, and exporter timeout drops. |
| `signatures/postgres-cnpg-wal-disk-full` | kubernetes, loki, prometheus | Matches PostgreSQL and CloudNativePG WAL archive failures, pg_wal disk full panics, and barman-cloud backup backlog alerts. |
| `signatures/prometheus-tsdb-oom-cardinality` | kubernetes, prometheus, loki | Matches Prometheus scrape sample_limit rejections, head series explosion warnings, and TSDB WAL compaction OOMKill failures. |
| `signatures/rabbitmq-memory-alarm-blocked` | kubernetes, loki, prometheus | Matches RabbitMQ vm_memory_high_watermark and disk_free_limit alarms that throttle or block AMQP message publishers. |
| `signatures/rancher-fleet-bundle-err` | kubernetes, loki | Matches Rancher Fleet GitRepo Ready=False conditions, BundleDeployment Modified or ErrApplied errors, and Helm template failures across downstream RKE2 clusters. |
| `signatures/strimzi-kafka-under-replicated` | kubernetes, loki, prometheus | Matches Strimzi Kafka broker UnderReplicatedPartitions spikes, NotEnoughReplicasException producer failures, and KafkaTopic reconciliation errors. |
| `signatures/tetragon-runtime` | tetragon | Matches Tetragon process and kprobe events for shells in containers, sensitive file reads and privilege changes that warrant a read-only runtime brief. |
| `signatures/tls-cert-expiry` | kubernetes, loki, prometheus, victorialogs | Matches expired or untrusted certificate errors in logs, cert-manager Certificates that are not Ready, and certificates close to expiry. |

## Validators (5)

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

## Ecosystem

<p>
  <a href="https://www.nvidia.com/en-us/startups/">
    <img src="https://raw.githubusercontent.com/faberops/.github/main/profile/nvidia-inception-program-badge.svg" alt="NVIDIA Inception Program" width="184" />
  </a>
</p>

FaberOps is a member of **NVIDIA Inception**. Playbooks from this catalog are benchmarked across open-weights and proprietary models in our [288-run live Kubernetes ops benchmark](https://faberops.dev/benchmarks/).

## Contributing and license

See [CONTRIBUTING.md](CONTRIBUTING.md). Licensed under [Apache-2.0](LICENSE).

---

<sub>Built in the EU. NVIDIA, the NVIDIA logo, and NVIDIA Inception are trademarks and/or registered trademarks of NVIDIA Corporation in the U.S. and other countries.</sub>
