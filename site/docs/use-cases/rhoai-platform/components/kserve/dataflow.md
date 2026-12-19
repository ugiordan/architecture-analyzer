# kserve: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

| Type | GVK | Source |
|------|-----|--------|
| For | /v1/ConfigMap | [`pkg/controller/v1alpha1/localmodel/distro/ca_bundle_reconciler.go:61`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/distro/ca_bundle_reconciler.go#L61) |
| For | apis/v1alpha1/Kserve | [`kserve-module/pkg/kservemodule/setup.go:196`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L196) |
| For | serving/v1alpha1/InferenceGraph | [`pkg/controller/v1alpha1/inferencegraph/controller.go:385`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/inferencegraph/controller.go#L385) |
| For | serving/v1alpha1/KernelCacheNodeGroup | [`pkg/controller/v1alpha1/kernelcache/reconcilers/node_reconciler.go:160`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/kernelcache/reconcilers/node_reconciler.go#L160) |
| For | serving/v1alpha1/LocalModelCache | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go:323`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go#L323) |
| For | serving/v1alpha1/LocalModelNamespaceCache | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go:426`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go#L426) |
| For | serving/v1alpha1/LocalModelNode | [`pkg/controller/v1alpha1/localmodelnode/controller.go:647`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodelnode/controller.go#L647) |
| For | serving/v1alpha1/TrainedModel | [`pkg/controller/v1alpha1/trainedmodel/controller.go:306`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/trainedmodel/controller.go#L306) |
| For | serving/v1alpha2/LLMInferenceService | [`pkg/controller/v1alpha2/llmisvc/controller.go:512`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L512) |
| For | serving/v1alpha2/LLMInferenceServiceConfig | [`pkg/controller/v1alpha2/llmisvc/llmisvcconfig_controller.go:241`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/llmisvcconfig_controller.go#L241) |
| For | serving/v1beta1/InferenceService | [`pkg/controller/v1alpha1/kernelcache/reconcilers/capture_reconciler.go:307`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/kernelcache/reconcilers/capture_reconciler.go#L307) |
| For | serving/v1beta1/InferenceService | [`pkg/controller/v1beta1/inferenceservice/controller.go:694`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1beta1/inferenceservice/controller.go#L694) |
| For | serving/v1beta1/InferenceService | [`pkg/controller/v1alpha1/kernelcache/reconcilers/capture_controller.go:562`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/kernelcache/reconcilers/capture_controller.go#L562) |
| Owns | /v1/ConfigMap | [`kserve-module/pkg/kservemodule/setup.go:197`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L197) |
| Owns | /v1/PersistentVolume | [`kserve-module/pkg/kservemodule/setup.go:201`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L201) |
| Owns | /v1/PersistentVolume | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go:324`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go#L324) |
| Owns | /v1/PersistentVolumeClaim | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go:325`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go#L325) |
| Owns | /v1/PersistentVolumeClaim | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go:427`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go#L427) |
| Owns | /v1/PersistentVolumeClaim | [`kserve-module/pkg/kservemodule/setup.go:202`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L202) |
| Owns | /v1/Secret | [`kserve-module/pkg/kservemodule/setup.go:198`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L198) |
| Owns | /v1/Secret | [`pkg/controller/v1alpha2/llmisvc/controller.go:520`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L520) |
| Owns | /v1/Service | [`kserve-module/pkg/kservemodule/setup.go:199`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L199) |
| Owns | /v1/Service | [`pkg/controller/v1alpha1/inferencegraph/controller.go:387`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/inferencegraph/controller.go#L387) |
| Owns | /v1/Service | [`pkg/controller/v1beta1/inferenceservice/controller.go:696`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1beta1/inferenceservice/controller.go#L696) |
| Owns | /v1/Service | [`pkg/controller/v1alpha2/llmisvc/controller.go:521`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L521) |
| Owns | /v1/ServiceAccount | [`kserve-module/pkg/kservemodule/setup.go:200`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L200) |
| Owns | admissionregistration.k8s.io/v1/MutatingWebhookConfiguration | [`kserve-module/pkg/kservemodule/setup.go:210`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L210) |
| Owns | admissionregistration.k8s.io/v1/ValidatingWebhookConfiguration | [`kserve-module/pkg/kservemodule/setup.go:211`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L211) |
| Owns | api/v1/InferencePool | [`pkg/controller/v1alpha2/llmisvc/controller.go:554`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L554) |
| Owns | apis/v1/HTTPRoute | [`pkg/controller/v1beta1/inferenceservice/controller.go:740`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1beta1/inferenceservice/controller.go#L740) |
| Owns | apis/v1/HTTPRoute | [`pkg/controller/v1alpha2/llmisvc/controller.go:546`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L546) |
| Owns | apis/v1beta1/OpenTelemetryCollector | [`pkg/controller/v1beta1/inferenceservice/controller.go:722`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1beta1/inferenceservice/controller.go#L722) |
| Owns | apps/v1/DaemonSet | [`kserve-module/pkg/kservemodule/setup.go:204`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L204) |
| Owns | apps/v1/Deployment | [`pkg/controller/v1beta1/inferenceservice/controller.go:695`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1beta1/inferenceservice/controller.go#L695) |
| Owns | apps/v1/Deployment | [`kserve-module/pkg/kservemodule/setup.go:203`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L203) |
| Owns | apps/v1/Deployment | [`pkg/controller/v1alpha2/llmisvc/controller.go:516`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L516) |
| Owns | apps/v1/Deployment | [`pkg/controller/v1alpha1/inferencegraph/controller.go:386`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/inferencegraph/controller.go#L386) |
| Owns | autoscaling/v2/HorizontalPodAutoscaler | [`pkg/controller/v1alpha2/llmisvc/controller.go:522`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L522) |
| Owns | batch/v1/Job | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go:429`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go#L429) |
| Owns | batch/v1/Job | [`pkg/controller/v1alpha1/localmodelnode/controller.go:648`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodelnode/controller.go#L648) |
| Owns | disaggregatedset/v1/DisaggregatedSet | [`pkg/controller/v1alpha2/llmisvc/controller.go:573`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L573) |
| Owns | gie/v1alpha2pool/InferencePool | [`pkg/controller/v1alpha2/llmisvc/controller.go:559`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L559) |
| Owns | keda/v1alpha1/ScaledObject | [`pkg/controller/v1alpha2/llmisvc/controller.go:564`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L564) |
| Owns | keda/v1alpha1/ScaledObject | [`pkg/controller/v1beta1/inferenceservice/controller.go:705`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1beta1/inferenceservice/controller.go#L705) |
| Owns | leaderworkerset/v1/LeaderWorkerSet | [`pkg/controller/v1alpha2/llmisvc/controller.go:568`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L568) |
| Owns | networking.k8s.io/v1/Ingress | [`pkg/controller/v1beta1/inferenceservice/controller.go:746`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1beta1/inferenceservice/controller.go#L746) |
| Owns | networking.k8s.io/v1/Ingress | [`pkg/controller/v1alpha2/llmisvc/controller.go:515`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L515) |
| Owns | networking.k8s.io/v1/NetworkPolicy | [`kserve-module/pkg/kservemodule/setup.go:205`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L205) |
| Owns | networking/v1beta1/VirtualService | [`pkg/controller/v1beta1/inferenceservice/controller.go:728`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1beta1/inferenceservice/controller.go#L728) |
| Owns | rbac.authorization.k8s.io/v1/ClusterRole | [`kserve-module/pkg/kservemodule/setup.go:208`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L208) |
| Owns | rbac.authorization.k8s.io/v1/ClusterRoleBinding | [`kserve-module/pkg/kservemodule/setup.go:209`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L209) |
| Owns | rbac.authorization.k8s.io/v1/Role | [`kserve-module/pkg/kservemodule/setup.go:206`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L206) |
| Owns | rbac.authorization.k8s.io/v1/RoleBinding | [`kserve-module/pkg/kservemodule/setup.go:207`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L207) |
| Owns | resource/v1/ResourceClaimTemplate | [`pkg/controller/v1alpha2/llmisvc/controller.go:584`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L584) |
| Owns | security/v1/SecurityContextConstraints | [`kserve-module/pkg/kservemodule/setup.go:257`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L257) |
| Owns | serving/v1/Service | [`pkg/controller/v1alpha1/inferencegraph/controller.go:394`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/inferencegraph/controller.go#L394) |
| Owns | serving/v1/Service | [`pkg/controller/v1beta1/inferenceservice/controller.go:699`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1beta1/inferenceservice/controller.go#L699) |
| Watches | /v1/ConfigMap | [`pkg/controller/v1alpha2/llmisvc/controller.go:523`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L523) |
| Watches | /v1/ConfigMap | [`pkg/controller/v1alpha1/kernelcache/reconcilers/node_reconciler.go:162`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/kernelcache/reconcilers/node_reconciler.go#L162) |
| Watches | /v1/ConfigMap | [`pkg/controller/v1alpha1/kernelcache/reconcilers/capture_controller.go:563`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/kernelcache/reconcilers/capture_controller.go#L563) |
| Watches | /v1/ConfigMap | [`pkg/controller/v1alpha2/llmisvc/controller.go:524`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L524) |
| Watches | /v1/Node | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go:468`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go#L468) |
| Watches | /v1/Node | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go:361`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go#L361) |
| Watches | /v1/Node | [`kserve-module/pkg/kservemodule/setup.go:227`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L227) |
| Watches | /v1/Node | [`pkg/controller/v1alpha1/kernelcache/reconcilers/node_reconciler.go:161`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/kernelcache/reconcilers/node_reconciler.go#L161) |
| Watches | /v1/PersistentVolumeClaim | [`pkg/controller/v1alpha2/llmisvc/controller.go:519`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L519) |
| Watches | /v1/Pod | [`pkg/controller/v1alpha1/kernelcache/reconcilers/capture_controller.go:574`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/kernelcache/reconcilers/capture_controller.go#L574) |
| Watches | /v1/Pod | [`pkg/controller/v1alpha2/llmisvc/controller.go:525`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L525) |
| Watches | /v1/Pod | [`pkg/controller/v1alpha2/llmisvc/controller.go:531`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L531) |
| Watches | /v1/Pod | [`pkg/controller/v1beta1/inferenceservice/controller.go:750`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1beta1/inferenceservice/controller.go#L750) |
| Watches | /v1/Pod | [`pkg/controller/v1alpha1/kernelcache/reconcilers/capture_reconciler.go:309`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/kernelcache/reconcilers/capture_reconciler.go#L309) |
| Watches | /v1/ServiceAccount | [`pkg/controller/v1alpha2/llmisvc/controller.go:518`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L518) |
| Watches | /v1/ServiceAccount | [`pkg/controller/v1alpha2/llmisvc/controller.go:528`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L528) |
| Watches | api/v1/InferencePool | [`pkg/controller/v1alpha2/llmisvc/controller.go:555`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L555) |
| Watches | apis/v1/Gateway | [`pkg/controller/v1alpha2/llmisvc/controller.go:550`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L550) |
| Watches | apis/v1/HTTPRoute | [`pkg/controller/v1alpha2/llmisvc/controller.go:547`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L547) |
| Watches | apps/v1/Deployment | [`pkg/controller/v1alpha2/llmisvc/controller.go:517`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L517) |
| Watches | disaggregatedset/v1/DisaggregatedSetRoleScaler | [`pkg/controller/v1alpha2/llmisvc/controller.go:578`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L578) |
| Watches | gie/v1alpha2pool/InferencePool | [`pkg/controller/v1alpha2/llmisvc/controller.go:560`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L560) |
| Watches | node/v1/RuntimeClass | [`kserve-module/pkg/kservemodule/setup.go:234`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/pkg/kservemodule/setup.go#L234) |
| Watches | rbac.authorization.k8s.io/v1/RoleBinding | [`pkg/controller/v1alpha1/kernelcache/reconcilers/capture_controller.go:564`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/kernelcache/reconcilers/capture_controller.go#L564) |
| Watches | serving/v1alpha1/ClusterServingRuntime | [`pkg/controller/v1beta1/inferenceservice/controller.go:757`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1beta1/inferenceservice/controller.go#L757) |
| Watches | serving/v1alpha1/ClusterServingRuntime | [`pkg/controller/v1alpha2/llmisvc/controller.go:594`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L594) |
| Watches | serving/v1alpha1/KernelCacheCapture | [`pkg/controller/v1alpha1/kernelcache/reconcilers/capture_reconciler.go:308`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/kernelcache/reconcilers/capture_reconciler.go#L308) |
| Watches | serving/v1alpha1/LocalModelNamespaceCache | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go:467`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go#L467) |
| Watches | serving/v1alpha1/LocalModelNode | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go:363`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go#L363) |
| Watches | serving/v1alpha1/LocalModelNode | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go:469`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go#L469) |
| Watches | serving/v1alpha1/ServingRuntime | [`pkg/controller/v1alpha2/llmisvc/controller.go:599`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L599) |
| Watches | serving/v1alpha1/ServingRuntime | [`pkg/controller/v1beta1/inferenceservice/controller.go:749`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1beta1/inferenceservice/controller.go#L749) |
| Watches | serving/v1alpha2/LLMInferenceService | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go:453`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go#L453) |
| Watches | serving/v1alpha2/LLMInferenceService | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go:349`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go#L349) |
| Watches | serving/v1alpha2/LLMInferenceService | [`pkg/controller/v1alpha2/llmisvc/llmisvcconfig_controller.go:242`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/llmisvcconfig_controller.go#L242) |
| Watches | serving/v1alpha2/LLMInferenceService | [`pkg/controller/v1alpha1/kernelcache/reconcilers/capture_controller.go:582`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/kernelcache/reconcilers/capture_controller.go#L582) |
| Watches | serving/v1alpha2/LLMInferenceService | [`pkg/controller/v1alpha2/llmisvc/controller.go:513`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L513) |
| Watches | serving/v1alpha2/LLMInferenceServiceConfig | [`pkg/controller/v1alpha2/llmisvc/controller.go:514`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/controller.go#L514) |
| Watches | serving/v1beta1/InferenceService | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go:451`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelnamespacecache_reconciler.go#L451) |
| Watches | serving/v1beta1/InferenceService | [`pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go:347`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha1/localmodel/reconcilers/localmodelcache_reconciler.go#L347) |

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for kserve

    participant KubernetesAPI as Kubernetes API
    participant kserve_controller_manager as kserve-controller-manager
    participant kserve_localmodel_controller_manager as kserve-localmodel-controller-manager
    participant kserve_module_controller_manager as kserve-module-controller-manager
    participant llmisvc_controller_manager as llmisvc-controller-manager
    participant modelexpress_operator as modelexpress-operator
    participant odh_model_controller as odh-model-controller

    KubernetesAPI->>+kserve_controller_manager: Watch ConfigMap (reconcile)
    KubernetesAPI->>+kserve_controller_manager: Watch Kserve (reconcile)
    KubernetesAPI->>+kserve_controller_manager: Watch InferenceGraph (reconcile)
    KubernetesAPI->>+kserve_controller_manager: Watch KernelCacheNodeGroup (reconcile)
    KubernetesAPI->>+kserve_controller_manager: Watch LocalModelCache (reconcile)
    KubernetesAPI->>+kserve_controller_manager: Watch LocalModelNamespaceCache (reconcile)
    KubernetesAPI->>+kserve_controller_manager: Watch LocalModelNode (reconcile)
    KubernetesAPI->>+kserve_controller_manager: Watch TrainedModel (reconcile)
    KubernetesAPI->>+kserve_controller_manager: Watch LLMInferenceService (reconcile)
    KubernetesAPI->>+kserve_controller_manager: Watch LLMInferenceServiceConfig (reconcile)
    KubernetesAPI->>+kserve_controller_manager: Watch InferenceService (reconcile)
    KubernetesAPI->>+kserve_controller_manager: Watch InferenceService (reconcile)
    KubernetesAPI->>+kserve_controller_manager: Watch InferenceService (reconcile)
    kserve_controller_manager->>KubernetesAPI: Create/Update ConfigMap
    kserve_controller_manager->>KubernetesAPI: Create/Update PersistentVolume
    kserve_controller_manager->>KubernetesAPI: Create/Update PersistentVolume
    kserve_controller_manager->>KubernetesAPI: Create/Update PersistentVolumeClaim
    kserve_controller_manager->>KubernetesAPI: Create/Update PersistentVolumeClaim
    kserve_controller_manager->>KubernetesAPI: Create/Update PersistentVolumeClaim
    kserve_controller_manager->>KubernetesAPI: Create/Update Secret
    kserve_controller_manager->>KubernetesAPI: Create/Update Secret
    kserve_controller_manager->>KubernetesAPI: Create/Update Service
    kserve_controller_manager->>KubernetesAPI: Create/Update Service
    kserve_controller_manager->>KubernetesAPI: Create/Update Service
    kserve_controller_manager->>KubernetesAPI: Create/Update Service
    kserve_controller_manager->>KubernetesAPI: Create/Update ServiceAccount
    kserve_controller_manager->>KubernetesAPI: Create/Update MutatingWebhookConfiguration
    kserve_controller_manager->>KubernetesAPI: Create/Update ValidatingWebhookConfiguration
    kserve_controller_manager->>KubernetesAPI: Create/Update InferencePool
    kserve_controller_manager->>KubernetesAPI: Create/Update HTTPRoute
    kserve_controller_manager->>KubernetesAPI: Create/Update HTTPRoute
    kserve_controller_manager->>KubernetesAPI: Create/Update OpenTelemetryCollector
    kserve_controller_manager->>KubernetesAPI: Create/Update DaemonSet
    kserve_controller_manager->>KubernetesAPI: Create/Update Deployment
    kserve_controller_manager->>KubernetesAPI: Create/Update Deployment
    kserve_controller_manager->>KubernetesAPI: Create/Update Deployment
    kserve_controller_manager->>KubernetesAPI: Create/Update Deployment
    kserve_controller_manager->>KubernetesAPI: Create/Update HorizontalPodAutoscaler
    kserve_controller_manager->>KubernetesAPI: Create/Update Job
    kserve_controller_manager->>KubernetesAPI: Create/Update Job
    kserve_controller_manager->>KubernetesAPI: Create/Update DisaggregatedSet
    kserve_controller_manager->>KubernetesAPI: Create/Update InferencePool
    kserve_controller_manager->>KubernetesAPI: Create/Update ScaledObject
    kserve_controller_manager->>KubernetesAPI: Create/Update ScaledObject
    kserve_controller_manager->>KubernetesAPI: Create/Update LeaderWorkerSet
    kserve_controller_manager->>KubernetesAPI: Create/Update Ingress
    kserve_controller_manager->>KubernetesAPI: Create/Update Ingress
    kserve_controller_manager->>KubernetesAPI: Create/Update NetworkPolicy
    kserve_controller_manager->>KubernetesAPI: Create/Update VirtualService
    kserve_controller_manager->>KubernetesAPI: Create/Update ClusterRole
    kserve_controller_manager->>KubernetesAPI: Create/Update ClusterRoleBinding
    kserve_controller_manager->>KubernetesAPI: Create/Update Role
    kserve_controller_manager->>KubernetesAPI: Create/Update RoleBinding
    kserve_controller_manager->>KubernetesAPI: Create/Update ResourceClaimTemplate
    kserve_controller_manager->>KubernetesAPI: Create/Update SecurityContextConstraints
    kserve_controller_manager->>KubernetesAPI: Create/Update Service
    kserve_controller_manager->>KubernetesAPI: Create/Update Service
    KubernetesAPI-->>+kserve_controller_manager: Watch ConfigMap (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch ConfigMap (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch ConfigMap (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch ConfigMap (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch Node (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch Node (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch Node (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch Node (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch PersistentVolumeClaim (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch Pod (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch Pod (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch Pod (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch Pod (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch Pod (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch ServiceAccount (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch ServiceAccount (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch InferencePool (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch Gateway (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch HTTPRoute (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch Deployment (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch DisaggregatedSetRoleScaler (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch InferencePool (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch RuntimeClass (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch RoleBinding (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch ClusterServingRuntime (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch ClusterServingRuntime (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch KernelCacheCapture (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch LocalModelNamespaceCache (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch LocalModelNode (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch LocalModelNode (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch ServingRuntime (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch ServingRuntime (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch LLMInferenceService (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch LLMInferenceService (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch LLMInferenceService (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch LLMInferenceService (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch LLMInferenceService (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch LLMInferenceServiceConfig (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch InferenceService (informer)
    KubernetesAPI-->>+kserve_controller_manager: Watch InferenceService (informer)

    Note over kserve_controller_manager: Exposed Services
    Note right of kserve_controller_manager: kserve-controller-manager-metrics-service:8443/TCP [https]
    Note right of kserve_controller_manager: kserve-controller-manager-service:8443/TCP []
    Note right of kserve_controller_manager: kserve-webhook-server-service:443/TCP []
    Note right of kserve_controller_manager: llmisvc-controller-manager-service:8443/TCP [https]
    Note right of kserve_controller_manager: llmisvc-webhook-server-service:443/TCP [https]
    Note right of kserve_controller_manager: localmodel-webhook-server-service:443/TCP []
    Note right of kserve_controller_manager: model-serving-api:443/TCP [https]
    Note right of kserve_controller_manager: model-serving-api:8080/TCP [metrics]
    Note right of kserve_controller_manager: modelexpress-operator-metrics:8080/TCP [http-metrics]
    Note right of kserve_controller_manager: modelexpress-operator-metrics:8443/TCP [https-metrics]
    Note right of kserve_controller_manager: odh-model-controller-webhook-service:443/TCP []

    Note over KubernetesAPI: Defined CRDs
    Note right of KubernetesAPI: ClusterServingRuntime (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: ClusterStorageContainer (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: InferenceGraph (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: KernelCache (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: KernelCacheCapture (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: KernelCacheNode (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: KernelCacheNodeGroup (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: LocalModelCache (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: LocalModelNamespaceCache (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: LocalModelNode (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: LocalModelNodeGroup (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: ServingRuntime (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: TrainedModel (serving.kserve.io/v1alpha1)
    Note right of KubernetesAPI: LLMInferenceService (serving.kserve.io/v1alpha2)
    Note right of KubernetesAPI: LLMInferenceServiceConfig (serving.kserve.io/v1alpha2)
    Note right of KubernetesAPI: InferenceService (serving.kserve.io/v1beta1)
```

### Webhooks

| Name | Type | Path | Failure Policy | Service | Overlays | Enable Condition | Sources |
|------|------|------|----------------|---------|----------|------------------|----------|
| clusterservingruntime.kserve-webhook-server.validator | validating | /validate-serving-kserve-io-v1alpha1-clusterservingruntime | Fail | opendatahub/kserve-webhook-server-service | config/overlays/odh |  | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/config/webhook/manifests.yaml), [`kustomize:config/overlays/odh (clusterservingruntime.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28clusterservingruntime.serving.kserve.io%29) |
| conversion-unknown | conversion | /convert |  | kserve/llmisvc-webhook-server-service |  |  | [`config/crd/minimal/llmisvc/llmisvcconfig_conversion_webhook_patch.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/config/crd/minimal/llmisvc/llmisvcconfig_conversion_webhook_patch.yaml) |
| conversion-unknown | conversion | /convert |  | kserve/llmisvc-webhook-server-service |  |  | [`config/crd/minimal/llmisvc/llmisvc_conversion_webhook_patch.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/config/crd/minimal/llmisvc/llmisvc_conversion_webhook_patch.yaml) |
| conversion-unknown | conversion | /convert |  | kserve/llmisvc-webhook-server-service |  |  | [`config/crd/full/llmisvc/llmisvcconfig_conversion_webhook_patch.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/config/crd/full/llmisvc/llmisvcconfig_conversion_webhook_patch.yaml) |
| conversion-unknown | conversion | /convert |  | kserve/llmisvc-webhook-server-service |  |  | [`config/crd/full/llmisvc/llmisvc_conversion_webhook_patch.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/config/crd/full/llmisvc/llmisvc_conversion_webhook_patch.yaml) |
| inferencegraph.kserve-webhook-server.validator | validating | /validate-serving-kserve-io-v1alpha1-inferencegraph | Fail | opendatahub/kserve-webhook-server-service | config/overlays/odh |  | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/config/webhook/manifests.yaml), [`kustomize:config/overlays/odh (inferencegraph.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28inferencegraph.serving.kserve.io%29) |
| inferenceservice.kserve-webhook-server.defaulter | mutating | /mutate-serving-kserve-io-v1beta1-inferenceservice | Fail | opendatahub/kserve-webhook-server-service | config/overlays/odh |  | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/config/webhook/manifests.yaml), [`kustomize:config/overlays/odh (inferenceservice.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28inferenceservice.serving.kserve.io%29) |
| inferenceservice.kserve-webhook-server.pod-mutator | mutating | /mutate-pods | Fail | opendatahub/kserve-webhook-server-service | config/overlays/odh |  | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/config/webhook/manifests.yaml), [`kustomize:config/overlays/odh (inferenceservice.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28inferenceservice.serving.kserve.io%29) |
| inferenceservice.kserve-webhook-server.validator | validating | /validate-serving-kserve-io-v1beta1-inferenceservice | Fail | opendatahub/kserve-webhook-server-service | config/overlays/odh |  | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/config/webhook/manifests.yaml), [`kustomize:config/overlays/odh (inferenceservice.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28inferenceservice.serving.kserve.io%29) |
| llminferenceservice.kserve-webhook-server.v1alpha1.defaulter | mutating | /mutate-serving-kserve-io-v1alpha1-llminferenceservice | Fail | opendatahub/llmisvc-webhook-server-service | config/overlays/odh |  | [`kustomize:config/overlays/odh (llminferenceservice.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28llminferenceservice.serving.kserve.io%29) |
| llminferenceservice.kserve-webhook-server.v1alpha1.validator | validating | /validate-serving-kserve-io-v1alpha1-llminferenceservice | Fail | opendatahub/llmisvc-webhook-server-service | config/overlays/odh |  | [`kustomize:config/overlays/odh (llminferenceservice.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28llminferenceservice.serving.kserve.io%29) |
| llminferenceservice.kserve-webhook-server.v1alpha2.defaulter | mutating | /mutate-serving-kserve-io-v1alpha2-llminferenceservice | Fail | opendatahub/llmisvc-webhook-server-service | config/overlays/odh |  | [`kustomize:config/overlays/odh (llminferenceservice.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28llminferenceservice.serving.kserve.io%29) |
| llminferenceservice.kserve-webhook-server.v1alpha2.validator | validating | /validate-serving-kserve-io-v1alpha2-llminferenceservice | Fail | opendatahub/llmisvc-webhook-server-service | config/overlays/odh |  | [`kustomize:config/overlays/odh (llminferenceservice.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28llminferenceservice.serving.kserve.io%29) |
| llminferenceserviceconfig.kserve-webhook-server.v1alpha1.validator | validating | /validate-serving-kserve-io-v1alpha1-llminferenceserviceconfig | Fail | opendatahub/llmisvc-webhook-server-service | config/overlays/odh |  | [`kustomize:config/overlays/odh (llminferenceserviceconfig.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28llminferenceserviceconfig.serving.kserve.io%29) |
| llminferenceserviceconfig.kserve-webhook-server.v1alpha2.validator | validating | /validate-serving-kserve-io-v1alpha2-llminferenceserviceconfig | Fail | opendatahub/llmisvc-webhook-server-service | config/overlays/odh |  | [`kustomize:config/overlays/odh (llminferenceserviceconfig.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28llminferenceserviceconfig.serving.kserve.io%29) |
| localmodelcache.kserve-webhook-server.validator | validating |  |  |  |  |  | [`config/localmodels/webhook_cainjection_patch.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/config/localmodels/webhook_cainjection_patch.yaml) |
| servingruntime.kserve-webhook-server.validator | validating | /validate-serving-kserve-io-v1alpha1-servingruntime | Fail | opendatahub/kserve-webhook-server-service | config/overlays/odh |  | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/config/webhook/manifests.yaml), [`kustomize:config/overlays/odh (servingruntime.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28servingruntime.serving.kserve.io%29) |
| trainedmodel.kserve-webhook-server.validator | validating | /validate-serving-kserve-io-v1alpha1-trainedmodel | Fail | opendatahub/kserve-webhook-server-service | config/overlays/odh |  | [`config/webhook/manifests.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/config/webhook/manifests.yaml), [`kustomize:config/overlays/odh (trainedmodel.serving.kserve.io)`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kustomize:config/overlays/odh %28trainedmodel.serving.kserve.io%29) |

### HTTP Endpoints

| Method | Path | Source |
|--------|------|--------|
| * | / | [`cmd/router/main.go:788`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/cmd/router/main.go#L788) |
| * | gateway.networking.k8s.io | [`pkg/controller/v1alpha2/llmisvc/config_merge.go:1224`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/config_merge.go#L1224) |
| * | gateway.networking.k8s.io | [`pkg/controller/v1alpha2/llmisvc/fixture/gwapi_builders.go:213`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/fixture/gwapi_builders.go#L213) |
| * | gateway.networking.k8s.io | [`pkg/controller/v1alpha2/llmisvc/fixture/gwapi_builders.go:231`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/fixture/gwapi_builders.go#L231) |
| * | gateway.networking.k8s.io | [`pkg/controller/v1alpha2/llmisvc/fixture/gwapi_builders.go:433`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/fixture/gwapi_builders.go#L433) |
| * | gateway.networking.k8s.io | [`pkg/controller/v1alpha2/llmisvc/fixture/gwapi_builders.go:740`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/fixture/gwapi_builders.go#L740) |
| * | inference.networking.k8s.io | [`pkg/controller/v1alpha2/llmisvc/fixture/gwapi_builders.go:293`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/fixture/gwapi_builders.go#L293) |
| * | inference.networking.k8s.io | [`pkg/controller/v1alpha2/llmisvc/router.go:885`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/router.go#L885) |
| * | inference.networking.x-k8s.io | [`pkg/controller/v1alpha2/llmisvc/fixture/gwapi_builders.go:307`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/pkg/controller/v1alpha2/llmisvc/fixture/gwapi_builders.go#L307) |

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

### ConfigMaps

| Name | Data Keys | Source |
|------|-----------|--------|
| inferenceservice-config | _example, agent, autoscaler, batcher, credentials, deploy, explainers, inferenceService, ingress, kernelcache, localModel, logger, metricsAggregator, opentelemetryCollector, router, security, storageInitializer | [`charts/kserve-llmisvc-resources/files/common/configmap.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/charts/kserve-llmisvc-resources/files/common/configmap.yaml) |
| inferenceservice-config | _example, agent, autoscaler, batcher, credentials, deploy, explainers, inferenceService, ingress, kernelcache, localModel, logger, metricsAggregator, opentelemetryCollector, router, security, storageInitializer | [`charts/kserve-resources/files/common/configmap.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/charts/kserve-resources/files/common/configmap.yaml) |
| manager-config | config.yaml | [`kserve-module/prefetched-manifests-rhoai/wva/components/openshift/configmap-patch.yaml`](https://github.com/red-hat-data-services/kserve/blob/e75bf218367f2e3e6935a806399ca98aa005f142/kserve-module/prefetched-manifests-rhoai/wva/components/openshift/configmap-patch.yaml) |

### Helm

**Chart:** kserve-crd vv0.22.0-rc1

