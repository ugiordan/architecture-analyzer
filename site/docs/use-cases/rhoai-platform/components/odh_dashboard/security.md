# odh-dashboard: Security

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Secrets

Kubernetes secrets referenced by this component. Only names and types are shown, not values.

### Secrets Referenced

| Name | Type | Referenced By |
|------|------|---------------|
| agent-ops-proxy-tls | kubernetes.io/tls | deployment/agent-ops-ui, service/odh-dashboard-agent-ops-ui |
| automl-proxy-tls | kubernetes.io/tls | deployment/automl-ui, service/odh-dashboard-automl-ui |
| autorag-proxy-tls | kubernetes.io/tls | deployment/autorag-ui, service/odh-dashboard-autorag-ui |
| dashboard-operator-metrics-tls | Opaque | deployment/dashboard-operator |
| dashboard-proxy-tls | kubernetes.io/tls | deployment/odh-dashboard, service/odh-dashboard |
| data-connect-hub-proxy-tls | kubernetes.io/tls | deployment/data-connect-hub-ui, service/odh-dashboard-data-connect-hub-ui |
| data-registry-proxy-tls | kubernetes.io/tls | deployment/data-registry-ui, service/odh-dashboard-data-registry-ui |
| eval-hub-proxy-tls | kubernetes.io/tls | deployment/eval-hub-ui, service/odh-dashboard-eval-hub-ui |
| gen-ai-proxy-tls | kubernetes.io/tls | deployment/gen-ai-ui, service/odh-dashboard-gen-ai-ui |
| maas-portal-tls | kubernetes.io/tls | deployment/maas-portal, service/maas-portal |
| maas-proxy-tls | kubernetes.io/tls | deployment/maas-ui, service/odh-dashboard-maas-ui |
| mlflow-proxy-tls | kubernetes.io/tls | deployment/mlflow-ui, service/odh-dashboard-mlflow-ui |
| model-registry-proxy-tls | kubernetes.io/tls | deployment/model-registry-ui, service/odh-dashboard-model-registry-ui |
| notebooks-proxy-tls | kubernetes.io/tls | deployment/notebooks-ui, service/odh-dashboard-notebooks-ui |
| rhaii-dashboard-tls | Opaque | deployment/rhaii-dashboard |

## Deployment Security Controls

SecurityContext settings on pod and container specs. These control privilege escalation, filesystem access, and user identity.

### Container Security Contexts

