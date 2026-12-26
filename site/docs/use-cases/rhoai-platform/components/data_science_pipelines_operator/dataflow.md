# data-science-pipelines-operator: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

| Type | GVK | Source |
|------|-----|--------|
| For | aipipelines/v1alpha1/AIPipelines | [`controllers/aipipelines_argo_controller.go:335`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/aipipelines_argo_controller.go#L335) |
| For | aipipelines/v1alpha1/AIPipelines | [`controllers/aipipelines_controller.go:172`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/aipipelines_controller.go#L172) |
| For | api/v1/DataSciencePipelinesApplication | [`controllers/dspipeline_controller.go:987`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/dspipeline_controller.go#L987) |
| Owns | /v1/ConfigMap | [`controllers/dspipeline_controller.go:990`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/dspipeline_controller.go#L990) |
| Owns | /v1/PersistentVolumeClaim | [`controllers/dspipeline_controller.go:993`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/dspipeline_controller.go#L993) |
| Owns | /v1/Secret | [`controllers/dspipeline_controller.go:989`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/dspipeline_controller.go#L989) |
| Owns | /v1/Service | [`controllers/dspipeline_controller.go:991`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/dspipeline_controller.go#L991) |
| Owns | /v1/ServiceAccount | [`controllers/dspipeline_controller.go:992`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/dspipeline_controller.go#L992) |
| Owns | apps/v1/Deployment | [`controllers/dspipeline_controller.go:988`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/dspipeline_controller.go#L988) |
| Owns | networking.k8s.io/v1/NetworkPolicy | [`controllers/dspipeline_controller.go:994`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/dspipeline_controller.go#L994) |
| Owns | rbac.authorization.k8s.io/v1/Role | [`controllers/dspipeline_controller.go:995`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/dspipeline_controller.go#L995) |
| Owns | rbac.authorization.k8s.io/v1/RoleBinding | [`controllers/dspipeline_controller.go:996`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/dspipeline_controller.go#L996) |
| Owns | route/v1/Route | [`controllers/dspipeline_controller.go:997`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/dspipeline_controller.go#L997) |
| Watches | /v1/ConfigMap | [`controllers/aipipelines_argo_controller.go:364`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/aipipelines_argo_controller.go#L364) |
| Watches | /v1/ServiceAccount | [`controllers/aipipelines_argo_controller.go:365`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/aipipelines_argo_controller.go#L365) |
| Watches | rbac.authorization.k8s.io/v1/ClusterRole | [`controllers/aipipelines_argo_controller.go:368`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/aipipelines_argo_controller.go#L368) |
| Watches | rbac.authorization.k8s.io/v1/ClusterRoleBinding | [`controllers/aipipelines_argo_controller.go:369`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/aipipelines_argo_controller.go#L369) |
| Watches | rbac.authorization.k8s.io/v1/Role | [`controllers/aipipelines_argo_controller.go:366`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/aipipelines_argo_controller.go#L366) |
| Watches | rbac.authorization.k8s.io/v1/RoleBinding | [`controllers/aipipelines_argo_controller.go:367`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/controllers/aipipelines_argo_controller.go#L367) |

### Programmatic Resource Operations

| Verb | Kind | Group | Condition |
|------|------|-------|----------|
| update | AIPipelines | aipipelines |  |
| create | Unstructured | unstructured |  |
| update | Unstructured | unstructured |  |
| update | DataSciencePipelinesApplication | api |  |

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for data-science-pipelines-operator

    participant KubernetesAPI as Kubernetes API
    participant n___template_value__ as __template_value__
    participant data_science_pipelines_operator_controller_manager as data-science-pipelines-operator-controller-manager
    participant ds_pipeline_workflow_controller___template_value__ as ds-pipeline-workflow-controller-__template_value__
    participant mariadb___template_value__ as mariadb-__template_value__
    participant minio___template_value__ as minio-__template_value__

    KubernetesAPI->>+n___template_value__: Watch AIPipelines (reconcile)
    KubernetesAPI->>+n___template_value__: Watch AIPipelines (reconcile)
    KubernetesAPI->>+n___template_value__: Watch DataSciencePipelinesApplication (reconcile)
    n___template_value__->>KubernetesAPI: Create/Update ConfigMap
    n___template_value__->>KubernetesAPI: Create/Update PersistentVolumeClaim
    n___template_value__->>KubernetesAPI: Create/Update Secret
    n___template_value__->>KubernetesAPI: Create/Update Service
    n___template_value__->>KubernetesAPI: Create/Update ServiceAccount
    n___template_value__->>KubernetesAPI: Create/Update Deployment
    n___template_value__->>KubernetesAPI: Create/Update NetworkPolicy
    n___template_value__->>KubernetesAPI: Create/Update Role
    n___template_value__->>KubernetesAPI: Create/Update RoleBinding
    n___template_value__->>KubernetesAPI: Create/Update Route
    KubernetesAPI-->>+n___template_value__: Watch ConfigMap (informer)
    KubernetesAPI-->>+n___template_value__: Watch ServiceAccount (informer)
    KubernetesAPI-->>+n___template_value__: Watch ClusterRole (informer)
    KubernetesAPI-->>+n___template_value__: Watch ClusterRoleBinding (informer)
    KubernetesAPI-->>+n___template_value__: Watch Role (informer)
    KubernetesAPI-->>+n___template_value__: Watch RoleBinding (informer)

    Note over n___template_value__: Exposed Services
    Note right of n___template_value__: __template_value__:8443/TCP [proxy]
    Note right of n___template_value__: __template_value__:8445/TCP [prom-metrics]
    Note right of n___template_value__: __template_value__:8888/TCP [http]
    Note right of n___template_value__: __template_value__:8887/TCP [grpc]
    Note right of n___template_value__: __template_value__:8443/TCP [webhook]
    Note right of n___template_value__: data-science-pipelines-operator-service:8443/TCP [https]
    Note right of n___template_value__: ds-pipeline-workflow-controller-metrics-__template_value__:9090/TCP [metrics]
    Note right of n___template_value__: mariadb-__template_value__:3306/TCP []
    Note right of n___template_value__: minio-__template_value__:9000/TCP [http]
    Note right of n___template_value__: minio-__template_value__:80/TCP [kfp-ui-http]
    Note right of n___template_value__: minio-service:9000/TCP [http]
    Note right of n___template_value__: ml-pipeline:8443/TCP [proxy]
    Note right of n___template_value__: ml-pipeline:8888/TCP [http]
    Note right of n___template_value__: ml-pipeline:8887/TCP [grpc]

    Note over KubernetesAPI: Defined CRDs
    Note right of KubernetesAPI: AIPipelines (components.platform.opendatahub.io/v1alpha1)
    Note right of KubernetesAPI: DataSciencePipelinesApplication (datasciencepipelinesapplications.opendatahub.io/v1)
    Note right of KubernetesAPI: ScheduledWorkflow (kubeflow.org/v1beta1)
    Note right of KubernetesAPI: Pipeline (pipelines.kubeflow.org/v2beta1)
    Note right of KubernetesAPI: PipelineVersion (pipelines.kubeflow.org/v2beta1)
```

### Webhooks

| Name | Type | Path | Failure Policy | Service | Overlays | Enable Condition | Sources |
|------|------|------|----------------|---------|----------|------------------|----------|
| pipelineversions.pipelines.kubeflow.org | mutating | /webhooks/mutate-pipelineversion | Fail | __template_value__/__template_value__ |  |  | [`config/internal/webhook/mutating_webhook.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/webhook/mutating_webhook.yaml.tmpl) |
| pipelineversions.pipelines.kubeflow.org | validating | /webhooks/validate-pipelineversion | Fail | __template_value__/__template_value__ |  |  | [`config/internal/webhook/validating_webhook.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/webhook/validating_webhook.yaml.tmpl) |

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

### ConfigMaps

| Name | Data Keys | Source |
|------|-----------|--------|
| workflow-controller-configmap |  | [`config/argo/configmap.workflow-controller-configmap.yaml`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/argo/configmap.workflow-controller-configmap.yaml) |

