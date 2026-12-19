# modelmesh-serving: Security

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Secrets

Kubernetes secrets referenced by this component. Only names and types are shown, not values.

### Secrets Referenced

| Name | Type | Referenced By |
|------|------|---------------|
| modelmesh-webhook-server-cert | Opaque | deployment/modelmesh-controller |

## Deployment Security Controls

SecurityContext settings on pod and container specs. These control privilege escalation, filesystem access, and user identity.

### Container Security Contexts

| Deployment | Container | RunAsNonRoot | ReadOnlyFS | Privileged | Source |
|------------|-----------|--------------|------------|------------|--------|
| controller-manager | kube-rbac-proxy | ? | ? | ? | [`config/default/manager_auth_proxy_patch.yaml`](https://github.com/red-hat-data-services/modelmesh-serving/blob/7b5c3bda40b5c4dfc0ed34273184f5eaf3b5a47b/config/default/manager_auth_proxy_patch.yaml) |
| controller-manager | manager | ? | ? | ? | [`config/default/manager_auth_proxy_patch.yaml`](https://github.com/red-hat-data-services/modelmesh-serving/blob/7b5c3bda40b5c4dfc0ed34273184f5eaf3b5a47b/config/default/manager_auth_proxy_patch.yaml) |
| etcd | etcd | ? | ? | ? | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/modelmesh-serving/blob/7b5c3bda40b5c4dfc0ed34273184f5eaf3b5a47b/kustomize:config/overlays/odh) |
| modelmesh-controller | manager | ? | ? | ? | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/modelmesh-serving/blob/7b5c3bda40b5c4dfc0ed34273184f5eaf3b5a47b/kustomize:config/overlays/odh) |
| template-value-template-value | mm | ? | ? | ? | [`config/internal/base/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/modelmesh-serving/blob/7b5c3bda40b5c4dfc0ed34273184f5eaf3b5a47b/config/internal/base/deployment.yaml.tmpl) |
| template-value-template-value | oauth-proxy | ? | ? | ? | [`config/internal/base/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/modelmesh-serving/blob/7b5c3bda40b5c4dfc0ed34273184f5eaf3b5a47b/config/internal/base/deployment.yaml.tmpl) |

## Build Security

Dockerfile patterns and base image analysis. Covers supply chain security: base images, build stages, runtime user, FIPS compliance.

| Path | Base Image | Stages | User | Ports | Architectures | FIPS | Issues |
|------|------------|--------|------|-------|---------------|------|--------|
| `Dockerfile` | registry.access.redhat.com/ubi9/ubi-minimal:9.5 | 2 | ${USER} |  | multi-arch |  | Unpinned base image: ${DEV_IMAGE} |
| `Dockerfile.develop` | registry.access.redhat.com/ubi9/go-toolset:$GOLANG_VERSION | 1 | root |  | multi-arch |  | Container runs as root user |
| `Dockerfile.develop.ci` | registry.access.redhat.com/ubi9/go-toolset:$GOLANG_VERSION | 1 | root |  | multi-arch |  | Container runs as root user |
| `Dockerfile.konflux` | registry.redhat.io/ubi9/ubi-minimal-pqc:9.9@sha256:0b6361b44b6bd1f700c0d901eac64b3d3de01cd75c3394028745c65efb351685 | 2 | ${USER} |  | multi-arch |  |  |

