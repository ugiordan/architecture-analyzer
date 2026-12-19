# odh-model-controller: Security

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Secrets

Kubernetes secrets referenced by this component. Only names and types are shown, not values.

### Secrets Referenced

| Name | Type | Referenced By |
|------|------|---------------|
| model-serving-api-tls | kubernetes.io/tls | service/model-serving-api |
| odh-model-controller-webhook-cert | kubernetes.io/tls | deployment/odh-model-controller, service/odh-model-controller-webhook-service |

## Deployment Security Controls

SecurityContext settings on pod and container specs. These control privilege escalation, filesystem access, and user identity.

### Container Security Contexts

| Deployment | Container | RunAsNonRoot | ReadOnlyFS | Privileged | Source |
|------------|-----------|--------------|------------|------------|--------|
| model-serving-api | server | ? | true | ? | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/odh-model-controller/blob/f1619fe081fa378d03cbfe68903138daf19e66d2/kustomize:config/overlays/odh) |
| odh-model-controller | manager | ? | ? | ? | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/odh-model-controller/blob/f1619fe081fa378d03cbfe68903138daf19e66d2/kustomize:config/overlays/odh) |

## Build Security

Dockerfile patterns and base image analysis. Covers supply chain security: base images, build stages, runtime user, FIPS compliance.

| Path | Base Image | Stages | User | Ports | Architectures | FIPS | Issues |
|------|------------|--------|------|-------|---------------|------|--------|
| `Containerfile` | registry.access.redhat.com/ubi10/ubi-minimal:10.2@sha256:f0c7b9ae9914fcf183e7c36fc46864903c2d2caf3af327421913ae54b3d29e94 | 2 | 65532:65532 |  | multi-arch |  |  |
| `Containerfile.server` | registry.access.redhat.com/ubi10/ubi-minimal:10.2@sha256:f0c7b9ae9914fcf183e7c36fc46864903c2d2caf3af327421913ae54b3d29e94 | 2 | ${USER} |  | multi-arch |  |  |
| `Containerfile.server.konflux` | registry.access.redhat.com/ubi10/ubi-minimal:10.2@sha256:f0c7b9ae9914fcf183e7c36fc46864903c2d2caf3af327421913ae54b3d29e94 | 2 | ${USER} |  | multi-arch |  |  |
| `Dockerfile.konflux` | registry.access.redhat.com/ubi10/ubi-minimal:10.2@sha256:f0c7b9ae9914fcf183e7c36fc46864903c2d2caf3af327421913ae54b3d29e94 | 2 | ${USER} |  | multi-arch |  |  |
| `dev_tools/Containerfile.devspace` | registry.access.redhat.com/ubi10/go-toolset:1.27.4-1796645263@sha256:0f96f84f0f01190e917e36448f3330727d50a7a7b0d7608ae38a3cc451a70108 | 1 | root |  |  |  | Container runs as root user |

