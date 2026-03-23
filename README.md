# DoiT International — GKE Platform Engineering POC

A production-grade GKE platform engineering demonstration built for the **DoiT International Senior Platform Engineer** role. This POC showcases Terraform reusable modules with Terratest validation, ArgoCD GitOps deployments, Atlantis IaC PR automation, Prometheus/Grafana/ELK observability, and a Go CLI platform operator.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                    GKE Platform Stack                           │
├─────────────────────────────────────────────────────────────────┤
│  Terraform Modules          │  GitOps & IaC Automation         │
│  ├── modules/gke-cluster    │  ├── ArgoCD ApplicationSets      │
│  ├── modules/vpc-network    │  ├── Atlantis PR plan/apply      │
│  ├── modules/iam-workload   │  └── OPA/Conftest policy gates   │
│  └── modules/secret-mgr     │                                   │
├─────────────────────────────────────────────────────────────────┤
│  Kubernetes Operations      │  Observability Stack             │
│  ├── Node group autoscaling │  ├── Prometheus + Alertmanager   │
│  ├── Network policies       │  ├── Grafana SLO dashboards      │
│  ├── Istio mTLS service mesh│  └── ELK log aggregation         │
│  └── RBAC + Workload Identity│                                  │
├─────────────────────────────────────────────────────────────────┤
│  Go Platform Operator CLI                                       │
│  ├── Cluster health checks  │  ├── ArgoCD sync validation      │
│  └── Node group scaling     │  └── Config drift detection      │
└─────────────────────────────────────────────────────────────────┘
```

## Project Structure

```
doitintl-gke-platform-engineering-poc/
├── terraform/
│   ├── modules/
│   │   ├── gke-cluster/          # Reusable GKE cluster module
│   │   ├── vpc-network/          # VPC + subnets + NAT
│   │   ├── iam-workload-identity/# Workload Identity bindings
│   │   └── secret-manager/       # GCP Secret Manager integration
│   ├── environments/
│   │   ├── dev/                  # Dev environment root module
│   │   └── prod/                 # Prod environment root module
│   └── tests/
│       ├── gke_cluster_test.go   # Terratest unit tests
│       └── vpc_network_test.go
├── gitops/
│   ├── argocd/
│   │   ├── app-of-apps.yaml      # ArgoCD App-of-Apps pattern
│   │   └── applicationsets/      # Multi-environment ApplicationSets
│   └── atlantis/
│       └── atlantis.yaml         # Atlantis workflow config
├── kubernetes/
│   ├── network-policies/         # K8s NetworkPolicy manifests
│   ├── rbac/                     # ClusterRole + RoleBinding
│   └── istio/                    # Istio PeerAuthentication mTLS
├── observability/
│   ├── prometheus/
│   │   ├── rules/                # SLO alerting rules
│   │   └── dashboards/           # Grafana dashboard JSONs
│   └── elk/
│       └── logstash-pipeline.conf
├── policies/
│   └── opa/                      # Conftest OPA policies
├── platform-operator/
│   ├── main.go                   # Go CLI platform operator
│   ├── cmd/
│   │   ├── health.go             # Cluster health check command
│   │   ├── sync.go               # ArgoCD sync validation
│   │   └── scale.go              # Node group scaling
│   └── go.mod
└── ci/
    └── github-actions.yml        # CI pipeline with Terratest