| Deployment | Container | RunAsNonRoot | ReadOnlyFS | Privileged | Source |
|------------|-----------|--------------|------------|------------|--------|
| agent-ops-ui | agent-ops-ui | true | true | ? | [`manifests/modules/agent-ops/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/modules/agent-ops/deployment.yaml) |
| automl-ui | automl-ui | true | true | ? | [`manifests/modules/automl/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/modules/automl/deployment.yaml) |
| autorag-ui | autorag-ui | true | true | ? | [`manifests/modules/autorag/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/modules/autorag/deployment.yaml) |
| dashboard-operator | manager | ? | true | ? | [`dashboard-operator/config/manager/manager.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/dashboard-operator/config/manager/manager.yaml) |
| data-connect-hub-ui | data-connect-hub-ui | true | true | ? | [`manifests/modules/data-connect-hub/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/modules/data-connect-hub/deployment.yaml) |
| data-registry-ui | data-registry-ui | true | true | ? | [`manifests/modules/data-registry/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/modules/data-registry/deployment.yaml) |
| eval-hub-ui | eval-hub-ui | true | true | ? | [`manifests/modules/eval-hub/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/modules/eval-hub/deployment.yaml) |
| gen-ai-ui | gen-ai-ui | true | true | ? | [`manifests/modules/gen-ai/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/modules/gen-ai/deployment.yaml) |
| maas-portal | maas-portal | true | true | ? | [`manifests/distributions/maas-portal/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/distributions/maas-portal/deployment.yaml) |
| maas-ui | maas-ui | true | true | ? | [`manifests/modules/maas/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/modules/maas/deployment.yaml) |
| mlflow-ui | mlflow-ui | true | true | ? | [`manifests/modules/mlflow/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/modules/mlflow/deployment.yaml) |
| model-registry-ui | model-registry-ui | true | true | ? | [`manifests/modules/model-registry/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/modules/model-registry/deployment.yaml) |
| notebooks-ui | notebooks-ui | true | true | ? | [`manifests/modules/notebooks/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/modules/notebooks/deployment.yaml) |
| odh-dashboard | odh-dashboard | true | true | ? | [`manifests/base/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/base/deployment.yaml) |
| odh-dashboard | kube-rbac-proxy | true | true | ? | [`manifests/base/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/base/deployment.yaml) |
| odh-dashboard | core-bff | true | true | ? | [`manifests/base/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/base/deployment.yaml) |
| rhaii-dashboard | rhaii-dashboard | true | true | ? | [`manifests/distributions/rhaii/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/distributions/rhaii/deployment.yaml) |
| rhaii-dashboard | kube-rbac-proxy | true | true | ? | [`manifests/distributions/rhaii/deployment.yaml`](https://github.com/red-hat-data-services/odh-dashboard/blob/592dde9fa18730c9ccd3b404f9f285d2984f8148/manifests/distributions/rhaii/deployment.yaml) |

## Build Security

Dockerfile patterns and base image analysis. Covers supply chain security: base images, build stages, runtime user, FIPS compliance.

| Path | Base Image | Stages | User | Ports | Architectures | FIPS | Issues |
|------|------------|--------|------|-------|---------------|------|--------|
| `Dockerfile` | ${MINIMAL_IMAGE} | 2 | 1001:0 |  |  |  | Unpinned base image: ${BASE_IMAGE}; Unpinned base image: ${MINIMAL_IMAGE} |
| `Dockerfile.dockerignore` |  | 0 |  |  |  |  | No USER directive found (defaults to root) |
| `Dockerfile.konflux` | registry.access.redhat.com/ubi9/nodejs-22-minimal:9.9@sha256:7b77f15ae9deef1b36e0fc35c2b163dd46feca278863243a25b8a1a3a72a2248 | 2 | 1001:0 |  |  |  |  |
| `Dockerfile.konflux.agent-ops` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.ai-safety` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.automl` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.autorag` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.core-bff` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.dashboard-operator` | registry.redhat.io/ubi9/ubi-minimal-pqc:9.9@sha256:26454815ccdf6b0afb8d456e9cc5ff24c07fa6bb5e928459d75b551a5015e2f3 | 2 | 65532:65532 |  | multi-arch |  |  |
| `Dockerfile.konflux.data-connect-hub` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.data-registry` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.eval-hub` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.genai` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.maas` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.mlflow` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.modelregistry` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.notebooks` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `Dockerfile.konflux.rhaii-dashboard` | ${RUNTIME_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${RUNTIME_BASE_IMAGE} |
| `Dockerfile.konflux.sealights` | registry.access.redhat.com/ubi9/nodejs-22:9.9@sha256:725e9d5583afe04d958a41ae8177b031122ba0a45abd3a50a837d98ed26d3098 | 2 | 1001:0 |  |  |  |  |
| `dashboard-operator/Dockerfile` | registry.access.redhat.com/ubi9/ubi-minimal:9.3 | 2 | 65532:65532 |  | multi-arch |  |  |
| `dashboard-operator/Dockerfile.dockerignore` |  | 0 |  |  |  |  | No USER directive found (defaults to root) |
| `dashboard-operator/Dockerfile.e2e` | registry.access.redhat.com/ubi9/ubi-minimal:9.3 | 2 | 65532:0 |  | multi-arch |  |  |
| `dashboard-operator/Dockerfile.e2e.dockerignore` |  | 0 |  |  |  |  | No USER directive found (defaults to root) |
| `distributions/core-bff/Dockerfile` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `distributions/core-bff/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `distributions/rhaii/Dockerfile` | ${RUNTIME_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${RUNTIME_BASE_IMAGE} |
| `packages/agent-ops/Dockerfile` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/agent-ops/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/ai-safety/Dockerfile` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/ai-safety/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/automl/Dockerfile` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/automl/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/autorag/Dockerfile` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/autorag/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/data-connect-hub/Dockerfile` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/data-connect-hub/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/data-registry/Dockerfile` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/data-registry/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/eval-hub/Dockerfile` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/eval-hub/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/gen-ai/Dockerfile` | registry.access.redhat.com/ubi9/ubi-minimal:9.3 | 3 | 1001 |  |  |  | Unpinned base image: registry.access.redhat.com/ubi9/nodejs-22 |
| `packages/gen-ai/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/gen-ai/bff/Dockerfile` | registry.access.redhat.com/ubi9/ubi-minimal:9.3 | 2 | 1001 |  |  |  |  |
| `packages/maas/Dockerfile` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/maas/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/mlflow/Dockerfile` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/mlflow/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/model-registry/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/model-registry/upstream/Dockerfile` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/model-registry/upstream/Dockerfile.standalone` | release | 4 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE}; Unpinned base image: release |
| `packages/notebooks/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `packages/plugin-template/Dockerfile.workspace` | ${DISTROLESS_BASE_IMAGE} | 3 | 65532:65532 |  | multi-arch |  | Unpinned base image: ${NODE_BASE_IMAGE}; Unpinned base image: ${GOLANG_BASE_IMAGE}; Unpinned base image: ${DISTROLESS_BASE_IMAGE} |
| `scripts/ci/Dockerfile` | quay.io/fedora/fedora:43 | 1 | $USER |  |  |  |  |

