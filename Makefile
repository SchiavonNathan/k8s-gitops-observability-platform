CLUSTER_NAME := observability-platform
KIND_CONFIG  := infra/kind/cluster-config.yaml

.PHONY: help cluster-up cluster-down build-images load-images deploy-phase1 status clean

help: ## Show available commands
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

cluster-up: ## Create multi-node Kind cluster
	kind create cluster --config $(KIND_CONFIG)
	kubectl cluster-info --context kind-$(CLUSTER_NAME)
	kubectl get nodes -o wide

cluster-down: ## Delete local Kind cluster
	kind delete cluster --name $(CLUSTER_NAME)

build-images: ## Build Docker images for both microservices
	docker build -t orders-api:v0.1.0 ./services/orders-api
	docker build -t payments-service:v0.1.0 ./services/payments-service

load-images: ## Load local Docker images into Kind nodes (no registry needed)
	kind load docker-image orders-api:v0.1.0 --name $(CLUSTER_NAME)
	kind load docker-image payments-service:v0.1.0 --name $(CLUSTER_NAME)

deploy-phase1: ## Apply Phase 1 core Kubernetes manifests
	kubectl apply -f k8s/base/namespaces.yaml
	kubectl apply -f k8s/base/payments-service/
	kubectl apply -f k8s/base/orders-api/
	kubectl get all -n apps

status: ## Show nodes, pods, and services in the apps namespace
	kubectl get nodes -o wide
	kubectl get pods,svc,deploy -n apps -o wide

clean: ## Remove Phase 1 workloads from the cluster
	kubectl delete namespace apps --ignore-not-found
