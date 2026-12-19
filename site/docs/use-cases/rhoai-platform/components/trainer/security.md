# trainer: Security

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Secrets

Kubernetes secrets referenced by this component. Only names and types are shown, not values.

### Secrets Referenced

| Name | Type | Referenced By |
|------|------|---------------|
| kubeflow-trainer-webhook-cert | Opaque | deployment/kubeflow-trainer-controller-manager |

## Deployment Security Controls

SecurityContext settings on pod and container specs. These control privilege escalation, filesystem access, and user identity.

### Container Security Contexts

| Deployment | Container | RunAsNonRoot | ReadOnlyFS | Privileged | Source |
|------------|-----------|--------------|------------|------------|--------|
| controller-manager | manager | ? | true | ? | [`rhoai/operator/config/manager/manager.yaml`](https://github.com/red-hat-data-services/trainer/blob/bb2a0c75c8131aee7cbf5898ef1f543d0b5250e3/rhoai/operator/config/manager/manager.yaml) |
| kubeflow-trainer-controller-manager | manager | true | true | ? | [`manifests/base/manager/manager.yaml`](https://github.com/red-hat-data-services/trainer/blob/bb2a0c75c8131aee7cbf5898ef1f543d0b5250e3/manifests/base/manager/manager.yaml) |
| kubeflow-trainer-controller-manager | manager | ? | ? | ? | [`manifests/base/manager/manager_config_patch.yaml`](https://github.com/red-hat-data-services/trainer/blob/bb2a0c75c8131aee7cbf5898ef1f543d0b5250e3/manifests/base/manager/manager_config_patch.yaml) |
| kubeflow-trainer-controller-manager | manager | ? | ? | ? | [`manifests/rhoai/manager_config_patch.yaml`](https://github.com/red-hat-data-services/trainer/blob/bb2a0c75c8131aee7cbf5898ef1f543d0b5250e3/manifests/rhoai/manager_config_patch.yaml) |

## Build Security

Dockerfile patterns and base image analysis. Covers supply chain security: base images, build stages, runtime user, FIPS compliance.

| Path | Base Image | Stages | User | Ports | Architectures | FIPS | Issues |
|------|------------|--------|------|-------|---------------|------|--------|
| `cmd/data_cache/Dockerfile` | debian:bookworm-slim | 2 | cache_user |  |  |  |  |
| `cmd/initializers/dataset/Dockerfile` | python:3.14-slim-bookworm | 1 |  |  |  |  | No USER directive found (defaults to root) |
| `cmd/initializers/model/Dockerfile` | python:3.14-slim-bookworm | 1 |  |  |  |  | No USER directive found (defaults to root) |
| `cmd/runtimes/deepspeed/Dockerfile` | nvidia/cuda:13.4.3-devel-ubuntu26.04 | 2 |  |  |  |  | No USER directive found (defaults to root) |
| `cmd/runtimes/mlx/Dockerfile` | nvidia/cuda:13.4.3-devel-ubuntu22.04 | 3 |  |  |  |  | No USER directive found (defaults to root) |
| `cmd/runtimes/xgboost/Dockerfile` | nvidia/cuda:12.4.0-runtime-ubuntu22.04 | 1 |  |  |  |  | No USER directive found (defaults to root) |
| `cmd/trainer-controller-manager/Dockerfile` | gcr.io/distroless/static:nonroot | 2 |  |  |  |  | No USER directive found (defaults to root) |
| `cmd/trainer-controller-manager/Dockerfile.odh` | registry.access.redhat.com/ubi9/ubi-minimal:latest | 2 | 65532:65532 |  |  |  | Unpinned base image: registry.access.redhat.com/ubi9/ubi-minimal:latest |
| `cmd/trainer-controller-manager/Dockerfile.rhoai.konflux` | registry.redhat.io/ubi9/ubi-minimal-pqc:9.9@sha256:997d9371fcf2630a422e1ea906025ef2fa1dda2a7b8b359482ca2af72f6b4005 | 2 | 65532:65532 |  |  |  |  |
| `cmd/trainers/torchtune/Dockerfile` | pytorch/pytorch:2.9.1-cuda12.8-cudnn9-runtime | 1 |  |  |  |  | No USER directive found (defaults to root) |
| `rhoai/operator/Dockerfile` | registry.access.redhat.com/ubi9/ubi-minimal:9.8 | 2 | 65532:65532 |  |  |  |  |
| `rhoai/operator/Dockerfile.konflux` | registry.redhat.io/ubi9/ubi-minimal-pqc:9.9@sha256:997d9371fcf2630a422e1ea906025ef2fa1dda2a7b8b359482ca2af72f6b4005 | 2 | 65532:65532 |  |  |  |  |

