# models-as-a-service: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

| Type | GVK | Source |
|------|-----|--------|
| For | /v1/ConfigMap | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:3046`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L3046) |
| For | apps/v1/Deployment | [`maas-controller/pkg/controller/maas/self_deployment_controller.go:1449`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/self_deployment_controller.go#L1449) |
| For | maas/v1alpha1/AITenant | [`maas-controller/pkg/controller/maas/aitenant_controller.go:372`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/aitenant_controller.go#L372) |
| For | maas/v1alpha1/ExternalModel | [`maas-controller/pkg/reconciler/externalmodel/reconciler.go:529`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/reconciler/externalmodel/reconciler.go#L529) |
| For | maas/v1alpha1/MaaSAuthPolicy | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:3061`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L3061) |
| For | maas/v1alpha1/MaaSModelRef | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:1541`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L1541) |
| For | maas/v1alpha1/MaaSSubscription | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1814`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1814) |
| For | maas/v1alpha1/MaasTenantConfig | [`maas-controller/pkg/controller/maas/tenant_controller.go:376`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/tenant_controller.go#L376) |
| Watches | /v1/ConfigMap | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:1673`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L1673) |
| Watches | /v1/ConfigMap | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:3082`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L3082) |
| Watches | /v1/Namespace | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1893`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1893) |
| Watches | /v1/Namespace | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:3135`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L3135) |
| Watches | /v1/Namespace | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:1618`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L1618) |
| Watches | apis/v1/Gateway | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:1553`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L1553) |
| Watches | apis/v1/HTTPRoute | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1827`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1827) |
| Watches | apis/v1/HTTPRoute | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:1548`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L1548) |
| Watches | apis/v1/HTTPRoute | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:3064`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L3064) |
| Watches | apix/v1alpha2/InferenceObjective | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1865`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1865) |
| Watches | maas/v1alpha1/AITenant | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:3078`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L3078) |
| Watches | maas/v1alpha1/AITenant | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1836`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1836) |
| Watches | maas/v1alpha1/AITenant | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:1674`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L1674) |
| Watches | maas/v1alpha1/AITenant | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:1679`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L1679) |
| Watches | maas/v1alpha1/MaaSAuthPolicy | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:1650`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L1650) |
| Watches | maas/v1alpha1/MaaSModelRef | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1831`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1831) |
| Watches | maas/v1alpha1/MaaSModelRef | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:3068`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L3068) |
| Watches | maas/v1alpha1/MaaSModelRef | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:1564`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L1564) |
| Watches | maas/v1alpha1/MaaSSubscription | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:3093`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L3093) |
| Watches | maas/v1alpha1/MaaSSubscription | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:1628`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L1628) |
| Watches | maas/v1alpha1/MaasTenantConfig | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1841`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1841) |
| Watches | maas/v1alpha1/MaasTenantConfig | [`maas-controller/pkg/controller/maas/maasauthpolicy_controller.go:3086`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasauthpolicy_controller.go#L3086) |
| Watches | maas/v1alpha1/Tenant | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1844`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1844) |
| Watches | serving/v1alpha2/LLMInferenceService | [`maas-controller/pkg/controller/maas/maassubscription_controller.go:1853`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maassubscription_controller.go#L1853) |
| Watches | serving/v1alpha2/LLMInferenceService | [`maas-controller/pkg/controller/maas/maasmodelref_controller.go:1600`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-controller/pkg/controller/maas/maasmodelref_controller.go#L1600) |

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

    KubernetesAPI->>+maas_api: Watch ConfigMap (reconcile)
    KubernetesAPI->>+maas_api: Watch Deployment (reconcile)
    KubernetesAPI->>+maas_api: Watch AITenant (reconcile)
    KubernetesAPI->>+maas_api: Watch ExternalModel (reconcile)
    KubernetesAPI->>+maas_api: Watch MaaSAuthPolicy (reconcile)
    KubernetesAPI->>+maas_api: Watch MaaSModelRef (reconcile)
    KubernetesAPI->>+maas_api: Watch MaaSSubscription (reconcile)
    KubernetesAPI->>+maas_api: Watch MaasTenantConfig (reconcile)
    KubernetesAPI-->>+maas_api: Watch ConfigMap (informer)
    KubernetesAPI-->>+maas_api: Watch ConfigMap (informer)
    KubernetesAPI-->>+maas_api: Watch Namespace (informer)
    KubernetesAPI-->>+maas_api: Watch Namespace (informer)
    KubernetesAPI-->>+maas_api: Watch Namespace (informer)
    KubernetesAPI-->>+maas_api: Watch Gateway (informer)
    KubernetesAPI-->>+maas_api: Watch HTTPRoute (informer)
    KubernetesAPI-->>+maas_api: Watch HTTPRoute (informer)
    KubernetesAPI-->>+maas_api: Watch HTTPRoute (informer)
    KubernetesAPI-->>+maas_api: Watch InferenceObjective (informer)
    KubernetesAPI-->>+maas_api: Watch AITenant (informer)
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
| vaitenant.kb.io | validating | /validate-maas-opendatahub-io-v1alpha1-aitenant | Fail | system/maas-controller-webhook-service |  |  | [`deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml) |
| vexternalmodel.kb.io | validating | /validate-maas-opendatahub-io-v1alpha1-externalmodel | Fail | system/maas-controller-webhook-service |  |  | [`deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml) |
| vmaasauthpolicy.kb.io | validating | /validate-maas-opendatahub-io-v1alpha1-maasauthpolicy | Fail | system/maas-controller-webhook-service |  |  | [`deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml) |
| vmaasmodelref.kb.io | validating | /validate-maas-opendatahub-io-v1alpha1-maasmodelref | Fail | system/maas-controller-webhook-service |  |  | [`deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml) |
| vmaassubscription.kb.io | validating | /validate-maas-opendatahub-io-v1alpha1-maassubscription | Fail | system/maas-controller-webhook-service |  |  | [`deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/deployment/base/maas-controller/webhook/validating_webhook_configuration.yaml) |

### HTTP Endpoints

| Method | Path | Source |
|--------|------|--------|
| OPTIONS | /*path | [`maas-api/cmd/main.go:171`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L171) |
| DELETE | /:id | [`maas-api/cmd/main.go:370`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L370) |
| GET | /:id | [`maas-api/cmd/main.go:369`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L369) |
| * | /api-keys | [`maas-api/cmd/main.go:365`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L365) |
| POST | /api-keys/cleanup | [`maas-api/cmd/main.go:395`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L395) |
| POST | /api-keys/search | [`maas-api/cmd/main.go:373`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L373) |
| POST | /api-keys/validate | [`maas-api/cmd/main.go:393`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L393) |
| POST | /bulk-revoke | [`maas-api/cmd/main.go:368`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L368) |
| GET | /config | [`maas-api/cmd/main.go:366`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L366) |
| GET | /health | [`maas-api/cmd/main.go:265`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L265) |
| GET | /health/database | [`maas-api/cmd/main.go:268`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L268) |
| GET | /healthz | [`maas-discovery/internal/handler/handler.go:84`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-discovery/internal/handler/handler.go#L84) |
| * | /internal/v1 | [`maas-api/cmd/main.go:392`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L392) |
| GET | /logs/loki/api/v1/label/:name/values | [`maas-api/internal/lokiproxy/handler.go:122`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/internal/lokiproxy/handler.go#L122) |
| GET | /logs/loki/api/v1/labels | [`maas-api/internal/lokiproxy/handler.go:121`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/internal/lokiproxy/handler.go#L121) |
| GET | /logs/loki/api/v1/query | [`maas-api/internal/lokiproxy/handler.go:119`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/internal/lokiproxy/handler.go#L119) |
| GET | /logs/loki/api/v1/query_range | [`maas-api/internal/lokiproxy/handler.go:120`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/internal/lokiproxy/handler.go#L120) |
| GET | /me | [`maas-api/cmd/main.go:349`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L349) |
| * | /metrics | [`maas-api/internal/metrics/server.go:87`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/internal/metrics/server.go#L87) |
| GET | /model/:model-id/subscriptions | [`maas-api/cmd/main.go:354`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L354) |
| GET | /models | [`maas-api/cmd/main.go:335`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L335) |
| GET | /readyz | [`maas-discovery/internal/handler/handler.go:85`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-discovery/internal/handler/handler.go#L85) |
| GET | /subscriptions | [`maas-api/cmd/main.go:353`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L353) |
| POST | /subscriptions/select | [`maas-api/cmd/main.go:398`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L398) |
| GET | /tenants | [`maas-api/cmd/main.go:384`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L384) |
| DELETE | /tenants/:tenant/api-keys | [`maas-api/cmd/main.go:396`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L396) |
| DELETE | /tenants/:tenant/subscriptions/:subscription/api-keys | [`maas-api/cmd/main.go:397`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L397) |
| * | /v1 | [`maas-api/cmd/main.go:277`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-api/cmd/main.go#L277) |
| GET | /v1/tenants | [`maas-discovery/internal/handler/handler.go:83`](https://github.com/opendatahub-io/models-as-a-service/blob/9d71793ef378331bd68260d426646bc6fd796b03/maas-discovery/internal/handler/handler.go#L83) |

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

