# mcp-lifecycle-module-operator

> **Architecture snapshot: 2026-12-11** (2026-12-11)


[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

**Repository:** opendatahub-io/mcp-lifecycle-module-operator  
**Analyzer:** arch-analyzer 38f92f9d5d2d8792a67ab934006037997888b5eb  
**Extracted:** 2026-12-11T14:30:42Z

## Summary

| Metric | Count |
|--------|-------|
| CRDs | 1 |
| Deployments | 6 |
| Services | 1 |
| Secrets | 1 |
| Cluster Roles | 1 |
| Controller Watches | 11 |

## Component Architecture

CRDs, controllers, and owned Kubernetes resources.

```mermaid
graph LR
    %% Component architecture for mcp-lifecycle-module-operator

    classDef crd fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef controller fill:#3498db,stroke:#2980b9,color:#fff
    classDef component fill:#3498db,stroke:#2980b9,color:#fff
    classDef owned fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef external fill:#95a5a6,stroke:#7f8c8d,color:#fff
    classDef dep fill:#f39c12,stroke:#e67e22,color:#fff

    subgraph controller["mcp-lifecycle-module-operator Controller"]
        dep_1["controller-manager"]
        class dep_1 controller
        dep_2["controller-manager"]
        class dep_2 controller
        dep_3["controller-manager"]
        class dep_3 controller
        dep_4["controller-manager"]
        class dep_4 controller
        dep_5["controller-manager"]
        class dep_5 controller
        dep_6["controller-manager"]
        class dep_6 controller
    end

    crd_MCPLifecycleOperator{{"MCPLifecycleOperator\ncomponents.platform.opendatahub.io/v1alpha1"}}
    class crd_MCPLifecycleOperator crd
    crd_MCPLifecycleOperator -->|"For (reconciles)"| controller
    watch_7["APIServer"] -->|"Watches"| controller
    class watch_7 external
    watch_8["ClusterRole"] -->|"Watches"| controller
    class watch_8 external
    watch_9["ClusterRoleBinding"] -->|"Watches"| controller
    class watch_9 external
    watch_10["ConfigMap"] -->|"Watches"| controller
    class watch_10 external
    watch_11["CustomResourceDefinition"] -->|"Watches"| controller
    class watch_11 external
    watch_12["Deployment"] -->|"Watches"| controller
    class watch_12 external
    watch_13["Role"] -->|"Watches"| controller
    class watch_13 external
    watch_14["RoleBinding"] -->|"Watches"| controller
    class watch_14 external
    watch_15["Service"] -->|"Watches"| controller
    class watch_15 external
    watch_16["ServiceAccount"] -->|"Watches"| controller
    class watch_16 external
    controller -.->|"depends on"| odh_17["mcp-lifecycle-operator"]
    class odh_17 dep
    controller -.->|"depends on"| odh_18["odh-platform-utilities"]
    class odh_18 dep
    controller -.->|"depends on"| odh_19["odh-platform-utilities"]
    class odh_19 dep
```

### CRDs

| Group | Version | Kind | Scope | Fields | Validation Rules | Discovery | Source |
|-------|---------|------|-------|--------|------------------|-----------|--------|
| components.platform.opendatahub.io | v1alpha1 | MCPLifecycleOperator | Cluster | 34 | 1 | YAML | [`config/crd/bases/components.platform.opendatahub.io_mcplifecycleoperators.yaml`](https://github.com/opendatahub-io/mcp-lifecycle-module-operator/blob/347d21345221b93211e6edd05a864f4d5dcfbeec/config/crd/bases/components.platform.opendatahub.io_mcplifecycleoperators.yaml) |

## Dependencies

### Internal Platform Dependencies

| Component | Interaction |
|-----------|-------------|
| mcp-lifecycle-operator | Go module dependency: github.com/opendatahub-io/mcp-lifecycle-operator |
| odh-platform-utilities | Go module dependency: github.com/opendatahub-io/odh-platform-utilities |
| odh-platform-utilities | Go module dependency: github.com/opendatahub-io/odh-platform-utilities/framework |

### Key External Dependencies

| Module | Version |
|--------|---------|
| github.com/go-logr/logr | v1.4.4 |
| k8s.io/api | v0.37.3 |
| k8s.io/apiextensions-apiserver | v0.37.3 |
| k8s.io/apimachinery | v0.37.3 |
| k8s.io/client-go | v0.37.3 |
| sigs.k8s.io/controller-runtime | v0.25.3 |

