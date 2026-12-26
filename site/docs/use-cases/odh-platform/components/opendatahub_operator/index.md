# opendatahub-operator

> **Architecture snapshot: 2026-12-26** (2026-12-26)


[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

**Repository:** opendatahub-io/opendatahub-operator  
**Analyzer:** arch-analyzer 0967b4a9feab589edc8d9144f44074382cd9b8b7  
**Extracted:** 2026-12-26T05:22:17Z

## Summary

| Metric | Count |
|--------|-------|
| CRDs | 8 |
| Deployments | 25 |
| Services | 3 |
| Secrets | 4 |
| Cluster Roles | 16 |
| Controller Watches | 23 |

## Component Architecture

CRDs, controllers, and owned Kubernetes resources.

```mermaid
graph LR
    %% Component architecture for opendatahub-operator

    classDef crd fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef controller fill:#3498db,stroke:#2980b9,color:#fff
    classDef component fill:#3498db,stroke:#2980b9,color:#fff
    classDef owned fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef external fill:#95a5a6,stroke:#7f8c8d,color:#fff
    classDef dep fill:#f39c12,stroke:#e67e22,color:#fff

    subgraph controller["opendatahub-operator Controller"]
        dep_1["aws-cloud-manager-operator"]
        class dep_1 controller
        dep_2["aws-cloud-manager-operator"]
        class dep_2 controller
        dep_3["aws-cloud-manager-operator"]
        class dep_3 controller
        dep_4["azure-cloud-manager-operator"]
        class dep_4 controller
        dep_5["azure-cloud-manager-operator"]
        class dep_5 controller
        dep_6["azure-cloud-manager-operator"]
        class dep_6 controller
        dep_7["controller-manager"]
        class dep_7 controller
        dep_8["controller-manager"]
        class dep_8 controller
        dep_9["controller-manager"]
        class dep_9 controller
        dep_10["controller-manager"]
        class dep_10 controller
        dep_11["controller-manager"]
        class dep_11 controller
        dep_12["controller-manager"]
        class dep_12 controller
        dep_13["controller-manager"]
        class dep_13 controller
        dep_14["coreweave-cloud-manager-operator"]
        class dep_14 controller
        dep_15["coreweave-cloud-manager-operator"]
        class dep_15 controller
        dep_16["coreweave-cloud-manager-operator"]
        class dep_16 controller
        dep_17["gcloud-cloud-manager-operator"]
        class dep_17 controller
        dep_18["gcloud-cloud-manager-operator"]
        class dep_18 controller
        dep_19["gcloud-cloud-manager-operator"]
        class dep_19 controller
        dep_20["rhods-operator"]
        class dep_20 controller
        dep_21["rhods-operator"]
        class dep_21 controller
        dep_22["rhods-operator"]
        class dep_22 controller
        dep_23["rhods-operator"]
        class dep_23 controller
        dep_24["rhods-operator"]
        class dep_24 controller
        dep_25["rhods-operator"]
        class dep_25 controller
    end

    crd_Kueue{{"Kueue\ncomponents.platform.opendatahub.io/v1alpha1"}}
    class crd_Kueue crd
    crd_Platform{{"Platform\nconfig.opendatahub.io/v1alpha2"}}
    class crd_Platform crd
    crd_PlatformModule{{"PlatformModule\nconfig.opendatahub.io/v1alpha2"}}
    class crd_PlatformModule crd
    crd_DataScienceCluster{{"DataScienceCluster\ndatasciencecluster.opendatahub.io/v3"}}
    class crd_DataScienceCluster crd
    crd_DSCInitialization{{"DSCInitialization\ndscinitialization.opendatahub.io/v2"}}
    class crd_DSCInitialization crd
    crd_HardwareProfile{{"HardwareProfile\ninfrastructure.opendatahub.io/v1"}}
    class crd_HardwareProfile crd
    crd_Auth{{"Auth\nservices.platform.opendatahub.io/v1alpha1"}}
    class crd_Auth crd
    crd_GatewayConfig{{"GatewayConfig\nservices.platform.opendatahub.io/v1alpha1"}}
    class crd_GatewayConfig crd
    controller -->|"Owns"| owned_26["ClusterRole"]
    class owned_26 owned
    controller -->|"Owns"| owned_27["ClusterRoleBinding"]
    class owned_27 owned
    controller -->|"Owns"| owned_28["ConfigMap"]
    class owned_28 owned
    controller -->|"Owns"| owned_29["Deployment"]
    class owned_29 owned
    controller -->|"Owns"| owned_30["MutatingWebhookConfiguration"]
    class owned_30 owned
    controller -->|"Owns"| owned_31["NetworkPolicy"]
    class owned_31 owned
    controller -->|"Owns"| owned_32["PodMonitor"]
    class owned_32 owned
    controller -->|"Owns"| owned_33["PrometheusRule"]
    class owned_33 owned
    controller -->|"Owns"| owned_34["Role"]
    class owned_34 owned
    controller -->|"Owns"| owned_35["RoleBinding"]
    class owned_35 owned
    controller -->|"Owns"| owned_36["Secret"]
    class owned_36 owned
    controller -->|"Owns"| owned_37["Service"]
    class owned_37 owned
    controller -->|"Owns"| owned_38["ServiceAccount"]
    class owned_38 owned
    controller -->|"Owns"| owned_39["ValidatingWebhookConfiguration"]
    class owned_39 owned
    watch_40["Auth"] -->|"Watches"| controller
    class watch_40 external
    watch_41["ClusterRole"] -->|"Watches"| controller
    class watch_41 external
    watch_42["CustomResourceDefinition"] -->|"Watches"| controller
    class watch_42 external
    watch_43["Namespace"] -->|"Watches"| controller
    class watch_43 external
    watch_44["ValidatingWebhookConfiguration"] -->|"Watches"| controller
    class watch_44 external
    controller -.->|"depends on"| odh_45["odh-platform-utilities"]
    class odh_45 dep
    controller -.->|"depends on"| odh_46["odh-platform-utilities"]
    class odh_46 dep
    controller -.->|"depends on"| odh_47["opendatahub-operator"]
    class odh_47 dep
    controller -.->|"depends on"| odh_48["opendatahub-operator"]
    class odh_48 dep
    controller -.->|"depends on"| odh_49["opendatahub-operator"]
    class odh_49 dep
    controller -.->|"depends on"| odh_50["opendatahub-operator"]
    class odh_50 dep
    controller -.->|"depends on"| odh_51["opendatahub-operator"]
    class odh_51 dep
    controller -.->|"depends on"| odh_52["opendatahub-operator"]
    class odh_52 dep
    controller -.->|"depends on"| odh_53["opendatahub-operator"]
    class odh_53 dep
    controller -.->|"depends on"| odh_54["opendatahub-operator"]
    class odh_54 dep
    controller -.->|"depends on"| odh_55["opendatahub-operator"]
    class odh_55 dep
    controller -.->|"depends on"| odh_56["opendatahub-operator"]
    class odh_56 dep
    controller -.->|"depends on"| odh_57["opendatahub-operator"]
    class odh_57 dep
    controller -.->|"depends on"| odh_58["opendatahub-operator"]
    class odh_58 dep
```

### CRDs

| Group | Version | Kind | Scope | Fields | Validation Rules | Discovery | Source |
|-------|---------|------|-------|--------|------------------|-----------|--------|
| components.platform.opendatahub.io | v1alpha1 | Kueue | Cluster | 24 | 1 | YAML | [`config/crd/bases/components.platform.opendatahub.io_kueues.yaml`](https://github.com/opendatahub-io/opendatahub-operator/blob/533b876c2268b8d446a6856643b3eb968df7610b/config/crd/bases/components.platform.opendatahub.io_kueues.yaml) |
| config.opendatahub.io | v1alpha2 | Platform | Cluster | 54 | 1 | YAML | [`config/crd/bases/config.opendatahub.io_platforms.yaml`](https://github.com/opendatahub-io/opendatahub-operator/blob/533b876c2268b8d446a6856643b3eb968df7610b/config/crd/bases/config.opendatahub.io_platforms.yaml) |
| config.opendatahub.io | v1alpha2 | PlatformModule | Cluster | 25 | 0 | YAML | [`config/crd/bases/config.opendatahub.io_platformmodules.yaml`](https://github.com/opendatahub-io/opendatahub-operator/blob/533b876c2268b8d446a6856643b3eb968df7610b/config/crd/bases/config.opendatahub.io_platformmodules.yaml) |
| datasciencecluster.opendatahub.io | v3 | DataScienceCluster | Cluster | 231 | 10 | YAML | [`config/crd/bases/datasciencecluster.opendatahub.io_datascienceclusters.yaml`](https://github.com/opendatahub-io/opendatahub-operator/blob/533b876c2268b8d446a6856643b3eb968df7610b/config/crd/bases/datasciencecluster.opendatahub.io_datascienceclusters.yaml) |
| dscinitialization.opendatahub.io | v2 | DSCInitialization | Cluster | 74 | 15 | YAML | [`config/crd/bases/dscinitialization.opendatahub.io_dscinitializations.yaml`](https://github.com/opendatahub-io/opendatahub-operator/blob/533b876c2268b8d446a6856643b3eb968df7610b/config/crd/bases/dscinitialization.opendatahub.io_dscinitializations.yaml) |
| infrastructure.opendatahub.io | v1 | HardwareProfile | Namespaced | 27 | 2 | YAML | [`config/crd/bases/infrastructure.opendatahub.io_hardwareprofiles.yaml`](https://github.com/opendatahub-io/opendatahub-operator/blob/533b876c2268b8d446a6856643b3eb968df7610b/config/crd/bases/infrastructure.opendatahub.io_hardwareprofiles.yaml) |
| services.platform.opendatahub.io | v1alpha1 | Auth | Cluster | 18 | 4 | YAML | [`config/crd/bases/services.platform.opendatahub.io_auths.yaml`](https://github.com/opendatahub-io/opendatahub-operator/blob/533b876c2268b8d446a6856643b3eb968df7610b/config/crd/bases/services.platform.opendatahub.io_auths.yaml) |
| services.platform.opendatahub.io | v1alpha1 | GatewayConfig | Cluster | 84 | 8 | YAML | [`config/crd/bases/services.platform.opendatahub.io_gatewayconfigs.yaml`](https://github.com/opendatahub-io/opendatahub-operator/blob/533b876c2268b8d446a6856643b3eb968df7610b/config/crd/bases/services.platform.opendatahub.io_gatewayconfigs.yaml) |

## Dependencies

### Internal Platform Dependencies

| Component | Interaction |
|-----------|-------------|
| odh-platform-utilities | Go module dependency: github.com/opendatahub-io/odh-platform-utilities |
| odh-platform-utilities | Go module dependency: github.com/opendatahub-io/odh-platform-utilities/framework |
| opendatahub-operator | Go module dependency: github.com/opendatahub-io/opendatahub-operator/pkg/failureclassifier |
| opendatahub-operator | Go module dependency: github.com/opendatahub-io/opendatahub-operator/pkg/clusterhealth |
| opendatahub-operator | Go module dependency: github.com/opendatahub-io/opendatahub-operator/pkg/mcptools |
| opendatahub-operator | Go module dependency: github.com/opendatahub-io/opendatahub-operator/v2 |
| opendatahub-operator | Go module dependency: github.com/opendatahub-io/opendatahub-operator/pkg/clusterhealth |
| opendatahub-operator | Go module dependency: github.com/opendatahub-io/opendatahub-operator/pkg/scoperules |
| opendatahub-operator | Go module dependency: github.com/opendatahub-io/opendatahub-operator/pkg/clusterhealth |
| opendatahub-operator | Go module dependency: github.com/opendatahub-io/opendatahub-operator/pkg/failureclassifier |
| opendatahub-operator | Go module dependency: github.com/opendatahub-io/opendatahub-operator/pkg/scoperules |
| opendatahub-operator | Go module dependency: github.com/opendatahub-io/opendatahub-operator/pkg/clusterhealth |
| opendatahub-operator | Go module dependency: github.com/opendatahub-io/opendatahub-operator/pkg/clusterhealth |
| opendatahub-operator | Go module dependency: github.com/opendatahub-io/opendatahub-operator/pkg/failureclassifier |

### Key External Dependencies

| Module | Version |
|--------|---------|
| github.com/go-logr/logr | v1.4.4 |
| github.com/operator-framework/api | v0.46.0 |
| github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring | v0.74.0 |
| github.com/prometheus/client_golang | v1.24.0 |
| k8s.io/api | v0.35.3 |
| k8s.io/api | v0.37.1 |
| k8s.io/api | v0.36.3 |
| k8s.io/api | v0.35.3 |
| k8s.io/apiextensions-apiserver | v0.37.1 |
| k8s.io/apimachinery | v0.36.3 |
| k8s.io/apimachinery | v0.35.3 |
| k8s.io/apimachinery | v0.37.1 |
| k8s.io/apimachinery | v0.35.3 |
| k8s.io/apimachinery | v0.35.3 |
| k8s.io/apimachinery | v0.35.3 |
| k8s.io/client-go | v0.35.3 |
| k8s.io/client-go | v0.37.1 |
| k8s.io/client-go | v0.35.3 |
| k8s.io/client-go | v0.35.3 |
| k8s.io/client-go | v0.36.3 |
| k8s.io/client-go | v0.35.3 |
| sigs.k8s.io/controller-runtime | v0.22.4 |
| sigs.k8s.io/controller-runtime | v0.25.2 |
| sigs.k8s.io/controller-runtime | v0.22.4 |
| sigs.k8s.io/controller-runtime | v0.22.4 |
| sigs.k8s.io/controller-runtime | v0.22.4 |

