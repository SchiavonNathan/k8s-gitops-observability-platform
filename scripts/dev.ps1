param(
    [Parameter(Mandatory = $true)]
    [ValidateSet("up", "down", "build", "load", "deploy", "status", "all")]
    [string]$Action
)

$ErrorActionPreference = "Stop"
$ClusterName = "observability-platform"
$KindConfig  = "infra/kind/cluster-config.yaml"

function Invoke-ClusterUp {
    Write-Host "==> Creating multi-node Kind cluster ($ClusterName)..." -ForegroundColor Cyan
    kind create cluster --config $KindConfig
    kubectl get nodes -o wide
}

function Invoke-BuildImages {
    Write-Host "==> Building orders-api (Go)..." -ForegroundColor Cyan
    docker build -t orders-api:v0.1.0 ./services/orders-api
    Write-Host "==> Building payments-service (Python/FastAPI)..." -ForegroundColor Cyan
    docker build -t payments-service:v0.1.0 ./services/payments-service
}

function Invoke-LoadImages {
    Write-Host "==> Loading images into Kind cluster..." -ForegroundColor Cyan
    kind load docker-image orders-api:v0.1.0 --name $ClusterName
    kind load docker-image payments-service:v0.1.0 --name $ClusterName
}

function Invoke-Deploy {
    Write-Host "==> Applying Phase 1 Kubernetes manifests..." -ForegroundColor Cyan
    kubectl apply -f k8s/base/namespaces.yaml
    kubectl apply -f k8s/base/payments-service/
    kubectl apply -f k8s/base/orders-api/
    kubectl rollout status deployment/payments-service -n apps --timeout=90s
    kubectl rollout status deployment/orders-api -n apps --timeout=90s
    kubectl get pods,svc -n apps -o wide
}

switch ($Action) {
    "up"     { Invoke-ClusterUp }
    "down"   { kind delete cluster --name $ClusterName }
    "build"  { Invoke-BuildImages }
    "load"   { Invoke-LoadImages }
    "deploy" { Invoke-Deploy }
    "status" {
        kubectl get nodes -o wide
        kubectl get pods,svc,deploy -n apps -o wide
    }
    "all"    {
        Invoke-ClusterUp
        Invoke-BuildImages
        Invoke-LoadImages
        Invoke-Deploy
    }
}
