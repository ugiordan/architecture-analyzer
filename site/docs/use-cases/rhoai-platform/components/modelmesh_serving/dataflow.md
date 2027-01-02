# modelmesh-serving: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

| Type | GVK | Source |
|------|-----|--------|
| For | /v1/Namespace | [`controllers/service_controller.go:476`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/service_controller.go#L476) |
| For | apps/v1/Deployment | [`controllers/service_controller.go:449`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/service_controller.go#L449) |
| For | serving/v1alpha1/Predictor | [`controllers/predictor_controller.go:594`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/predictor_controller.go#L594) |
| For | serving/v1alpha1/ServingRuntime | [`controllers/servingruntime_controller.go:607`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/servingruntime_controller.go#L607) |
| Owns | /v1/Service | [`controllers/service_controller.go:433`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/service_controller.go#L433) |
| Owns | apps/v1/Deployment | [`controllers/servingruntime_controller.go:608`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/servingruntime_controller.go#L608) |
| Watches | /v1/ConfigMap | [`controllers/servingruntime_controller.go:610`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/servingruntime_controller.go#L610) |
| Watches | /v1/ConfigMap | [`controllers/service_controller.go:454`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/service_controller.go#L454) |
| Watches | /v1/ConfigMap | [`controllers/service_controller.go:477`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/service_controller.go#L477) |
| Watches | /v1/Namespace | [`controllers/servingruntime_controller.go:626`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/servingruntime_controller.go#L626) |
| Watches | /v1/Secret | [`controllers/servingruntime_controller.go:650`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/servingruntime_controller.go#L650) |
| Watches | monitoring/v1/ServiceMonitor | [`controllers/service_controller.go:499`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/service_controller.go#L499) |
| Watches | monitoring/v1/ServiceMonitor | [`controllers/service_controller.go:465`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/service_controller.go#L465) |
| Watches | serving/v1alpha1/ClusterServingRuntime | [`controllers/servingruntime_controller.go:643`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/servingruntime_controller.go#L643) |
| Watches | serving/v1alpha1/Predictor | [`controllers/servingruntime_controller.go:619`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/servingruntime_controller.go#L619) |
| Watches | serving/v1beta1/InferenceService | [`controllers/servingruntime_controller.go:633`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/servingruntime_controller.go#L633) |
| Watches | serving/v1beta1/InferenceService | [`controllers/predictor_controller.go:602`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/controllers/predictor_controller.go#L602) |

### Programmatic Resource Operations

| Verb | Kind | Group | Condition |
|------|------|-------|----------|
| create | HorizontalPodAutoscaler | autoscaling |  |
| update | HorizontalPodAutoscaler | autoscaling |  |
| delete | HorizontalPodAutoscaler | autoscaling |  |
| delete | ConfigMap |  |  |
| create | ConfigMap |  |  |
| update | ConfigMap |  |  |
| delete | Service |  |  |
| create | Service |  |  |
| update | Service |  |  |
| delete | ServiceMonitor | monitoring |  |
| create | ServiceMonitor | monitoring |  |
| update | ServiceMonitor | monitoring |  |
| delete | Secret |  |  |

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for modelmesh-serving

    participant KubernetesAPI as Kubernetes API
    participant n___template_value_____template_value__ as __template_value__-__template_value__
    participant controller_manager as controller-manager
    participant etcd as etcd
    participant modelmesh_controller as modelmesh-controller

    KubernetesAPI->>+n___template_value_____template_value__: Watch Namespace (reconcile)
    KubernetesAPI->>+n___template_value_____template_value__: Watch Deployment (reconcile)
    KubernetesAPI->>+n___template_value_____template_value__: Watch Predictor (reconcile)
    KubernetesAPI->>+n___template_value_____template_value__: Watch ServingRuntime (reconcile)
    n___template_value_____template_value__->>KubernetesAPI: Create/Update Service
    n___template_value_____template_value__->>KubernetesAPI: Create/Update Deployment
    KubernetesAPI-->>+n___template_value_____template_value__: Watch ConfigMap (informer)
    KubernetesAPI-->>+n___template_value_____template_value__: Watch ConfigMap (informer)
    KubernetesAPI-->>+n___template_value_____template_value__: Watch ConfigMap (informer)
    KubernetesAPI-->>+n___template_value_____template_value__: Watch Namespace (informer)
    KubernetesAPI-->>+n___template_value_____template_value__: Watch Secret (informer)
    KubernetesAPI-->>+n___template_value_____template_value__: Watch ServiceMonitor (informer)
    KubernetesAPI-->>+n___template_value_____template_value__: Watch ServiceMonitor (informer)
    KubernetesAPI-->>+n___template_value_____template_value__: Watch ClusterServingRuntime (informer)
    KubernetesAPI-->>+n___template_value_____template_value__: Watch Predictor (informer)
    KubernetesAPI-->>+n___template_value_____template_value__: Watch InferenceService (informer)
    KubernetesAPI-->>+n___template_value_____template_value__: Watch InferenceService (informer)

    Note over n___template_value_____template_value__: Exposed Services
    Note right of n___template_value_____template_value__: etcd:2379/TCP [etcd-client-port]
    Note right of n___template_value_____template_value__: modelmesh-controller:8080/TCP []
    Note right of n___template_value_____template_value__: modelmesh-webhook-server-service:9443/TCP []

    Note over KubernetesAPI: Defined CRDs
    Note right of KubernetesAPI: ClusterServingRuntime (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: Predictor (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: ServingRuntime (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: InferenceService (serving.kserve.io/v1beta1)
```

### Webhooks

| Name | Type | Path | Failure Policy | Service | Overlays | Enable Condition | Sources |
|------|------|------|----------------|---------|----------|------------------|----------|
| conversion-unknown | conversion | /convert |  | /webhook-service |  |  | [`config/crd/patches/webhook_in_predictors.yaml`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/config/crd/patches/webhook_in_predictors.yaml) |
| conversion-unknown | conversion | /convert |  | /webhook-service |  |  | [`config/crd/patches/webhook_in_servingruntimes.yaml`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/config/crd/patches/webhook_in_servingruntimes.yaml) |
| servingruntime.modelmesh-webhook-server.default | validating | /validate-serving-modelmesh-io-v1alpha1-servingruntime | Fail | opendatahub/modelmesh-webhook-server-service | config/overlays/odh |  | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/config/webhook/manifests.yaml), [`kustomize:config/overlays/odh (modelmesh-servingruntime.serving.kserve.io)`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/kustomize:config/overlays/odh %28modelmesh-servingruntime.serving.kserve.io%29) |

### HTTP Endpoints

| Method | Path | Source |
|--------|------|--------|
| * | /debug/ | [`main.go:339`](https://github.com/red-hat-data-services/modelmesh-serving/blob/a194beed7d22ef992efd01afb0bbdb6aaf6bdc23/main.go#L339) |

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

