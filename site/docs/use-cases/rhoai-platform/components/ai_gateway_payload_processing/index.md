# ai-gateway-payload-processing

> **Architecture snapshot: 2026-12-11** (2026-12-11)


[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Dataflow](dataflow.md)

**Repository:** red-hat-data-services/ai-gateway-payload-processing  
**Analyzer:** arch-analyzer 38f92f9d5d2d8792a67ab934006037997888b5eb  
**Extracted:** 2026-12-11T14:37:43Z

## Summary

| Metric | Count |
|--------|-------|
| CRDs | 2 |
| Deployments | 0 |
| Services | 0 |
| Secrets | 0 |
| Cluster Roles | 0 |
| Controller Watches | 6 |

## Component Architecture

CRDs, controllers, and owned Kubernetes resources.

```mermaid
graph LR
    %% Component architecture for ai-gateway-payload-processing

    classDef crd fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef controller fill:#3498db,stroke:#2980b9,color:#fff
    classDef component fill:#3498db,stroke:#2980b9,color:#fff
    classDef owned fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef external fill:#95a5a6,stroke:#7f8c8d,color:#fff
    classDef dep fill:#f39c12,stroke:#e67e22,color:#fff

    subgraph controller["ai-gateway-payload-processing Controller"]
        ctrl_1["Controller"]
        class ctrl_1 controller
    end

    crd_ExternalModel{{"ExternalModel\ninference.opendatahub.io/v1alpha1"}}
    class crd_ExternalModel crd
    crd_ExternalModel -->|"For (reconciles)"| controller
    crd_ExternalProvider{{"ExternalProvider\ninference.opendatahub.io/v1alpha1"}}
    class crd_ExternalProvider crd
    crd_ExternalProvider -->|"For (reconciles)"| controller
    controller -->|"Owns"| owned_2["HTTPRoute"]
    class owned_2 owned
    controller -->|"Owns"| owned_3["Service"]
    class owned_3 owned
    watch_4["ExternalModel"] -->|"Watches"| controller
    class watch_4 external
    watch_5["ExternalProvider"] -->|"Watches"| controller
    class watch_5 external
```

### CRDs

| Group | Version | Kind | Scope | Fields | Validation Rules | Discovery | Source |
|-------|---------|------|-------|--------|------------------|-----------|--------|
| inference.opendatahub.io | v1alpha1 | ExternalModel | Namespaced | 47 | 0 | YAML | [`config/crd/bases/inference.opendatahub.io_externalmodels.yaml`](https://github.com/red-hat-data-services/ai-gateway-payload-processing/blob/a0b4b2f153bf9c355f3d6bdf2df7838f1ce0a859/config/crd/bases/inference.opendatahub.io_externalmodels.yaml) |
| inference.opendatahub.io | v1alpha1 | ExternalProvider | Namespaced | 21 | 0 | YAML | [`config/crd/bases/inference.opendatahub.io_externalproviders.yaml`](https://github.com/red-hat-data-services/ai-gateway-payload-processing/blob/a0b4b2f153bf9c355f3d6bdf2df7838f1ce0a859/config/crd/bases/inference.opendatahub.io_externalproviders.yaml) |

## Dependencies

### Key External Dependencies

| Module | Version |
|--------|---------|
| github.com/go-logr/logr | v1.4.4 |
| github.com/prometheus/client_golang | v1.24.1 |
| google.golang.org/grpc | v1.83.2 |
| k8s.io/api | v0.35.8 |
| k8s.io/apiextensions-apiserver | v0.35.7 |
| k8s.io/apimachinery | v0.35.8 |
| k8s.io/client-go | v0.35.8 |
| sigs.k8s.io/controller-runtime | v0.23.3 |

