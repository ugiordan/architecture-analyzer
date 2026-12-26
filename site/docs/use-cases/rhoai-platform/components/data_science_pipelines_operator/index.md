# data-science-pipelines-operator

> **Architecture snapshot: 2026-12-26** (2026-12-26)


[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

**Repository:** red-hat-data-services/data-science-pipelines-operator  
**Analyzer:** arch-analyzer 0967b4a9feab589edc8d9144f44074382cd9b8b7  
**Extracted:** 2026-12-26T05:24:22Z

## Summary

| Metric | Count |
|--------|-------|
| CRDs | 5 |
| Deployments | 8 |
| Services | 8 |
| Secrets | 0 |
| Cluster Roles | 4 |
| Controller Watches | 20 |

## Component Architecture

CRDs, controllers, and owned Kubernetes resources.

```mermaid
graph LR
    %% Component architecture for data-science-pipelines-operator

    classDef crd fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef controller fill:#3498db,stroke:#2980b9,color:#fff
    classDef component fill:#3498db,stroke:#2980b9,color:#fff
    classDef owned fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef external fill:#95a5a6,stroke:#7f8c8d,color:#fff
    classDef dep fill:#f39c12,stroke:#e67e22,color:#fff

    subgraph controller["data-science-pipelines-operator Controller"]
        dep_1["__template_value__"]
        class dep_1 controller
        dep_2["__template_value__"]
        class dep_2 controller
        dep_3["__template_value__"]
        class dep_3 controller
        dep_4["__template_value__"]
        class dep_4 controller
        dep_5["data-science-pipelines-operator-controller-manager"]
        class dep_5 controller
        dep_6["ds-pipeline-workflow-controller-__template_value__"]
        class dep_6 controller
        dep_7["mariadb-__template_value__"]
        class dep_7 controller
        dep_8["minio-__template_value__"]
        class dep_8 controller
    end

    crd_AIPipelines{{"AIPipelines\ncomponents.platform.opendatahub.io/v1alpha1"}}
    class crd_AIPipelines crd
    crd_AIPipelines -->|"For (reconciles)"| controller
    crd_DataSciencePipelinesApplication{{"DataSciencePipelinesApplication\ndatasciencepipelinesapplications.opendatahub.io/v1"}}
    class crd_DataSciencePipelinesApplication crd
    crd_DataSciencePipelinesApplication -->|"For (reconciles)"| controller
    crd_ScheduledWorkflow{{"ScheduledWorkflow\nkubeflow.org/v1beta1"}}
    class crd_ScheduledWorkflow crd
    crd_Pipeline{{"Pipeline\npipelines.kubeflow.org/v2beta1"}}
    class crd_Pipeline crd
    crd_PipelineVersion{{"PipelineVersion\npipelines.kubeflow.org/v2beta1"}}
    class crd_PipelineVersion crd
    controller -->|"Owns"| owned_9["ConfigMap"]
    class owned_9 owned
    controller -->|"Owns"| owned_10["Deployment"]
    class owned_10 owned
    controller -->|"Owns"| owned_11["NetworkPolicy"]
    class owned_11 owned
    controller -->|"Owns"| owned_12["PersistentVolumeClaim"]
    class owned_12 owned
    controller -->|"Owns"| owned_13["Role"]
    class owned_13 owned
    controller -->|"Owns"| owned_14["RoleBinding"]
    class owned_14 owned
    controller -->|"Owns"| owned_15["Route"]
    class owned_15 owned
    controller -->|"Owns"| owned_16["Secret"]
    class owned_16 owned
    controller -->|"Owns"| owned_17["Service"]
    class owned_17 owned
    controller -->|"Owns"| owned_18["ServiceAccount"]
    class owned_18 owned
    watch_19["ClusterRole"] -->|"Watches"| controller
    class watch_19 external
    watch_20["ClusterRoleBinding"] -->|"Watches"| controller
    class watch_20 external
    watch_21["ConfigMap"] -->|"Watches"| controller
    class watch_21 external
    watch_22["Role"] -->|"Watches"| controller
    class watch_22 external
    watch_23["RoleBinding"] -->|"Watches"| controller
    class watch_23 external
    watch_24["ServiceAccount"] -->|"Watches"| controller
    class watch_24 external
    controller -.->|"depends on"| odh_25["mlflow-operator"]
    class odh_25 dep
    controller -.->|"depends on"| odh_26["odh-platform-utilities"]
    class odh_26 dep
    controller -.->|"depends on"| odh_27["operator-chaos"]
    class odh_27 dep
```

### CRDs

| Group | Version | Kind | Scope | Fields | Validation Rules | Discovery | Source |
|-------|---------|------|-------|--------|------------------|-----------|--------|
| components.platform.opendatahub.io | v1alpha1 | AIPipelines | Cluster | 22 | 1 | YAML | [`config/crd/bases/components.platform.opendatahub.io_aipipelines.yaml`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/crd/bases/components.platform.opendatahub.io_aipipelines.yaml) |
| datasciencepipelinesapplications.opendatahub.io | v1 | DataSciencePipelinesApplication | Namespaced | 296 | 14 | YAML | [`config/crd/bases/datasciencepipelinesapplications.opendatahub.io_datasciencepipelinesapplications.yaml`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/crd/bases/datasciencepipelinesapplications.opendatahub.io_datasciencepipelinesapplications.yaml) |
| kubeflow.org | v1beta1 | ScheduledWorkflow | Namespaced | 5 | 0 | YAML | [`config/crd/bases/scheduledworkflows.yaml`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/crd/bases/scheduledworkflows.yaml) |
| pipelines.kubeflow.org | v2beta1 | Pipeline | Namespaced | 7 | 0 | YAML | [`config/crd/bases/pipelines.kubeflow.org_pipelines.yaml`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/crd/bases/pipelines.kubeflow.org_pipelines.yaml) |
| pipelines.kubeflow.org | v2beta1 | PipelineVersion | Namespaced | 19 | 0 | YAML | [`config/crd/bases/pipelines.kubeflow.org_pipelineversions.yaml`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/crd/bases/pipelines.kubeflow.org_pipelineversions.yaml) |

## Dependencies

### Internal Platform Dependencies

| Component | Interaction |
|-----------|-------------|
| mlflow-operator | Go module dependency: github.com/opendatahub-io/mlflow-operator/api |
| odh-platform-utilities | Go module dependency: github.com/opendatahub-io/odh-platform-utilities |
| operator-chaos | Go module dependency: github.com/opendatahub-io/operator-chaos |

### Key External Dependencies

| Module | Version |
|--------|---------|
| github.com/go-logr/logr | v1.4.4 |
| github.com/prometheus/client_golang | v1.25.0 |
| k8s.io/api | v0.37.4 |
| k8s.io/apiextensions-apiserver | v0.37.4 |
| k8s.io/apimachinery | v0.37.4 |
| k8s.io/client-go | v0.37.4 |
| sigs.k8s.io/controller-runtime | v0.25.3 |

