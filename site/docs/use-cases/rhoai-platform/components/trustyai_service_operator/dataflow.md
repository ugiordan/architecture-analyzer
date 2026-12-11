# trustyai-service-operator: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

| Type | GVK | Source |
|------|-----|--------|
| For | apis/v1alpha1/TrustyAI | [`trustyai-operator-module/pkg/trustyaimodule/reconciler.go:516`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/trustyai-operator-module/pkg/trustyaimodule/reconciler.go#L516) |
| For | batch/v1/Job | [`controllers/evalhub/evaluation_job_failure_reconciler.go:219`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evaluation_job_failure_reconciler.go#L219) |
| For | evalhub/v1/EvalHub | [`controllers/evalhub/evalhub_controller.go:423`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evalhub_controller.go#L423) |
| For | kueue/v1beta1/Workload | [`controllers/evalhub/evaluation_failed_kueue_workloads_reconciler.go:90`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evaluation_failed_kueue_workloads_reconciler.go#L90) |
| For | lmes/v1alpha1/LMEvalJob | [`controllers/lmes/lmevaljob_controller.go:351`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/lmes/lmevaljob_controller.go#L351) |
| For | nemo_guardrails/v1alpha1/NemoGuardrails | [`controllers/nemo_guardrails/nemoguardrail_controller.go:431`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/nemo_guardrails/nemoguardrail_controller.go#L431) |
| For | tas/v1/TrustyAIService | [`controllers/tas/trustyaiservice_controller.go:401`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/tas/trustyaiservice_controller.go#L401) |
| Owns | /v1/ConfigMap | [`controllers/evalhub/evalhub_controller.go:427`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evalhub_controller.go#L427) |
| Owns | /v1/Service | [`trustyai-operator-module/pkg/trustyaimodule/reconciler.go:518`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/trustyai-operator-module/pkg/trustyaimodule/reconciler.go#L518) |
| Owns | /v1/Service | [`controllers/evalhub/evalhub_controller.go:426`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evalhub_controller.go#L426) |
| Owns | /v1/ServiceAccount | [`trustyai-operator-module/pkg/trustyaimodule/reconciler.go:517`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/trustyai-operator-module/pkg/trustyaimodule/reconciler.go#L517) |
| Owns | apps/v1/Deployment | [`trustyai-operator-module/pkg/trustyaimodule/reconciler.go:519`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/trustyai-operator-module/pkg/trustyaimodule/reconciler.go#L519) |
| Owns | apps/v1/Deployment | [`controllers/evalhub/evalhub_controller.go:424`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evalhub_controller.go#L424) |
| Owns | apps/v1/Deployment | [`controllers/tas/trustyaiservice_controller.go:402`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/tas/trustyaiservice_controller.go#L402) |
| Owns | monitoring/v1/ServiceMonitor | [`controllers/evalhub/evalhub_controller.go:463`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evalhub_controller.go#L463) |
| Owns | networking.k8s.io/v1/NetworkPolicy | [`controllers/evalhub/evalhub_controller.go:425`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evalhub_controller.go#L425) |
| Owns | networking.k8s.io/v1/NetworkPolicy | [`trustyai-operator-module/pkg/trustyaimodule/reconciler.go:525`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/trustyai-operator-module/pkg/trustyaimodule/reconciler.go#L525) |
| Owns | networking.k8s.io/v1/NetworkPolicy | [`controllers/tas/trustyaiservice_controller.go:403`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/tas/trustyaiservice_controller.go#L403) |
| Owns | networking.k8s.io/v1/NetworkPolicy | [`controllers/lmes/lmevaljob_controller.go:357`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/lmes/lmevaljob_controller.go#L357) |
| Owns | rbac.authorization.k8s.io/v1/RoleBinding | [`trustyai-operator-module/pkg/trustyaimodule/reconciler.go:520`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/trustyai-operator-module/pkg/trustyaimodule/reconciler.go#L520) |
| Watches | /v1/ConfigMap | [`controllers/evalhub/evalhub_controller.go:439`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evalhub_controller.go#L439) |
| Watches | /v1/ConfigMap | [`controllers/evalhub/evalhub_controller.go:459`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evalhub_controller.go#L459) |
| Watches | /v1/Namespace | [`controllers/evalhub/evalhub_controller.go:438`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evalhub_controller.go#L438) |
| Watches | /v1/Pod | [`controllers/tas/trustyaiservice_controller.go:408`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/tas/trustyaiservice_controller.go#L408) |
| Watches | /v1/Pod | [`controllers/evalhub/evalhub_controller.go:432`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evalhub_controller.go#L432) |
| Watches | apps/v1/Deployment | [`controllers/evalhub/evalhub_controller.go:458`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evalhub_controller.go#L458) |
| Watches | nemo_guardrails/v1alpha1/NemoGuardrails | [`controllers/evalhub/evalhub_controller.go:457`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/evalhub/evalhub_controller.go#L457) |
| Watches | networking.k8s.io/v1/NetworkPolicy | [`controllers/nemo_guardrails/nemoguardrail_controller.go:437`](https://github.com/red-hat-data-services/trustyai-service-operator/blob/616ad0223c9d54e43d0ad20f49b71717cb8ba4cf/controllers/nemo_guardrails/nemoguardrail_controller.go#L437) |

### Programmatic Resource Operations

| Verb | Kind | Group | Condition |
|------|------|-------|----------|
| patch | NemoGuardrails | nemo_guardrails |  |
| create | Deployment | apps |  |
| update | Deployment | apps |  |
| create | ConfigMap |  |  |
| update | ConfigMap |  |  |
| update | EvalHub | evalhub |  |
| patch | Job | batch |  |
| create | Route | route |  |
| update | Route | route |  |
| create | Service |  |  |
| update | Service |  |  |
| create | ServiceMonitor | monitoring |  |
| update | LMEvalJob | lmes |  |
| patch | Pod |  |  |
| update | TrustyAIService | tas |  |

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for trustyai-service-operator

    participant KubernetesAPI as Kubernetes API
    participant trustyai_service_operator_controller_manager as trustyai-service-operator-controller-manager

    KubernetesAPI->>+trustyai_service_operator_controller_manager: Watch TrustyAI (reconcile)
    KubernetesAPI->>+trustyai_service_operator_controller_manager: Watch Job (reconcile)
    KubernetesAPI->>+trustyai_service_operator_controller_manager: Watch EvalHub (reconcile)
    KubernetesAPI->>+trustyai_service_operator_controller_manager: Watch Workload (reconcile)
    KubernetesAPI->>+trustyai_service_operator_controller_manager: Watch LMEvalJob (reconcile)
    KubernetesAPI->>+trustyai_service_operator_controller_manager: Watch NemoGuardrails (reconcile)
    KubernetesAPI->>+trustyai_service_operator_controller_manager: Watch TrustyAIService (reconcile)
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update ConfigMap
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update Service
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update Service
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update ServiceAccount
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update Deployment
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update Deployment
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update Deployment
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update ServiceMonitor
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update NetworkPolicy
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update NetworkPolicy
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update NetworkPolicy
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update NetworkPolicy
    trustyai_service_operator_controller_manager->>KubernetesAPI: Create/Update RoleBinding
    KubernetesAPI-->>+trustyai_service_operator_controller_manager: Watch ConfigMap (informer)
    KubernetesAPI-->>+trustyai_service_operator_controller_manager: Watch ConfigMap (informer)
    KubernetesAPI-->>+trustyai_service_operator_controller_manager: Watch Namespace (informer)
    KubernetesAPI-->>+trustyai_service_operator_controller_manager: Watch Pod (informer)
    KubernetesAPI-->>+trustyai_service_operator_controller_manager: Watch Pod (informer)
    KubernetesAPI-->>+trustyai_service_operator_controller_manager: Watch Deployment (informer)
    KubernetesAPI-->>+trustyai_service_operator_controller_manager: Watch NemoGuardrails (informer)
    KubernetesAPI-->>+trustyai_service_operator_controller_manager: Watch NetworkPolicy (informer)

    Note over trustyai_service_operator_controller_manager: Exposed Services
    Note right of trustyai_service_operator_controller_manager: trustyai-service-operator-controller-manager-metrics-service:8443/TCP [https]
    Note right of trustyai_service_operator_controller_manager: trustyai-service-operator-metrics-service:8443/TCP [https]
    Note right of trustyai_service_operator_controller_manager: trustyai-service-operator-webhook-service:443/TCP []

    Note over KubernetesAPI: Defined CRDs
    Note right of KubernetesAPI: EvalHub (trustyai.opendatahub.io/v1)
    Note right of KubernetesAPI: TrustyAIService (trustyai.opendatahub.io/v1)
    Note right of KubernetesAPI: EvalHub (trustyai.opendatahub.io/v1alpha1)
    Note right of KubernetesAPI: LMEvalJob (trustyai.opendatahub.io/v1alpha1)
    Note right of KubernetesAPI: TrustyAIService (trustyai.opendatahub.io/v1alpha1)
```

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

