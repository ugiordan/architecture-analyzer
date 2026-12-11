# trustyai-service-operator

> **Architecture snapshot: 2026-12-11** (2026-12-11)


[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

**Repository:** red-hat-data-services/trustyai-service-operator  
**Analyzer:** arch-analyzer 38f92f9d5d2d8792a67ab934006037997888b5eb  
**Extracted:** 2026-12-11T14:31:02Z

## Summary

| Metric | Count |
|--------|-------|
| CRDs | 5 |
| Deployments | 1 |
| Services | 3 |
| Secrets | 1 |
| Cluster Roles | 0 |
| Controller Watches | 29 |

## Component Architecture

CRDs, controllers, and owned Kubernetes resources.

```mermaid
graph LR
    %% Component architecture for trustyai-service-operator

    classDef crd fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef controller fill:#3498db,stroke:#2980b9,color:#fff
    classDef component fill:#3498db,stroke:#2980b9,color:#fff
    classDef owned fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef external fill:#95a5a6,stroke:#7f8c8d,color:#fff
    classDef dep fill:#f39c12,stroke:#e67e22,color:#fff

    subgraph controller["trustyai-service-operator Controller"]
        dep_1["trustyai-service-operator-controller-manager"]
        class dep_1 controller
    end

    crd_EvalHub{{"EvalHub\ntrustyai.opendatahub.io/v1"}}
    class crd_EvalHub crd
    crd_EvalHub -->|"For (reconciles)"| controller
    crd_TrustyAIService{{"TrustyAIService\ntrustyai.opendatahub.io/v1"}}
    class crd_TrustyAIService crd
    crd_TrustyAIService -->|"For (reconciles)"| controller
    crd_EvalHub{{"EvalHub\ntrustyai.opendatahub.io/v1alpha1"}}
    class crd_EvalHub crd
    crd_EvalHub -->|"For (reconciles)"| controller
    crd_LMEvalJob{{"LMEvalJob\ntrustyai.opendatahub.io/v1alpha1"}}
    class crd_LMEvalJob crd
    crd_LMEvalJob -->|"For (reconciles)"| controller
    crd_TrustyAIService{{"TrustyAIService\ntrustyai.opendatahub.io/v1alpha1"}}
    class crd_TrustyAIService crd
    crd_TrustyAIService -->|"For (reconciles)"| controller
    controller -->|"Owns"| owned_2["ConfigMap"]
    class owned_2 owned
    controller -->|"Owns"| owned_3["Deployment"]
    class owned_3 owned
    controller -->|"Owns"| owned_4["NetworkPolicy"]
    class owned_4 owned
    controller -->|"Owns"| owned_5["RoleBinding"]
    class owned_5 owned
    controller -->|"Owns"| owned_6["Service"]
    class owned_6 owned
    controller -->|"Owns"| owned_7["ServiceAccount"]
    class owned_7 owned
    controller -->|"Owns"| owned_8["ServiceMonitor"]
    class owned_8 owned
    watch_9["ConfigMap"] -->|"Watches"| controller
    class watch_9 external
    watch_10["Deployment"] -->|"Watches"| controller
    class watch_10 external
    watch_11["Namespace"] -->|"Watches"| controller
    class watch_11 external
    watch_12["NemoGuardrails"] -->|"Watches"| controller
    class watch_12 external
    watch_13["NetworkPolicy"] -->|"Watches"| controller
    class watch_13 external
    watch_14["Pod"] -->|"Watches"| controller
    class watch_14 external
    controller -.->|"depends on"| odh_15["odh-platform-utilities"]
    class odh_15 dep
    controller -.->|"depends on"| odh_16["odh-platform-utilities"]
    class odh_16 dep
```

### CRDs

| Group | Version | Kind | Scope | Fields | Validation Rules | Discovery | Source |
|-------|---------|------|-------|--------|------------------|-----------|--------|
| trustyai.opendatahub.io | v1 | EvalHub | Namespaced | 19 | 0 | Go AST | [`/home/runner/work/_temp/arch-analyzer-repos/trustyai-service-operator/api/evalhub/v1/evalhub_types.go`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf//home/runner/work/_temp/arch-analyzer-repos/trustyai-service-operator/api/evalhub/v1/evalhub_types.go) |
| trustyai.opendatahub.io | v1 | TrustyAIService | Namespaced | 19 | 0 | Go AST | [`/home/runner/work/_temp/arch-analyzer-repos/trustyai-service-operator/api/tas/v1/trustyaiservice_types.go`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf//home/runner/work/_temp/arch-analyzer-repos/trustyai-service-operator/api/tas/v1/trustyaiservice_types.go) |
| trustyai.opendatahub.io | v1alpha1 | EvalHub | Namespaced | 19 | 0 | Go AST | [`/home/runner/work/_temp/arch-analyzer-repos/trustyai-service-operator/api/evalhub/v1alpha1/evalhub_types.go`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf//home/runner/work/_temp/arch-analyzer-repos/trustyai-service-operator/api/evalhub/v1alpha1/evalhub_types.go) |
| trustyai.opendatahub.io | v1alpha1 | LMEvalJob | Namespaced | 19 | 0 | Go AST | [`/home/runner/work/_temp/arch-analyzer-repos/trustyai-service-operator/api/lmes/v1alpha1/lmevaljob_types.go`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf//home/runner/work/_temp/arch-analyzer-repos/trustyai-service-operator/api/lmes/v1alpha1/lmevaljob_types.go) |
| trustyai.opendatahub.io | v1alpha1 | TrustyAIService | Namespaced | 19 | 0 | Go AST | [`/home/runner/work/_temp/arch-analyzer-repos/trustyai-service-operator/api/tas/v1alpha1/trustyaiservice_types.go`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf//home/runner/work/_temp/arch-analyzer-repos/trustyai-service-operator/api/tas/v1alpha1/trustyaiservice_types.go) |

## Dependencies

### Internal Platform Dependencies

| Component | Interaction |
|-----------|-------------|
| odh-platform-utilities | Go module dependency: github.com/opendatahub-io/odh-platform-utilities |
| odh-platform-utilities | Go module dependency: github.com/opendatahub-io/odh-platform-utilities/framework |

### Key External Dependencies

| Module | Version |
|--------|---------|
| github.com/go-logr/logr | v1.4.4 |
| github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring | v0.74.0 |
| github.com/prometheus/client_golang | v1.24.1 |
| k8s.io/api | v0.37.1 |
| k8s.io/api | v0.34.5 |
| k8s.io/apiextensions-apiserver | v0.34.5 |
| k8s.io/apimachinery | v0.34.5 |
| k8s.io/apimachinery | v0.37.1 |
| k8s.io/client-go | v0.34.5 |
| k8s.io/client-go | v0.37.1 |
| sigs.k8s.io/controller-runtime | v0.22.5 |
| sigs.k8s.io/controller-runtime | v0.25.1 |

