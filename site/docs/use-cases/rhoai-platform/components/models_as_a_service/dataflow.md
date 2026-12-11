# models-as-a-service: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

| Type | GVK | Source |
|------|-----|--------|
| For | apps/v1/Deployment | [`maas-controller/pkg/controller/maas/self_deployment_controller.go:1448`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/self_deployment_controller.go#L1448) |
| For | maas/v1alpha1/AITenant | [`maas-controller/pkg/controller/maas/aitenant_controller.go:359`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/aitenant_controller.go#L359) |
| For | maas/v1alpha1/ExternalModel | [`maas-controller/pkg/reconciler/externalmodel/reconciler.go:529`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/reconciler/externalmodel/reconciler.go#L529) |
| For | maas/v1alpha1/MaaSAuthPolicy | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:2556`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L2556) |
| For | maas/v1alpha1/MaaSModelRef | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:717`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L717) |
| For | maas/v1alpha1/MaaSSubscription | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1771`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1771) |
| For | maas/v1alpha1/MaasTenantConfig | [`maas-controller/pkg/controller/maas/tenant_controller.go:375`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/tenant_controller.go#L375) |
| Watches | /v1/Namespace | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:2630`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L2630) |
| Watches | /v1/Namespace | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1850`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1850) |
| Watches | apis/v1/HTTPRoute | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:2562`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L2562) |
| Watches | apis/v1/HTTPRoute | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:723`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L723) |
| Watches | apis/v1/HTTPRoute | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1784`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1784) |
| Watches | apix/v1alpha2/InferenceObjective | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1822`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1822) |
| Watches | maas/v1alpha1/AITenant | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:2576`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L2576) |
| Watches | maas/v1alpha1/AITenant | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:791`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L791) |
| Watches | maas/v1alpha1/AITenant | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1793`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1793) |
| Watches | maas/v1alpha1/MaaSAuthPolicy | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:785`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L785) |
| Watches | maas/v1alpha1/MaaSModelRef | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:734`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L734) |
| Watches | maas/v1alpha1/MaaSModelRef | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1788`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1788) |
| Watches | maas/v1alpha1/MaaSModelRef | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:2566`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L2566) |
| Watches | maas/v1alpha1/MaaSSubscription | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:2589`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L2589) |
| Watches | maas/v1alpha1/MaaSSubscription | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:781`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L781) |
| Watches | maas/v1alpha1/MaasTenantConfig | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1798`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1798) |
| Watches | maas/v1alpha1/MaasTenantConfig | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:2582`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L2582) |
| Watches | maas/v1alpha1/Tenant | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1801`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1801) |
| Watches | serving/v1alpha2/LLMInferenceService | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1810`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1810) |
| Watches | serving/v1alpha2/LLMInferenceService | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:760`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L760) |

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for models-as-a-service

    participant KubernetesAPI as Kubernetes API
    participant maas_api as maas-api
    participant maas_controller as maas-controller
    participant maas_discovery as maas-discovery
    participant payload_processing as payload-processing

    KubernetesAPI->>+maas_api: Watch Deployment (reconcile)
    KubernetesAPI->>+maas_api: Watch AITenant (reconcile)
    KubernetesAPI->>+maas_api: Watch ExternalModel (reconcile)
    KubernetesAPI->>+maas_api: Watch MaaSAuthPolicy (reconcile)
    KubernetesAPI->>+maas_api: Watch MaaSModelRef (reconcile)
    KubernetesAPI->>+maas_api: Watch MaaSSubscription (reconcile)
    KubernetesAPI->>+maas_api: Watch MaasTenantConfig (reconcile)
    KubernetesAPI-->>+maas_api: Watch Namespace (informer)
    KubernetesAPI-->>+maas_api: Watch Namespace (informer)
    KubernetesAPI-->>+maas_api: Watch HTTPRoute (informer)
    KubernetesAPI-->>+maas_api: Watch HTTPRoute (informer)
    KubernetesAPI-->>+maas_api: Watch HTTPRoute (informer)
    KubernetesAPI-->>+maas_api: Watch InferenceObjective (informer)
    KubernetesAPI-->>+maas_api: Watch AITenant (informer)
    KubernetesAPI-->>+maas_api: Watch AITenant (informer)
    KubernetesAPI-->>+maas_api: Watch AITenant (informer)
    KubernetesAPI-->>+maas_api: Watch MaaSAuthPolicy (informer)
    KubernetesAPI-->>+maas_api: Watch MaaSModelRef (informer)
    KubernetesAPI-->>+maas_api: Watch MaaSModelRef (informer)
    KubernetesAPI-->>+maas_api: Watch MaaSModelRef (informer)
    KubernetesAPI-->>+maas_api: Watch MaaSSubscription (informer)
    KubernetesAPI-->>+maas_api: Watch MaaSSubscription (informer)
    KubernetesAPI-->>+maas_api: Watch MaasTenantConfig (informer)
    KubernetesAPI-->>+maas_api: Watch MaasTenantConfig (informer)
    KubernetesAPI-->>+maas_api: Watch Tenant (informer)
    KubernetesAPI-->>+maas_api: Watch LLMInferenceService (informer)
    KubernetesAPI-->>+maas_api: Watch LLMInferenceService (informer)

    Note over maas_api: Exposed Services
    Note right of maas_api: maas-api:8080/TCP [http]
    Note right of maas_api: maas-api:0/TCP []
    Note right of maas_api: maas-api:8443/TCP [https]
    Note right of maas_api: maas-controller-webhook-service:443/TCP []
    Note right of maas_api: maas-discovery:8443/TCP [https]
    Note right of maas_api: payload-processing:9004/TCP []
```

