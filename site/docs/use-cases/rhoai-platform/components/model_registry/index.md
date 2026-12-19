# model-registry

> **Architecture snapshot: 2026-12-19** (2026-12-19)


[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

**Repository:** red-hat-data-services/model-registry  
**Analyzer:** arch-analyzer c27a900dc18d1cb83881cc921d10a584bbcc6dc6  
**Extracted:** 2026-12-19T04:43:18Z

## Summary

| Metric | Count |
|--------|-------|
| CRDs | 0 |
| Deployments | 4 |
| Services | 1 |
| Secrets | 5 |
| Cluster Roles | 6 |
| Controller Watches | 2 |

## Component Architecture

CRDs, controllers, and owned Kubernetes resources.

```mermaid
graph LR
    %% Component architecture for model-registry

    classDef crd fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef controller fill:#3498db,stroke:#2980b9,color:#fff
    classDef component fill:#3498db,stroke:#2980b9,color:#fff
    classDef owned fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef external fill:#95a5a6,stroke:#7f8c8d,color:#fff
    classDef dep fill:#f39c12,stroke:#e67e22,color:#fff

    subgraph controller["model-registry Controller"]
        dep_1["controller-manager"]
        class dep_1 controller
        dep_2["minio"]
        class dep_2 controller
        dep_3["model-catalog-server"]
        class dep_3 controller
        dep_4["seaweedfs"]
        class dep_4 controller
    end
```

### CRDs

No CRDs found in analyzed sources.

## Dependencies

### Key External Dependencies

| Module | Version |
|--------|---------|
| github.com/go-logr/logr | v1.4.4 |
| github.com/go-logr/logr | v1.4.4 |
| k8s.io/api | v0.37.3 |
| k8s.io/api | v0.37.1 |
| k8s.io/apimachinery | v0.37.3 |
| k8s.io/apimachinery | v0.35.2 |
| k8s.io/apimachinery | v0.37.3 |
| k8s.io/apimachinery | v0.37.1 |
| k8s.io/client-go | v0.34.5 |
| k8s.io/client-go | v0.37.3 |
| k8s.io/client-go | v0.37.1 |
| sigs.k8s.io/controller-runtime | v0.22.5 |
| sigs.k8s.io/controller-runtime | v0.25.3 |
| sigs.k8s.io/controller-runtime | v0.25.2 |