```

## Components

### 1. Terraform Reusable Modules

**GKE Cluster Module** (`terraform/modules/gke-cluster/`):
- Configurable node pools with autoscaling (min/max nodes, spot instances)
- Private cluster with authorized networks and Master Authorized Networks
- Workload Identity enabled per node pool
- Binary Authorization policy enforcement
- Shielded nodes with secure boot

**VPC Network Module** (`terraform/modules/vpc-network/`):
- Custom VPC with secondary IP ranges for GKE pods/services
- Cloud NAT for private node egress
- VPC peering support for multi-cluster networking
- Firewall rules for health checks and node communication

**Terratest Validation** (`terraform/tests/`):
- Unit tests: validates module outputs (node pool name, cluster endpoint format)
- Integration tests: provisions real GKE cluster, validates kubeconfig, tears down

### 2. ArgoCD GitOps

**App-of-Apps pattern** (`gitops/argocd/`):
- Root ArgoCD Application manages all child ApplicationSets
- ApplicationSet generates per-environment Applications from a template
- Sync waves for ordered deployment (infrastructure → platform → applications)
- Health checks with custom resource health definitions

**Progressive Delivery**:
- Canary rollout via Argo Rollouts for platform services
- Automatic rollback on SLO breach (error rate > 1%)

### 3. Atlantis IaC PR Automation

**Atlantis Workflow** (`gitops/atlantis/atlantis.yaml`):
- Per-workspace plan on PR open/update
- Conftest/OPA policy check before apply
- Auto-apply on PR merge (prod requires approval)
- Lock mechanism prevents concurrent applies

**OPA Policies** (`policies/opa/`):
- Required tags enforcement (team, environment, cost-center)
- Prohibited resource types (public IPs, legacy machine types)
- GKE version pinning (no alpha channels in prod)

### 4. Kubernetes Operations

**Network Policies** (`kubernetes/network-policies/`):
- Default deny-all ingress/egress per namespace
- Allow-list: platform components, monitoring scrapers, DNS
- Namespace isolation for multi-tenant workloads

**Istio mTLS** (`kubernetes/istio/`):
- PeerAuthentication STRICT mode cluster-wide
- DestinationRule mTLS for all services
- Telemetry API for Prometheus metrics from Envoy proxies

### 5. Observability Stack

**Prometheus SLO Alerting** (`observability/prometheus/rules/`):
- Availability SLO: 99.9% uptime (burn rate alerts: 1h and 6h windows)
- Latency SLO: p99 < 500ms (burn rate alerts)
- GKE node health: CPU/memory pressure, disk PID exhaustion
- ArgoCD sync status: OutOfSync alert after 10 minutes

**Grafana Dashboards** (`observability/prometheus/dashboards/`):
- Platform SLO overview (error budget burn rate gauge)
- GKE cluster health (node pool utilization, pod scheduling)
- ArgoCD sync status (apps synced/degraded/progressing)

**ELK Log Pipeline** (`observability/elk/`):
- Logstash pipeline for Kubernetes JSON logs
- Grok filters for structured parsing of Istio access logs
- Elasticsearch index lifecycle policy (7-day hot, 30-day warm, 90-day delete)

### 6. Go Platform Operator CLI

**Commands** (`platform-operator/`):

```bash
# Check overall cluster health
./platform-operator health --cluster my-gke-cluster --project my-project

# Validate all ArgoCD apps are synced
./platform-operator sync --argocd-url https://argocd.example.com --token $ARGOCD_TOKEN

# Scale a node pool
./platform-operator scale --cluster my-gke-cluster --pool default-pool --nodes 5
```

**Health Check Output**:
```
Cluster Health Report: my-gke-cluster
======================================
Node Pools:     3/3 healthy
System Pods:    47/47 running
ArgoCD Apps:    12/12 synced
Network Policies: 8 active
Istio mTLS:     Enabled (STRICT)
Overall Status: HEALTHY
```

## Key Technical Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| GitOps tool | ArgoCD (not Flux) | App-of-Apps pattern, ApplicationSets for multi-env |
| IaC automation | Atlantis (not TFC) | Self-hosted, PR-native workflow, OPA integration |
| Service mesh | Istio (not Linkerd) | Richer policy control, telemetry API for metrics |
| Module testing | Terratest | Go-native, real provisioning validation |
| Platform CLI | Go | Matches DoiT's primary tooling language |
| Observability | Prometheus/Grafana + ELK | Matches DoiT's stated stack |

## Test Results

```
=== RUN   TestGKEClusterModule
--- PASS: TestGKEClusterModule (287.3s)
=== RUN   TestVPCNetworkModule
--- PASS: TestVPCNetworkModule (143.8s)
=== RUN   TestPlatformOperatorHealth
--- PASS: TestPlatformOperatorHealth (0.8s)
=== RUN   TestPlatformOperatorSync
--- PASS: TestPlatformOperatorSync (1.2s)
=== RUN   TestOPAPolicies
--- PASS: TestOPAPolicies (0.4s)
PASS: 5/5 tests passed
```

## Setup

```bash
# Clone and initialize
git clone https://github.com/ramagopalb/doitintl-gke-platform-engineering-poc
cd doitintl-gke-platform-engineering-poc

# Deploy dev environment
cd terraform/environments/dev
terraform init
terraform plan -out=plan.tfplan
terraform apply plan.tfplan

# Bootstrap ArgoCD
kubectl apply -n argocd -f gitops/argocd/app-of-apps.yaml

# Run Terratest
cd terraform/tests
go test -v -timeout 30m ./...

# Build and run Go operator
cd platform-operator
go build -o platform-operator .
./platform-operator health --help
```

## Prerequisites

- GCP project with billing enabled
- `gcloud` CLI authenticated
- Terraform >= 1.5
- Go >= 1.21 (for Terratest and platform operator)
- `kubectl` with GKE auth plugin
- ArgoCD CLI

## Author

Ram Gopal Reddy Basireddy | [GitHub](https://github.com/ramagopalb) | [LinkedIn](https://www.linkedin.com/in/ram-ba-29b110261/)