### Webhooks

| Name | Type | Path | Failure Policy | Service | Overlays | Enable Condition | Sources |
|------|------|------|----------------|---------|----------|------------------|----------|
| vaitenant.kb.io | validating | /validate-maas-opendatahub-io-v1alpha1-aitenant | Fail | system/maas-controller-webhook-service |  |  | [`deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml) |
| vexternalmodel.kb.io | validating | /validate-maas-opendatahub-io-v1alpha1-externalmodel | Fail | system/maas-controller-webhook-service |  |  | [`deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml) |
| vmaasauthpolicy.kb.io | validating | /validate-maas-opendatahub-io-v1alpha1-maasauthpolicy | Fail | system/maas-controller-webhook-service |  |  | [`deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml) |
| vmaasmodelref.kb.io | validating | /validate-maas-opendatahub-io-v1alpha1-maasmodelref | Fail | system/maas-controller-webhook-service |  |  | [`deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml) |
| vmaassubscription.kb.io | validating | /validate-maas-opendatahub-io-v1alpha1-maassubscription | Fail | system/maas-controller-webhook-service |  |  | [`deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml) |

### HTTP Endpoints

| Method | Path | Source |
|--------|------|--------|
| OPTIONS | /*path | [`maas-api/cmd/main.go:171`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L171) |
| DELETE | /:id | [`maas-api/cmd/main.go:370`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L370) |
| GET | /:id | [`maas-api/cmd/main.go:369`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L369) |
| * | /api-keys | [`maas-api/cmd/main.go:365`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L365) |
| POST | /api-keys/cleanup | [`maas-api/cmd/main.go:395`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L395) |
| POST | /api-keys/search | [`maas-api/cmd/main.go:373`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L373) |
| POST | /api-keys/validate | [`maas-api/cmd/main.go:393`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L393) |
| POST | /bulk-revoke | [`maas-api/cmd/main.go:368`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L368) |
| GET | /config | [`maas-api/cmd/main.go:366`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L366) |
| GET | /health | [`maas-api/cmd/main.go:265`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L265) |
| GET | /health/database | [`maas-api/cmd/main.go:268`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L268) |
| GET | /healthz | [`maas-discovery/internal/handler/handler.go:84`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-discovery/internal/handler/handler.go#L84) |
| * | /internal/v1 | [`maas-api/cmd/main.go:392`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L392) |
| GET | /logs/loki/api/v1/label/:name/values | [`maas-api/internal/lokiproxy/handler.go:122`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/internal/lokiproxy/handler.go#L122) |
| GET | /logs/loki/api/v1/labels | [`maas-api/internal/lokiproxy/handler.go:121`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/internal/lokiproxy/handler.go#L121) |
| GET | /logs/loki/api/v1/query | [`maas-api/internal/lokiproxy/handler.go:119`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/internal/lokiproxy/handler.go#L119) |
| GET | /logs/loki/api/v1/query_range | [`maas-api/internal/lokiproxy/handler.go:120`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/internal/lokiproxy/handler.go#L120) |
| GET | /me | [`maas-api/cmd/main.go:349`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L349) |
| * | /metrics | [`maas-api/internal/metrics/server.go:87`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/internal/metrics/server.go#L87) |
| GET | /model/:model-id/subscriptions | [`maas-api/cmd/main.go:354`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L354) |
| GET | /models | [`maas-api/cmd/main.go:335`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L335) |
| GET | /readyz | [`maas-discovery/internal/handler/handler.go:85`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-discovery/internal/handler/handler.go#L85) |
| GET | /subscriptions | [`maas-api/cmd/main.go:353`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L353) |
| POST | /subscriptions/select | [`maas-api/cmd/main.go:398`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L398) |
| GET | /tenants | [`maas-api/cmd/main.go:384`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L384) |
| DELETE | /tenants/:tenant/api-keys | [`maas-api/cmd/main.go:396`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L396) |
| DELETE | /tenants/:tenant/subscriptions/:subscription/api-keys | [`maas-api/cmd/main.go:397`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L397) |
| * | /v1 | [`maas-api/cmd/main.go:277`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-api/cmd/main.go#L277) |
| GET | /v1/tenants | [`maas-discovery/internal/handler/handler.go:83`](https://github.com/red-hat-data-services/models-as-a-service/blob/c2537bbd12343de998a230c5dc3578de8db853d4/maas-discovery/internal/handler/handler.go#L83) |

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

