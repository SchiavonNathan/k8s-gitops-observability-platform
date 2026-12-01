# SRE Troubleshooting Runbook (CKA Practice)

## 1. Pod Stuck in `Pending`
- **Check:** `kubectl describe pod <pod> -n apps`
- **Common Causes:** Insufficient CPU/memory requests on worker nodes, unfulfilled PVC, or unmatched `nodeSelector`/taints.

## 2. `ImagePullBackOff` / `ErrImagePull`
- **Check:** `kubectl describe pod <pod> -n apps | grep -A 5 Events`
- **Common Causes (Kind):** Local image was not loaded into the Kind cluster (`kind load docker-image <image> --name observability-platform`) or `imagePullPolicy` is set to `Always`.

## 3. `CrashLoopBackOff` / `OOMKilled` (Exit Code 137)
- **Check:**
  ```bash
  kubectl describe pod <pod> -n apps
  kubectl logs <pod> -n apps --previous
  ```
- **Remediation:** Inspect `Last State: Terminated (Reason: OOMKilled)` and increase `resources.limits.memory` or fix memory leak.

## 4. Service Unreachable / DNS Resolution Failure
- **Check:**
  ```bash
  kubectl get endpoints <service> -n apps
  kubectl run dns-debug --rm -it --image=busybox:1.36 -n apps -- nslookup payments-service.apps.svc.cluster.local
  ```
- **Common Causes:** Mismatched `selector` labels between `Service` and `Deployment`, failing `readinessProbe` (empty Endpoints), or restrictive `NetworkPolicy`.
