# Kubernetes GitOps & Cloud-Native Observability Platform

A production-oriented Kubernetes platform built incrementally from core primitives to full **GitOps (ArgoCD)** and **Cloud-Native Observability (OpenTelemetry + LGTM Stack)**, running locally on a multi-node **Kind** cluster and structured for **AWS EKS**.

---

## Architecture

```mermaid
flowchart LR
    Client["Client / k6 Load Test"] --> Ingress["NGINX Ingress (Phase 2)"]
    Ingress --> OrdersSvc["Service: orders-api (ClusterIP:8080)"]
    OrdersSvc --> OrdersPod1["Pod: orders-api (Go)"]
    OrdersSvc --> OrdersPod2["Pod: orders-api (Go)"]
    OrdersPod1 --> PaySvc["Service: payments-service (ClusterIP:8000)"]
    OrdersPod2 --> PaySvc
    PaySvc --> PayPod1["Pod: payments-service (Python/FastAPI)"]
    PaySvc --> PayPod2["Pod: payments-service (Python/FastAPI)"]

    OrdersPod1 -. "/metrics & OTLP (Phase 4)" .-> OTel["OTel Collector + LGTM Stack"]
    PayPod1 -. "/metrics & OTLP (Phase 4)" .-> OTel
    Git["GitHub Repo"] -. "GitOps Sync (Phase 5)" .-> ArgoCD["ArgoCD"]
    ArgoCD -. "Reconcile" .-> OrdersSvc
```

---

## Project Roadmap (Incremental Milestones)

- [x] **Phase 1 — Cluster & Kubernetes Core:** Multi-node Kind cluster, Go (`orders-api`) + Python/FastAPI (`payments-service`) microservices, non-root multi-stage Dockerfiles, `Namespaces`, `Deployments`, `Services`, `ConfigMaps`, `Secrets`, `Probes`, `Requests/Limits`.
- [x] **Phase 2 — Production Hardening & Networking:** NGINX Ingress Controller, HorizontalPodAutoscaler (`HPA`), `PodDisruptionBudget`, `NetworkPolicies`, and `RBAC`.
- [x] **Phase 3 — Helm Packaging:** Reusable Helm Chart (`charts/ecommerce-platform`) for microservices with environment-specific `values.yaml`.
- [x] **Phase 4 — Cloud-Native Observability:** `kube-prometheus-stack` (Prometheus + Grafana), Loki, `ServiceMonitors`, and SLO Burn-Rate alerts (`observability/slo-alerts.yaml`).
- [x] **Phase 5 — GitOps & Load Testing:** ArgoCD Application manifest (`gitops/argocd/ecommerce-app.yaml`) + `k6` load testing script (`loadtest/k6-script.js`).
- [x] **Phase 6 — CI/CD & SRE Runbooks:** GitHub Actions CI (`.github/workflows/ci.yaml`) + Troubleshooting Runbook (`docs/troubleshooting-runbook.md`).

---

## Repository Structure

```text
.
├── .github/workflows/
│   └── ci.yaml                        # GitHub Actions CI (lint, Helm, Docker validation)
├── charts/
│   └── ecommerce-platform/            # Reusable Helm Chart (Chart.yaml, values.yaml, templates)
├── docs/
│   └── troubleshooting-runbook.md     # SRE runbook (OOMKilled, CrashLoopBackOff, DNS)
├── gitops/
│   └── argocd/
│       └── ecommerce-app.yaml         # ArgoCD automated GitOps sync manifest
├── infra/
│   └── kind/
│       └── cluster-config.yaml        # 1 Control Plane + 2 Worker Nodes
├── k8s/
│   ├── base/
│   │   ├── namespaces.yaml            # apps, observability, argocd
│   │   ├── orders-api/                # ConfigMap, Deployment, Service
│   │   └── payments-service/          # ConfigMap, Secret, Deployment, Service
│   └── hardening/                     # HPA, Ingress, NetworkPolicies, PDB, RBAC
├── loadtest/
│   └── k6-script.js                   # k6 load & latency testing script
├── observability/
│   ├── kube-prometheus-stack-values.yaml
│   ├── loki-values.yaml
│   ├── servicemonitors.yaml
│   └── slo-alerts.yaml                # Multi-burn-rate SLO alert rules
├── services/
│   ├── orders-api/                    # Go HTTP API (graceful shutdown, /metrics)
│   └── payments-service/              # Python FastAPI service (chaos env vars, /metrics)
├── scripts/
│   └── dev.ps1                        # PowerShell helper for Windows
└── Makefile                           # Linux / macOS / WSL helper
```

---

## Prerequisites

Install **Docker Desktop**, **kubectl**, **kind**, and **helm**:

**Windows (PowerShell):**
```powershell
winget install -e --id Docker.DockerDesktop
winget install -e --id Kubernetes.kubectl
winget install -e --id Kubernetes.kind
winget install -e --id Helm.Helm
```

---

## Quick Start (Phase 1)

### Windows (PowerShell)
```powershell
.\scripts\dev.ps1 all
```

### Linux / macOS / WSL
```bash
make cluster-up
make build-images
make load-images
make deploy-phase1
```

---

## Testing End-to-End Service-to-Service Communication

1. Forward the `orders-api` Service to your local machine:
   ```bash
   kubectl port-forward svc/orders-api 8080:8080 -n apps
   ```

2. Create orders and observe Kubernetes **Service load balancing** across pods (`handled_by_pod` and `payment.handled_by` alternate across replicas):
   ```bash
   curl -X POST http://localhost:8080/orders \
     -H "Content-Type: application/json" \
     -d '{"item": "kubernetes-book", "amount": 49.90}'
   ```

3. Inspect Prometheus-format metrics exposed by the Go service:
   ```bash
   curl http://localhost:8080/metrics
   ```

---

## Hands-On Kubernetes Verification Commands (CKA Practice)

```bash
# Inspect nodes and pod placement across workers
kubectl get nodes -o wide
kubectl get pods -n apps -o wide

# Inspect pod events, probes, and resource limits
kubectl describe pod -l app=orders-api -n apps

# Stream structured JSON logs from all replicas
kubectl logs -l app=orders-api -n apps -f

# Test self-healing: delete a pod and watch the Deployment recreate it
kubectl delete pod <pod-name> -n apps
kubectl get pods -n apps -w
```
