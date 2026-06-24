# Service Rollouts

Two Go microservices demonstrating progressively complex Kubernetes deployment strategies using ArgoCD and Argo Rollouts.

- **data-svc** — arithmetic HTTP service (`:9090`)
- **enrich-svc** — wraps data-svc, adds an offset of 4 to every result (`:9091`)

## Prerequisites

- [minikube](https://minikube.sigs.k8s.io/)
- [ArgoCD](https://argo-cd.readthedocs.io/) installed in the cluster
- [Argo Rollouts](https://argoproj.github.io/argo-rollouts/) controller installed in the cluster
- [kubectl argo rollouts plugin](https://argoproj.github.io/argo-rollouts/installation/#kubectl-plugin-installation)

```bash
# Install Argo Rollouts controller
kubectl create namespace argo-rollouts
kubectl apply -n argo-rollouts \
  -f https://github.com/argoproj/argo-rollouts/releases/latest/download/install.yaml
```

## Building Images

Images must be loaded directly into minikube's Docker daemon (no registry needed):

```bash
# Point your Docker CLI at minikube's daemon
eval $(minikube docker-env)          # Linux / macOS
# minikube docker-env | Invoke-Expression   # Windows PowerShell

docker build -t data-svc:latest ./data-svc
docker build -t enrich-svc:latest ./enrich-svc
```

When triggering a rollout in Stage 2 or 3, build and load a new tag:

```bash
docker build -t enrich-svc:v2 ./enrich-svc
```

---

## Stage 1 — Standard Deployments

Both services deployed as plain Kubernetes Deployments. No rollout controller required.

**ArgoCD applications:**

| App name    | Path                      |
|-------------|---------------------------|
| `data-svc`  | `k8s/stage1/data-svc`     |
| `enrich-svc`| `k8s/stage1/enrich-svc`  |

**Apply manually:**

```bash
kubectl apply -f k8s/stage1/data-svc/
kubectl apply -f k8s/stage1/enrich-svc/
kubectl rollout status deployment/data-svc
kubectl rollout status deployment/enrich-svc
```

**Verify:**

```bash
# data-svc is ClusterIP — use port-forward to test directly
kubectl port-forward svc/data-svc 9090:9090 &
curl -s -X POST http://localhost:9090/add \
  -H "Content-Type: application/json" -d '{"a":4,"b":5}'
# {"result":9}
kill %1

# enrich-svc is exposed on NodePort 30091
curl -s -X POST http://$(minikube ip):30091/add \
  -H "Content-Type: application/json" -d '{"a":4,"b":5}'
# {"result":13}  (9 + offset of 4)

curl -s -X POST http://$(minikube ip):30091/subtract \
  -H "Content-Type: application/json" -d '{"a":4,"b":5}'
# {"result":3}

curl -s -X POST http://$(minikube ip):30091/multiply \
  -H "Content-Type: application/json" -d '{"a":4,"b":5}'
# {"result":24}

curl -s -X POST http://$(minikube ip):30091/divide \
  -H "Content-Type: application/json" -d '{"a":4,"b":5}'
# {"result":4}  (integer division: 4/5=0, +4=4)
```

---

## Stage 2 — Argo Rollout, Blue/Green, Auto-Promote

enrich-svc is managed by an Argo Rollout. When a new image is deployed, the controller spins up a preview (green) ReplicaSet. Once the preview pods are healthy, promotion happens automatically and the active service switches over.

data-svc is unchanged — its ArgoCD app continues targeting `k8s/stage1/data-svc`.

**ArgoCD application for enrich-svc:** update the path to `k8s/stage2/enrich-svc`.

> **Important:** Before applying Stage 2, remove the Stage 1 Deployment and Service for enrich-svc. A Rollout and a Deployment with matching pod selectors will conflict.
>
> ```bash
> kubectl delete deployment enrich-svc
> kubectl delete service enrich-svc
> ```
>
> If you use ArgoCD with `syncPolicy.automated.prune: true`, this cleanup happens automatically when the app path is updated.

**Apply manually:**

```bash
kubectl apply -f k8s/stage2/enrich-svc/
kubectl argo rollouts get rollout enrich-svc --watch
```

**Trigger a rollout:**

```bash
kubectl argo rollouts set image enrich-svc enrich-svc=enrich-svc:v2
kubectl argo rollouts get rollout enrich-svc --watch
```

Expected sequence:
1. Preview ReplicaSet created (2 new pods)
2. Preview pods pass readiness checks
3. `autoPromotionEnabled: true` → immediate promotion
4. `enrich-svc-active` service selector updated to new pods
5. Old ReplicaSet scaled to 0
6. Status: **Healthy**

Traffic on `NodePort 30091` continues uninterrupted throughout.

---

## Stage 3 — Blue/Green with Pre-Promotion Smoke Test

Same Blue/Green strategy as Stage 2, but promotion is gated on a smoke test that runs against the preview pods. If the test passes, the rollout promotes automatically. If it fails, the rollout is aborted and the active service is unchanged.

data-svc is unchanged — its ArgoCD app continues targeting `k8s/stage1/data-svc`.

**ArgoCD application for enrich-svc:** update the path to `k8s/stage3/enrich-svc`.

Stage 2 → Stage 3 transition is clean: resource names are identical (`Rollout/enrich-svc`, `Service/enrich-svc-active`, `Service/enrich-svc-preview`). ArgoCD will update the Rollout in place and create the new `AnalysisTemplate`.

**Apply manually:**

```bash
kubectl apply -f k8s/stage3/enrich-svc/
```

**Trigger a rollout:**

```bash
kubectl argo rollouts set image enrich-svc enrich-svc=enrich-svc:v2
kubectl argo rollouts get rollout enrich-svc --watch
```

Expected sequence:
1. Preview ReplicaSet created (2 new pods)
2. Preview pods pass readiness checks; `enrich-svc-preview` service routes to them
3. `prePromotionAnalysis` begins — an `AnalysisRun` and a smoke test `Job` are created
4. Job POSTs to all four endpoints on `enrich-svc-preview:9091` and validates results
5a. **Pass** → AnalysisRun succeeds → active service switches to new pods → Status: **Healthy**
5b. **Fail** → AnalysisRun fails → rollout aborted → preview pods deleted → active unchanged

**Inspect smoke test output:**

```bash
kubectl get analysisrun
kubectl get jobs
kubectl logs job/<enrich-svc-smoke-xxxxx>
# PASS add: {"result":13}
# PASS subtract: {"result":3}
# PASS multiply: {"result":24}
# PASS divide: {"result":4}
# All smoke tests passed
```

### Smoke test validation rules

All four endpoints receive `{"a":4,"b":5}`. The service applies the arithmetic operation and then adds the offset of 4:

| Endpoint    | Calculation              | Expected         |
|-------------|--------------------------|------------------|
| `/add`      | 4 + 5 = 9, + 4           | `{"result":13}`  |
| `/subtract` | 4 − 5 = −1, + 4          | `{"result":3}`   |
| `/multiply` | 4 × 5 = 20, + 4          | `{"result":24}`  |
| `/divide`   | 4 ÷ 5 = 0 (integer), + 4 | `{"result":4}`   |

### Testing the abort path

To verify rollback behaviour, deploy a version of enrich-svc with a different offset (e.g. 0). The smoke test will see `{"result":9}` for `/add` instead of `{"result":13}`, print a FAIL line, exit 1, and the rollout will abort automatically with the active service untouched.

---

## ArgoCD Application Reference

Point each ArgoCD Application at the repo root with the path set per stage. Example Application manifest:

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: enrich-svc
  namespace: argocd
spec:
  project: default
  source:
    repoURL: https://github.com/<your-org>/service-rollouts
    targetRevision: HEAD
    path: k8s/stage1/enrich-svc   # update to stage2 or stage3 to advance
  destination:
    server: https://kubernetes.default.svc
    namespace: default
  syncPolicy:
    automated:
      prune: true      # cleans up removed resources when switching stages
      selfHeal: true
```

| Stage | data-svc path          | enrich-svc path            |
|-------|------------------------|----------------------------|
| 1     | `k8s/stage1/data-svc`  | `k8s/stage1/enrich-svc`   |
| 2     | `k8s/stage1/data-svc`  | `k8s/stage2/enrich-svc`   |
| 3     | `k8s/stage1/data-svc`  | `k8s/stage3/enrich-svc`   |

`data-svc` always stays on the Stage 1 path — it does not change across stages.
