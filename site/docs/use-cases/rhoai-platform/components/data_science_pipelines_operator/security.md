# data-science-pipelines-operator: Security

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Secrets

Kubernetes secrets referenced by this component. Only names and types are shown, not values.

## Deployment Security Controls

SecurityContext settings on pod and container specs. These control privilege escalation, filesystem access, and user identity.

### Container Security Contexts

| Deployment | Container | RunAsNonRoot | ReadOnlyFS | Privileged | Source |
|------------|-----------|--------------|------------|------------|--------|
| __template_value__ | ds-pipeline-api-server | ? | ? | ? | [`config/internal/apiserver/default/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/apiserver/default/deployment.yaml.tmpl) |
| __template_value__ | kube-rbac-proxy | ? | ? | ? | [`config/internal/apiserver/default/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/apiserver/default/deployment.yaml.tmpl) |
| __template_value__ | kube-rbac-proxy-metrics | ? | ? | ? | [`config/internal/apiserver/default/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/apiserver/default/deployment.yaml.tmpl) |
| __template_value__ | ds-pipeline-persistenceagent | ? | ? | ? | [`config/internal/persistence-agent/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/persistence-agent/deployment.yaml.tmpl) |
| __template_value__ | ds-pipeline-scheduledworkflow | ? | ? | ? | [`config/internal/scheduled-workflow/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/scheduled-workflow/deployment.yaml.tmpl) |
| __template_value__ | ds-pipeline-webhook | ? | ? | ? | [`config/internal/webhook/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/webhook/deployment.yaml.tmpl) |
| data-science-pipelines-operator-controller-manager | manager | ? | true | ? | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/kustomize:config/overlays/odh) |
| ds-pipeline-workflow-controller-__template_value__ | ds-pipeline-workflow-controller | true | true | ? | [`config/internal/workflow-controller/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/workflow-controller/deployment.yaml.tmpl) |
| mariadb-__template_value__ | mariadb | ? | ? | ? | [`config/internal/mariadb/default/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/mariadb/default/deployment.yaml.tmpl) |
| minio-__template_value__ | minio | ? | ? | ? | [`config/internal/minio/default/deployment.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/minio/default/deployment.yaml.tmpl) |

## Build Security

Dockerfile patterns and base image analysis. Covers supply chain security: base images, build stages, runtime user, FIPS compliance.

| Path | Base Image | Stages | User | Ports | Architectures | FIPS | Issues |
|------|------------|--------|------|-------|---------------|------|--------|
| `Dockerfile` | registry.access.redhat.com/ubi9/ubi-minimal:latest | 4 | ${USER}:${USER} |  | multi-arch |  | Unpinned base image: go-toolset-${BUILDER_ARCH}; Unpinned base image: registry.access.redhat.com/ubi9/ubi-minimal:latest |
| `Dockerfile.konflux` | registry.redhat.io/ubi9/ubi-minimal-pqc:9.9@sha256:61a3ca2522f175febb87ad1845329089cd922fc0034cebb43b957d591deef3fd | 2 | ${USER}:${USER} |  | multi-arch |  |  |

