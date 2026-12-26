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
| __template_value__-__template_value__ | mm | ? | ? | ? | [`config/internal/base/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/config/internal/base/deployment.yaml.tmpl) |
| __template_value__-__template_value__ | oauth-proxy | ? | ? | ? | [`config/internal/base/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/config/internal/base/deployment.yaml.tmpl) |
| controller-manager | kube-rbac-proxy | ? | ? | ? | [`config/default/manager_auth_proxy_patch.yaml`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/config/default/manager_auth_proxy_patch.yaml) |
| controller-manager | manager | ? | ? | ? | [`config/default/manager_auth_proxy_patch.yaml`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/config/default/manager_auth_proxy_patch.yaml) |
| etcd | etcd | ? | ? | ? | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/kustomize:config/overlays/odh) |
| modelmesh-controller | manager | ? | ? | ? | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/kustomize:config/overlays/odh) |

## Build Security

Dockerfile patterns and base image analysis. Covers supply chain security: base images, build stages, runtime user, FIPS compliance.

| Path | Base Image | Stages | User | Ports | Architectures | FIPS | Issues |
|------|------------|--------|------|-------|---------------|------|--------|
| `Dockerfile` | registry.access.redhat.com/ubi9/ubi-minimal:9.5 | 2 | ${USER} |  | multi-arch |  | Unpinned base image: ${DEV_IMAGE} |
| `Dockerfile.develop` | registry.access.redhat.com/ubi9/go-toolset:$GOLANG_VERSION | 1 | root |  | multi-arch |  | Container runs as root user |
| `Dockerfile.develop.ci` | registry.access.redhat.com/ubi9/go-toolset:$GOLANG_VERSION | 1 | root |  | multi-arch |  | Container runs as root user |
| `Dockerfile.konflux` | registry.redhat.io/ubi9/ubi-minimal-pqc:9.9@sha256:61a3ca2522f175febb87ad1845329089cd922fc0034cebb43b957d591deef3fd | 2 | ${USER} |  | multi-arch |  |  |

