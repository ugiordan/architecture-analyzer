# kuberay: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

| Type | GVK | Source |
|------|-----|--------|
| For | ray/v1/RayCluster | [`ray-operator/controllers/ray/podmonitor_controller.go:264`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/podmonitor_controller.go#L264) |
| For | ray/v1/RayCluster | [`ray-operator/controllers/ray/authentication_controller.go:1053`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/authentication_controller.go#L1053) |
| For | ray/v1/RayCluster | [`ray-operator/controllers/ray/raycluster_mtls_controller.go:505`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/raycluster_mtls_controller.go#L505) |
| For | ray/v1/RayCluster | [`ray-operator/controllers/ray/raycluster_controller.go:2063`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/raycluster_controller.go#L2063) |
| For | ray/v1/RayCluster | [`ray-operator/controllers/ray/collector_networkpolicy_controller.go:110`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/collector_networkpolicy_controller.go#L110) |
| For | ray/v1/RayCluster | [`ray-operator/controllers/ray/legacy_security_controller.go:64`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/legacy_security_controller.go#L64) |
| For | ray/v1/RayCluster | [`ray-operator/controllers/ray/networkpolicy_controller.go:783`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/networkpolicy_controller.go#L783) |
| For | ray/v1/RayCronJob | [`ray-operator/controllers/ray/raycronjob_controller.go:196`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/raycronjob_controller.go#L196) |
| For | ray/v1/RayJob | [`ray-operator/controllers/ray/rayjob_controller.go:915`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayjob_controller.go#L915) |
| For | ray/v1/RayService | [`ray-operator/controllers/ray/rayservice_controller.go:834`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayservice_controller.go#L834) |
| For | ray/v1alpha1/RayHistoryServer | [`ray-operator/controllers/ray/rayhistoryserver_controller.go:253`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayhistoryserver_controller.go#L253) |
| Owns | /v1/ConfigMap | [`ray-operator/controllers/ray/rayhistoryserver_controller.go:256`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayhistoryserver_controller.go#L256) |
| Owns | /v1/PersistentVolumeClaim | [`ray-operator/controllers/ray/raycluster_controller.go:2071`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/raycluster_controller.go#L2071) |
| Owns | /v1/Pod | [`ray-operator/controllers/ray/networkpolicy_controller.go:801`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/networkpolicy_controller.go#L801) |
| Owns | /v1/Pod | [`ray-operator/controllers/ray/raycluster_controller.go:2068`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/raycluster_controller.go#L2068) |
| Owns | /v1/Secret | [`ray-operator/controllers/ray/raycluster_controller.go:2070`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/raycluster_controller.go#L2070) |
| Owns | /v1/Service | [`ray-operator/controllers/ray/raycluster_controller.go:2069`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/raycluster_controller.go#L2069) |
| Owns | /v1/Service | [`ray-operator/controllers/ray/rayhistoryserver_controller.go:255`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayhistoryserver_controller.go#L255) |
| Owns | /v1/Service | [`ray-operator/controllers/ray/authentication_controller.go:1056`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/authentication_controller.go#L1056) |
| Owns | /v1/Service | [`ray-operator/controllers/ray/rayjob_controller.go:917`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayjob_controller.go#L917) |
| Owns | /v1/Service | [`ray-operator/controllers/ray/rayservice_controller.go:840`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayservice_controller.go#L840) |
| Owns | /v1/ServiceAccount | [`ray-operator/controllers/ray/rayhistoryserver_controller.go:257`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayhistoryserver_controller.go#L257) |
| Owns | /v1/ServiceAccount | [`ray-operator/controllers/ray/authentication_controller.go:1055`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/authentication_controller.go#L1055) |
| Owns | apps/v1/Deployment | [`ray-operator/controllers/ray/rayhistoryserver_controller.go:254`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayhistoryserver_controller.go#L254) |
| Owns | batch/v1/Job | [`ray-operator/controllers/ray/rayjob_controller.go:918`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayjob_controller.go#L918) |
| Owns | monitoring/v1/PodMonitor | [`ray-operator/controllers/ray/podmonitor_controller.go:265`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/podmonitor_controller.go#L265) |
| Owns | networking.k8s.io/v1/NetworkPolicy | [`ray-operator/controllers/ray/rayhistoryserver_controller.go:258`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayhistoryserver_controller.go#L258) |
| Owns | networking.k8s.io/v1/NetworkPolicy | [`ray-operator/controllers/ray/networkpolicy_controller.go:791`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/networkpolicy_controller.go#L791) |
| Owns | ray/v1/RayCluster | [`ray-operator/controllers/ray/rayjob_controller.go:916`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayjob_controller.go#L916) |
| Owns | ray/v1/RayCluster | [`ray-operator/controllers/ray/rayservice_controller.go:839`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayservice_controller.go#L839) |
| Owns | rbac.authorization.k8s.io/v1/ClusterRoleBinding | [`ray-operator/controllers/ray/rayhistoryserver_controller.go:259`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayhistoryserver_controller.go#L259) |
| Owns | route/v1/Route | [`ray-operator/controllers/ray/authentication_controller.go:1058`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/authentication_controller.go#L1058) |
| Watches | /v1/Secret | [`ray-operator/controllers/ray/rayhistoryserver_controller.go:260`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/rayhistoryserver_controller.go#L260) |
| Watches | ray/v1/RayJob | [`ray-operator/controllers/ray/networkpolicy_controller.go:796`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/networkpolicy_controller.go#L796) |
| Watches | ray/v1/RayJob | [`ray-operator/controllers/ray/podmonitor_controller.go:266`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/podmonitor_controller.go#L266) |

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for kuberay

    participant KubernetesAPI as Kubernetes API
    participant kuberay_operator as kuberay-operator

    KubernetesAPI->>+kuberay_operator: Watch RayCluster (reconcile)
    KubernetesAPI->>+kuberay_operator: Watch RayCluster (reconcile)
    KubernetesAPI->>+kuberay_operator: Watch RayCluster (reconcile)
    KubernetesAPI->>+kuberay_operator: Watch RayCluster (reconcile)
    KubernetesAPI->>+kuberay_operator: Watch RayCluster (reconcile)
    KubernetesAPI->>+kuberay_operator: Watch RayCluster (reconcile)
    KubernetesAPI->>+kuberay_operator: Watch RayCluster (reconcile)
    KubernetesAPI->>+kuberay_operator: Watch RayCronJob (reconcile)
    KubernetesAPI->>+kuberay_operator: Watch RayJob (reconcile)
    KubernetesAPI->>+kuberay_operator: Watch RayService (reconcile)
    KubernetesAPI->>+kuberay_operator: Watch RayHistoryServer (reconcile)
    kuberay_operator->>KubernetesAPI: Create/Update ConfigMap
    kuberay_operator->>KubernetesAPI: Create/Update PersistentVolumeClaim
    kuberay_operator->>KubernetesAPI: Create/Update Pod
    kuberay_operator->>KubernetesAPI: Create/Update Pod
    kuberay_operator->>KubernetesAPI: Create/Update Secret
    kuberay_operator->>KubernetesAPI: Create/Update Service
    kuberay_operator->>KubernetesAPI: Create/Update Service
    kuberay_operator->>KubernetesAPI: Create/Update Service
    kuberay_operator->>KubernetesAPI: Create/Update Service
    kuberay_operator->>KubernetesAPI: Create/Update Service
    kuberay_operator->>KubernetesAPI: Create/Update ServiceAccount
    kuberay_operator->>KubernetesAPI: Create/Update ServiceAccount
    kuberay_operator->>KubernetesAPI: Create/Update Deployment
    kuberay_operator->>KubernetesAPI: Create/Update Job
    kuberay_operator->>KubernetesAPI: Create/Update PodMonitor
    kuberay_operator->>KubernetesAPI: Create/Update NetworkPolicy
    kuberay_operator->>KubernetesAPI: Create/Update NetworkPolicy
    kuberay_operator->>KubernetesAPI: Create/Update RayCluster
    kuberay_operator->>KubernetesAPI: Create/Update RayCluster
    kuberay_operator->>KubernetesAPI: Create/Update ClusterRoleBinding
    kuberay_operator->>KubernetesAPI: Create/Update Route
    KubernetesAPI-->>+kuberay_operator: Watch Secret (informer)
    KubernetesAPI-->>+kuberay_operator: Watch RayJob (informer)
    KubernetesAPI-->>+kuberay_operator: Watch RayJob (informer)

    Note over kuberay_operator: Exposed Services
    Note right of kuberay_operator: kuberay-operator:8080/TCP [monitoring-port]
    Note right of kuberay_operator: webhook-service:443/TCP []
```

### Webhooks

| Name | Type | Path | Failure Policy | Service | Overlays | Enable Condition | Sources |
|------|------|------|----------------|---------|----------|------------------|----------|
| mraycluster.kb.io | mutating | /mutate-ray-io-v1-raycluster | Fail | $(namespace)/kuberay-webhook-service |  |  | [`ray-operator/config/openshift/webhook.yaml`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/config/openshift/webhook.yaml) |
| mraycluster.kb.io | mutating | /mutate-ray-io-v1-raycluster | fail |  |  |  | [`ray-operator/pkg/webhooks/v1/raycluster_mutating_webhook.go`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/pkg/webhooks/v1/raycluster_mutating_webhook.go), [`ray-operator/pkg/webhooks/v1/raycluster_mutating_webhook.go`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/pkg/webhooks/v1/raycluster_mutating_webhook.go) |
| vraycluster.kb.io | validating | /validate-ray-io-v1-raycluster | Fail | $(namespace)/kuberay-webhook-service |  |  | [`ray-operator/config/openshift/webhook.yaml`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/config/openshift/webhook.yaml) |
| vraycluster.kb.io | validating | /validate-ray-io-v1-raycluster | fail |  |  |  | [`ray-operator/pkg/webhooks/v1/raycluster_validating_webhook.go`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/pkg/webhooks/v1/raycluster_validating_webhook.go), [`ray-operator/pkg/webhooks/v1/raycluster_validating_webhook.go`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/pkg/webhooks/v1/raycluster_validating_webhook.go) |
| vrayjob.kb.io | validating | /validate-ray-io-v1-rayjob | fail |  |  |  | [`ray-operator/pkg/webhooks/v1/rayjob_webhook.go`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/pkg/webhooks/v1/rayjob_webhook.go), [`ray-operator/pkg/webhooks/v1/rayjob_webhook.go`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/pkg/webhooks/v1/rayjob_webhook.go) |
| vrayservice.kb.io | validating | /validate-ray-io-v1-rayservice | fail |  |  |  | [`ray-operator/pkg/webhooks/v1/rayservice_webhook.go`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/pkg/webhooks/v1/rayservice_webhook.go), [`ray-operator/pkg/webhooks/v1/rayservice_webhook.go`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/pkg/webhooks/v1/rayservice_webhook.go) |

### HTTP Endpoints

| Method | Path | Source |
|--------|------|--------|
| GET | / | [`historyserver/pkg/historyserver/router.go:112`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L112) |
| GET | / | [`historyserver/pkg/historyserver/router.go:74`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L74) |
| GET | / | [`historyserver/pkg/historyserver/router.go:65`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L65) |
| GET | /actors | [`historyserver/pkg/historyserver/router.go:298`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L298) |
| GET | /actors/{single_actor:*} | [`historyserver/pkg/historyserver/router.go:306`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L306) |
| * | /api/v1/namespaces/{namespace}/services/{service}/proxy | [`apiserversdk/proxy.go:64`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/apiserversdk/proxy.go#L64) |
| * | /api/v1/namespaces/{namespace}/services/{service}/proxy/ | [`apiserversdk/proxy.go:65`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/apiserversdk/proxy.go#L65) |
| * | /apis/ray.io/v1/ | [`apiserversdk/proxy.go:46`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/apiserversdk/proxy.go#L46) |
| GET | /cluster_status | [`historyserver/pkg/historyserver/router.go:121`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L121) |
| POST | /events | [`historyserver/pkg/collector/eventcollector/eventcollector.go:241`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/collector/eventcollector/eventcollector.go#L241) |
| GET | /grafana_health | [`historyserver/pkg/historyserver/router.go:124`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L124) |
| GET | /jobs/ | [`historyserver/pkg/historyserver/router.go:131`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L131) |
| GET | /jobs/{job_id} | [`historyserver/pkg/historyserver/router.go:135`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L135) |
| * | /livez | [`historyserver/pkg/historyserver/router.go:271`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L271) |
| GET | /prometheus_health | [`historyserver/pkg/historyserver/router.go:127`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L127) |
| * | /readz | [`historyserver/pkg/historyserver/router.go:265`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L265) |
| * | /select_cluster | [`historyserver/pkg/historyserver/router.go:289`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L289) |
| GET | /v0/cluster_metadata | [`historyserver/pkg/historyserver/router.go:140`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L140) |
| GET | /v0/logs | [`historyserver/pkg/historyserver/router.go:144`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L144) |
| GET | /v0/logs/{media_type} | [`historyserver/pkg/historyserver/router.go:150`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L150) |
| GET | /v0/tasks | [`historyserver/pkg/historyserver/router.go:173`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L173) |
| GET | /v0/tasks/summarize | [`historyserver/pkg/historyserver/router.go:184`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L184) |
| GET | /v0/tasks/timeline | [`historyserver/pkg/historyserver/router.go:192`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L192) |
| GET | /{namespace}/{kind}/{name} | [`historyserver/pkg/historyserver/router.go:379`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L379) |
| GET | /{namespace}/{kind}/{name}/{session} | [`historyserver/pkg/historyserver/router.go:391`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L391) |
| GET | /{node_id} | [`historyserver/pkg/historyserver/router.go:101`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L101) |
| GET | /{subpath:*} | [`historyserver/pkg/historyserver/router.go:201`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/historyserver/pkg/historyserver/router.go#L201) |
| * | GET /apis/events.k8s.io/v1/namespaces/{namespace}/events | [`apiserversdk/proxy.go:47`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/apiserversdk/proxy.go#L47) |
| * | POST /apis/ray.io/v1/namespaces/{namespace}/rayclusters | [`apiserversdk/proxy.go:53`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/apiserversdk/proxy.go#L53) |
| * | POST /apis/ray.io/v1/namespaces/{namespace}/rayjobs | [`apiserversdk/proxy.go:55`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/apiserversdk/proxy.go#L55) |
| * | POST /apis/ray.io/v1/namespaces/{namespace}/rayservices | [`apiserversdk/proxy.go:57`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/apiserversdk/proxy.go#L57) |
| * | PUT /apis/ray.io/v1/namespaces/{namespace}/rayclusters/{name} | [`apiserversdk/proxy.go:54`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/apiserversdk/proxy.go#L54) |
| * | PUT /apis/ray.io/v1/namespaces/{namespace}/rayjobs/{name} | [`apiserversdk/proxy.go:56`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/apiserversdk/proxy.go#L56) |
| * | PUT /apis/ray.io/v1/namespaces/{namespace}/rayservices/{name} | [`apiserversdk/proxy.go:58`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/apiserversdk/proxy.go#L58) |
| * | gateway.networking.k8s.io | [`ray-operator/controllers/ray/authentication_controller.go:454`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/controllers/ray/authentication_controller.go#L454) |

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

### Helm

**Chart:** kuberay-apiserver v1.7.1

