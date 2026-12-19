# rhods-operator: Security

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Secrets

Kubernetes secrets referenced by this component. Only names and types are shown, not values.

### Secrets Referenced

| Name | Type | Referenced By |
|------|------|---------------|
| opendatahub-operator-controller-webhook-cert | kubernetes.io/tls | deployment/controller-manager, service/webhook-service |
| opendatahub-operator-metrics-tls | Opaque | deployment/controller-manager |
| redhat-ods-operator-controller-webhook-cert | kubernetes.io/tls | deployment/rhods-operator, service/webhook-service |
| rhods-operator-metrics-tls | Opaque | deployment/rhods-operator |

## Deployment Security Controls

SecurityContext settings on pod and container specs. These control privilege escalation, filesystem access, and user identity.

### Container Security Contexts

| Deployment | Container | RunAsNonRoot | ReadOnlyFS | Privileged | Source |
|------------|-----------|--------------|------------|------------|--------|
| aws-cloud-manager-operator | manager | ? | ? | ? | [`config/cloudmanager/aws/local/manager_pull_policy_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/cloudmanager/aws/local/manager_pull_policy_patch.yaml) |
| aws-cloud-manager-operator | manager | ? | true | ? | [`config/cloudmanager/aws/manager/manager.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/cloudmanager/aws/manager/manager.yaml) |
| aws-cloud-manager-operator | manager | ? | ? | ? | [`config/cloudmanager/aws/rhoai/manager_rhoai_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/cloudmanager/aws/rhoai/manager_rhoai_patch.yaml) |
| azure-cloud-manager-operator | manager | ? | ? | ? | [`config/cloudmanager/azure/local/manager_pull_policy_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/cloudmanager/azure/local/manager_pull_policy_patch.yaml) |
| azure-cloud-manager-operator | manager | ? | true | ? | [`config/cloudmanager/azure/manager/manager.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/cloudmanager/azure/manager/manager.yaml) |
| azure-cloud-manager-operator | manager | ? | ? | ? | [`config/cloudmanager/azure/rhoai/manager_rhoai_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/cloudmanager/azure/rhoai/manager_rhoai_patch.yaml) |
| controller-manager | manager | ? | ? | ? | [`config/rhaii/odh-operator/manager_webhook_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/rhaii/odh-operator/manager_webhook_patch.yaml) |
| controller-manager | manager | ? | ? | ? | [`config/rhaii/odh-operator/manager_auth_proxy_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/rhaii/odh-operator/manager_auth_proxy_patch.yaml) |
| controller-manager | manager | ? | ? | ? | [`config/rhaii/odh-operator/manager_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/rhaii/odh-operator/manager_patch.yaml) |
| controller-manager | manager | ? | ? | ? | [`config/default/manager_auth_proxy_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/default/manager_auth_proxy_patch.yaml) |
| controller-manager | manager | ? | ? | ? | [`config/default/manager_webhook_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/default/manager_webhook_patch.yaml) |
| controller-manager | manager | ? | true | ? | [`config/manager/manager.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/manager/manager.yaml) |
| controller-manager | manager | ? | ? | ? | [`config/rhaii/odh-local/manager_pull_policy_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/rhaii/odh-local/manager_pull_policy_patch.yaml) |
| coreweave-cloud-manager-operator | manager | ? | ? | ? | [`config/cloudmanager/coreweave/rhoai/manager_rhoai_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/cloudmanager/coreweave/rhoai/manager_rhoai_patch.yaml) |
| coreweave-cloud-manager-operator | manager | ? | ? | ? | [`config/cloudmanager/coreweave/local/manager_pull_policy_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/cloudmanager/coreweave/local/manager_pull_policy_patch.yaml) |
| coreweave-cloud-manager-operator | manager | ? | true | ? | [`config/cloudmanager/coreweave/manager/manager.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/cloudmanager/coreweave/manager/manager.yaml) |
| gcloud-cloud-manager-operator | manager | ? | ? | ? | [`config/cloudmanager/gcloud/rhoai/manager_rhoai_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/cloudmanager/gcloud/rhoai/manager_rhoai_patch.yaml) |
| gcloud-cloud-manager-operator | manager | ? | true | ? | [`config/cloudmanager/gcloud/manager/manager.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/cloudmanager/gcloud/manager/manager.yaml) |
| gcloud-cloud-manager-operator | manager | ? | ? | ? | [`config/cloudmanager/gcloud/local/manager_pull_policy_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/cloudmanager/gcloud/local/manager_pull_policy_patch.yaml) |
| rhods-operator | rhods-operator | ? | ? | ? | [`config/rhaii/rhoai/operator/manager_auth_proxy_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/rhaii/rhoai/operator/manager_auth_proxy_patch.yaml) |
| rhods-operator | rhods-operator | ? | ? | ? | [`config/rhaii/rhoai/operator/manager_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/rhaii/rhoai/operator/manager_patch.yaml) |
| rhods-operator | rhods-operator | ? | ? | ? | [`config/rhaii/rhoai/operator/manager_webhook_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/rhaii/rhoai/operator/manager_webhook_patch.yaml) |
| rhods-operator | rhods-operator | ? | ? | ? | [`config/rhoai/default/manager_auth_proxy_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/rhoai/default/manager_auth_proxy_patch.yaml) |
| rhods-operator | rhods-operator | ? | ? | ? | [`config/rhoai/default/manager_webhook_patch.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/rhoai/default/manager_webhook_patch.yaml) |
| rhods-operator | rhods-operator | ? | true | ? | [`config/rhoai/manager/manager.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/eb84091029bb7c25ebfd9ea54e03ccffd964e3d6/config/rhoai/manager/manager.yaml) |

## Build Security

Dockerfile patterns and base image analysis. Covers supply chain security: base images, build stages, runtime user, FIPS compliance.

| Path | Base Image | Stages | User | Ports | Architectures | FIPS | Issues |
|------|------------|--------|------|-------|---------------|------|--------|
| `Dockerfiles/Dockerfile` | registry.access.redhat.com/ubi9/ubi-minimal:latest | 4 | 1001 |  | multi-arch |  | Unpinned base image: registry.access.redhat.com/ubi9/toolbox; Unpinned base image: registry.access.redhat.com/ubi9/ubi-minimal:latest |
| `Dockerfiles/Dockerfile.konflux` | registry.redhat.io/ubi9/ubi-minimal-pqc:9.9@sha256:0b6361b44b6bd1f700c0d901eac64b3d3de01cd75c3394028745c65efb351685 | 2 | 1001 |  | multi-arch |  |  |
| `Dockerfiles/build-bundle.Dockerfile` | registry.access.redhat.com/ubi9/go-toolset:$GOLANG_VERSION | 1 | root |  |  |  | Container runs as root user |
| `Dockerfiles/bundle.Dockerfile` | scratch | 2 | root |  |  |  | Unpinned base image: scratch; Container runs as root user |
| `Dockerfiles/catalog.Dockerfile` | quay.io/operator-framework/opm:latest | 2 |  |  |  |  | Unpinned base image: quay.io/operator-framework/opm:latest; Unpinned base image: quay.io/operator-framework/opm:latest; No USER directive found (defaults to root) |
| `Dockerfiles/e2e-tests/e2e-tests.Dockerfile` | registry.access.redhat.com/ubi9/go-toolset:$GOLANG_VERSION | 2 | 1001 |  | multi-arch |  |  |
| `Dockerfiles/rhoai-bundle.Dockerfile` | scratch | 2 | root |  |  |  | Unpinned base image: scratch; Container runs as root user |
| `Dockerfiles/rhoai.Dockerfile` | registry.access.redhat.com/ubi9/ubi-minimal:9.9@sha256:47b58c9be571650bbf7007cd1a8249889cf72c0bfc2b01e62256284911d9d986 | 4 | 1001 |  | multi-arch |  | Unpinned base image: registry.access.redhat.com/ubi9/toolbox |
| `Dockerfiles/toolbox.Dockerfile` | registry.fedoraproject.org/fedora-toolbox:38 | 1 |  |  |  |  | No USER directive found (defaults to root) |

