# rhods-operator: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

| Type | GVK | Source |
|------|-----|--------|
| Owns | /v1/ConfigMap | [`internal/controller/components/kueue/kueue_controller.go:63`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L63) |
| Owns | /v1/Secret | [`internal/controller/components/kueue/kueue_controller.go:64`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L64) |
| Owns | /v1/Service | [`internal/controller/components/kueue/kueue_controller.go:70`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L70) |
| Owns | /v1/ServiceAccount | [`internal/controller/components/kueue/kueue_controller.go:69`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L69) |
| Owns | admissionregistration.k8s.io/v1/MutatingWebhookConfiguration | [`internal/controller/components/kueue/kueue_controller.go:74`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L74) |
| Owns | admissionregistration.k8s.io/v1/ValidatingWebhookConfiguration | [`internal/controller/components/kueue/kueue_controller.go:75`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L75) |
| Owns | apps/v1/Deployment | [`internal/controller/components/kueue/kueue_controller.go:76`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L76) |
| Owns | monitoring/v1/PodMonitor | [`internal/controller/components/kueue/kueue_controller.go:72`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L72) |
| Owns | monitoring/v1/PrometheusRule | [`internal/controller/components/kueue/kueue_controller.go:73`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L73) |
| Owns | networking.k8s.io/v1/NetworkPolicy | [`internal/controller/components/kueue/kueue_controller.go:71`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L71) |
| Owns | rbac.authorization.k8s.io/v1/ClusterRole | [`internal/controller/services/auth/auth_controller.go:60`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/services/auth/auth_controller.go#L60) |
| Owns | rbac.authorization.k8s.io/v1/ClusterRole | [`internal/controller/components/kueue/kueue_controller.go:66`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L66) |
| Owns | rbac.authorization.k8s.io/v1/ClusterRoleBinding | [`internal/controller/components/kueue/kueue_controller.go:65`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L65) |
| Owns | rbac.authorization.k8s.io/v1/ClusterRoleBinding | [`internal/controller/services/auth/auth_controller.go:59`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/services/auth/auth_controller.go#L59) |
| Owns | rbac.authorization.k8s.io/v1/Role | [`internal/controller/components/kueue/kueue_controller.go:67`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L67) |
| Owns | rbac.authorization.k8s.io/v1/Role | [`internal/controller/services/auth/auth_controller.go:61`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/services/auth/auth_controller.go#L61) |
| Owns | rbac.authorization.k8s.io/v1/RoleBinding | [`internal/controller/services/auth/auth_controller.go:62`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/services/auth/auth_controller.go#L62) |
| Owns | rbac.authorization.k8s.io/v1/RoleBinding | [`internal/controller/components/kueue/kueue_controller.go:68`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L68) |
| Watches | /v1/Namespace | [`internal/controller/components/kueue/kueue_controller.go:150`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L150) |
| Watches | admissionregistration.k8s.io/v1/ValidatingWebhookConfiguration | [`internal/controller/platformmodules/platformmodule_controller.go:94`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/platformmodules/platformmodule_controller.go#L94) |
| Watches | apiextensions.k8s.io/v1/CustomResourceDefinition | [`internal/controller/platformmodules/platformmodule_controller.go:104`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/platformmodules/platformmodule_controller.go#L104) |
| Watches | rbac.authorization.k8s.io/v1/ClusterRole | [`internal/controller/components/kueue/kueue_controller.go:144`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L144) |
| Watches | services/v1alpha1/Auth | [`internal/controller/components/kueue/kueue_controller.go:161`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/controller/components/kueue/kueue_controller.go#L161) |

### Programmatic Resource Operations

| Verb | Kind | Group | Condition |
|------|------|-------|----------|
| update | DSCInitialization | dscinitialization |  |

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for rhods-operator

    participant KubernetesAPI as Kubernetes API
    participant aws_cloud_manager_operator as aws-cloud-manager-operator
    participant azure_cloud_manager_operator as azure-cloud-manager-operator
    participant controller_manager as controller-manager
    participant coreweave_cloud_manager_operator as coreweave-cloud-manager-operator
    participant rhods_operator as rhods-operator

    aws_cloud_manager_operator->>KubernetesAPI: Create/Update ConfigMap
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update Secret
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update Service
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update ServiceAccount
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update MutatingWebhookConfiguration
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update ValidatingWebhookConfiguration
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update Deployment
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update PodMonitor
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update PrometheusRule
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update NetworkPolicy
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update ClusterRole
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update ClusterRole
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update ClusterRoleBinding
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update ClusterRoleBinding
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update Role
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update Role
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update RoleBinding
    aws_cloud_manager_operator->>KubernetesAPI: Create/Update RoleBinding
    KubernetesAPI-->>+aws_cloud_manager_operator: Watch Namespace (informer)
    KubernetesAPI-->>+aws_cloud_manager_operator: Watch ValidatingWebhookConfiguration (informer)
    KubernetesAPI-->>+aws_cloud_manager_operator: Watch CustomResourceDefinition (informer)
    KubernetesAPI-->>+aws_cloud_manager_operator: Watch ClusterRole (informer)
    KubernetesAPI-->>+aws_cloud_manager_operator: Watch Auth (informer)

    Note over aws_cloud_manager_operator: Exposed Services
    Note right of aws_cloud_manager_operator: webhook-service:443/TCP []
    Note right of aws_cloud_manager_operator: webhook-service:443/TCP []
    Note right of aws_cloud_manager_operator: webhook-service:443/TCP []

    Note over KubernetesAPI: Defined CRDs
    Note right of KubernetesAPI: Kueue (components.platform.opendatahub.io/v1alpha1)
    Note right of KubernetesAPI: Platform (config.opendatahub.io/v1alpha2)
    Note right of KubernetesAPI: PlatformModule (config.opendatahub.io/v1alpha2)
    Note right of KubernetesAPI: DataScienceCluster (datasciencecluster.opendatahub.io/v3)
    Note right of KubernetesAPI: DSCInitialization (dscinitialization.opendatahub.io/v2)
    Note right of KubernetesAPI: HardwareProfile (infrastructure.opendatahub.io/v1)
    Note right of KubernetesAPI: Auth (services.platform.opendatahub.io/v1alpha1)
    Note right of KubernetesAPI: GatewayConfig (services.platform.opendatahub.io/v1alpha1)
```

### Webhooks

| Name | Type | Path | Failure Policy | Service | Overlays | Enable Condition | Sources |
|------|------|------|----------------|---------|----------|------------------|----------|
| conversion-unknown | conversion | /convert |  | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/crd/patches/webhook_in_config_platforms.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/crd/patches/webhook_in_config_platforms.yaml) |
| conversion-unknown | conversion | /convert |  | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/crd/patches/webhook_in_services_auths.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/crd/patches/webhook_in_services_auths.yaml) |
| conversion-unknown | conversion | /convert |  | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/crd/patches/webhook_in_dscinitialization_dscinitializations.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/crd/patches/webhook_in_dscinitialization_dscinitializations.yaml) |
| conversion-unknown | conversion | /convert |  | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/crd/patches/webhook_in_datasciencecluster_datascienceclusters.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/crd/patches/webhook_in_datasciencecluster_datascienceclusters.yaml) |
| dashboard-acceleratorprofile-validator.opendatahub.io | validating | /validate-dashboard-acceleratorprofile | Fail | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/webhook/manifests.yaml) |
| dashboard-hardwareprofile-validator.opendatahub.io | validating | /validate-dashboard-hardwareprofile | Fail | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/webhook/manifests.yaml) |
| datasciencecluster-v2-defaulter.opendatahub.io | mutating | /mutate-datasciencecluster-v2 | Fail | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/webhook/manifests.yaml), [`internal/webhook/datasciencecluster/v2/defaulting.go`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/webhook/datasciencecluster/v2/defaulting.go) |
| datasciencecluster-v2-validator.opendatahub.io | validating | /validate-datasciencecluster-v2 | Fail | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/webhook/manifests.yaml), [`internal/webhook/datasciencecluster/v2/validating.go`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/webhook/datasciencecluster/v2/validating.go) |
| datasciencecluster-v3-defaulter.opendatahub.io | mutating | /mutate-datasciencecluster-v3 | Fail | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/webhook/manifests.yaml), [`internal/webhook/datasciencecluster/v3/defaulting.go`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/webhook/datasciencecluster/v3/defaulting.go) |
| datasciencecluster-v3-validator.opendatahub.io | validating | /validate-datasciencecluster-v3 | Fail | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/webhook/manifests.yaml), [`internal/webhook/datasciencecluster/v3/validating.go`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/webhook/datasciencecluster/v3/validating.go) |
| dscinitialization-v1-validator.opendatahub.io | validating | /validate-dscinitialization-v1 | Fail | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/webhook/manifests.yaml), [`internal/webhook/dscinitialization/v1/validating.go`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/webhook/dscinitialization/v1/validating.go) |
| dscinitialization-v2-validator.opendatahub.io | validating | /validate-dscinitialization-v2 | Fail | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/webhook/manifests.yaml), [`internal/webhook/dscinitialization/v2/validating.go`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/webhook/dscinitialization/v2/validating.go) |
| gatewayconfig-validator.opendatahub.io | validating | /validate-gatewayconfig | Fail | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/webhook/manifests.yaml), [`internal/webhook/gateway/validating.go`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/webhook/gateway/validating.go) |
| podmonitor-injector.opendatahub.io | mutating | /mutate-prometheus-monitors | Fail | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/webhook/manifests.yaml), [`internal/webhook/monitoring/mutating.go`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/webhook/monitoring/mutating.go) |
| servicemonitor-injector.opendatahub.io | mutating | /mutate-prometheus-monitors | Fail | system/webhook-service |  | .ManagementState == operatorv1.Managed &amp;&amp; .ManagementState == "" | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/config/webhook/manifests.yaml), [`internal/webhook/monitoring/mutating.go`](https://github.com/red-hat-data-services/rhods-operator/blob/df53afb23d065f63b48ef407b31958b450844c46/internal/webhook/monitoring/mutating.go) |

#### datasciencecluster-v2-defaulter.opendatahub.io Behavior

| Field | Operation | Condition |
|-------|-----------|----------|
| namespace | set | dch.ManagementState == operatorv1.Managed &amp;&amp; dch.Namespace == "" |
| registriesNamespace | set | modelRegistry.ManagementState == operatorv1.Managed &amp;&amp; modelRegistry.RegistriesNamespace == "" |
| nim.managementState | set | kserve.ManagementState == operatorv1.Managed &amp;&amp; kserve.NIM.ManagementState == "" |

#### datasciencecluster-v3-defaulter.opendatahub.io Behavior

| Field | Operation | Condition |
|-------|-----------|----------|
| namespace | set | dch.ManagementState == operatorv1.Managed &amp;&amp; dch.Namespace == "" |
| instancesNamespace | set | aiHub.ManagementState == operatorv1.Managed &amp;&amp; aiHub.InstancesNamespace == "" |
| nim.managementState | set | kserve.ManagementState == operatorv1.Managed &amp;&amp; kserve.NIM.ManagementState == "" |

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

