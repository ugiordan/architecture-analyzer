# mcp-lifecycle-module-operator: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

| Type | GVK | Source |
|------|-----|--------|
| For | api/v1alpha1/MCPLifecycleOperator | [`internal/controller/mcplifecycleoperator_reconciler.go:807`](https://github.com/opendatahub-io/mcp-lifecycle-module-operator/blob/347d21345221b93211e6edd05a864f4d5dcfbeec/internal/controller/mcplifecycleoperator_reconciler.go#L807) |
| Watches | /v1/ConfigMap | [`internal/controller/mcplifecycleoperator_reconciler.go:808`](https://github.com/opendatahub-io/mcp-lifecycle-module-operator/blob/347d21345221b93211e6edd05a864f4d5dcfbeec/internal/controller/mcplifecycleoperator_reconciler.go#L808) |
| Watches | /v1/Service | [`internal/controller/mcplifecycleoperator_reconciler.go:811`](https://github.com/opendatahub-io/mcp-lifecycle-module-operator/blob/347d21345221b93211e6edd05a864f4d5dcfbeec/internal/controller/mcplifecycleoperator_reconciler.go#L811) |
| Watches | /v1/ServiceAccount | [`internal/controller/mcplifecycleoperator_reconciler.go:810`](https://github.com/opendatahub-io/mcp-lifecycle-module-operator/blob/347d21345221b93211e6edd05a864f4d5dcfbeec/internal/controller/mcplifecycleoperator_reconciler.go#L810) |
| Watches | apiextensions.k8s.io/v1/CustomResourceDefinition | [`internal/controller/mcplifecycleoperator_reconciler.go:816`](https://github.com/opendatahub-io/mcp-lifecycle-module-operator/blob/347d21345221b93211e6edd05a864f4d5dcfbeec/internal/controller/mcplifecycleoperator_reconciler.go#L816) |
| Watches | apps/v1/Deployment | [`internal/controller/mcplifecycleoperator_reconciler.go:809`](https://github.com/opendatahub-io/mcp-lifecycle-module-operator/blob/347d21345221b93211e6edd05a864f4d5dcfbeec/internal/controller/mcplifecycleoperator_reconciler.go#L809) |
| Watches | config/v1/APIServer | [`internal/controller/mcplifecycleoperator_reconciler.go:819`](https://github.com/opendatahub-io/mcp-lifecycle-module-operator/blob/347d21345221b93211e6edd05a864f4d5dcfbeec/internal/controller/mcplifecycleoperator_reconciler.go#L819) |
| Watches | rbac.authorization.k8s.io/v1/ClusterRole | [`internal/controller/mcplifecycleoperator_reconciler.go:812`](https://github.com/opendatahub-io/mcp-lifecycle-module-operator/blob/347d21345221b93211e6edd05a864f4d5dcfbeec/internal/controller/mcplifecycleoperator_reconciler.go#L812) |
| Watches | rbac.authorization.k8s.io/v1/ClusterRoleBinding | [`internal/controller/mcplifecycleoperator_reconciler.go:813`](https://github.com/opendatahub-io/mcp-lifecycle-module-operator/blob/347d21345221b93211e6edd05a864f4d5dcfbeec/internal/controller/mcplifecycleoperator_reconciler.go#L813) |
| Watches | rbac.authorization.k8s.io/v1/Role | [`internal/controller/mcplifecycleoperator_reconciler.go:814`](https://github.com/opendatahub-io/mcp-lifecycle-module-operator/blob/347d21345221b93211e6edd05a864f4d5dcfbeec/internal/controller/mcplifecycleoperator_reconciler.go#L814) |
| Watches | rbac.authorization.k8s.io/v1/RoleBinding | [`internal/controller/mcplifecycleoperator_reconciler.go:815`](https://github.com/opendatahub-io/mcp-lifecycle-module-operator/blob/347d21345221b93211e6edd05a864f4d5dcfbeec/internal/controller/mcplifecycleoperator_reconciler.go#L815) |

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for mcp-lifecycle-module-operator

    participant KubernetesAPI as Kubernetes API
    participant controller_manager as controller-manager

    KubernetesAPI->>+controller_manager: Watch MCPLifecycleOperator (reconcile)
    KubernetesAPI-->>+controller_manager: Watch ConfigMap (informer)
    KubernetesAPI-->>+controller_manager: Watch Service (informer)
    KubernetesAPI-->>+controller_manager: Watch ServiceAccount (informer)
    KubernetesAPI-->>+controller_manager: Watch CustomResourceDefinition (informer)
    KubernetesAPI-->>+controller_manager: Watch Deployment (informer)
    KubernetesAPI-->>+controller_manager: Watch APIServer (informer)
    KubernetesAPI-->>+controller_manager: Watch ClusterRole (informer)
    KubernetesAPI-->>+controller_manager: Watch ClusterRoleBinding (informer)
    KubernetesAPI-->>+controller_manager: Watch Role (informer)
    KubernetesAPI-->>+controller_manager: Watch RoleBinding (informer)

    Note over controller_manager: Exposed Services
    Note right of controller_manager: webhook-service:443/TCP []

    Note over KubernetesAPI: Defined CRDs
    Note right of KubernetesAPI: MCPLifecycleOperator (components.platform.opendatahub.io/v1alpha1)
```

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

