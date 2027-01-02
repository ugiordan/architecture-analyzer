# kserve: Cache Architecture

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

Controller-runtime cache configuration controls which Kubernetes resources are cached in-memory. Misconfigured caches (cluster-wide watches on high-cardinality types without filters) are a primary cause of operator OOM kills.

## Cache Architecture

### Manager Configuration

| Property | Value |
|----------|-------|
| Manager file | `kserve-module/cmd/kserve-module/main.go` |
| Cache scope | cluster-wide |
| DefaultTransform | no |
| Memory limit | 500Mi |

### Filtered Types

| Type | Filter Kind | Filter |
|------|-------------|--------|
| appsv1.Deployment | label | label selector |
| autoscalingv2.HorizontalPodAutoscaler | label | label selector |
| batchv1.Job | label | label selector |
| corev1.ConfigMap | namespace | namespace-scoped |
| corev1.Pod | label | label selector |
| corev1.Secret | label | label selector |
| corev1.Service | label | label selector |
| v1alpha1.LocalModelNode | field | field selector |

### Cache-Bypassed Types (DisableFor)

- batchv1.Job
- corev1.Node
- corev1.PersistentVolume
- corev1.PersistentVolumeClaim
- corev1.Secret
- v1alpha1.ClusterStorageContainer
- v1alpha1.ClusterStorageContainer
- v1alpha1.LocalModelNodeGroup

### Issues

- Cache bypass (DisableFor) configured for corev1.Secret. This is a common fix for OOM caused by informer cache flooding from high-cardinality types (e.g., opendatahub-io/model-registry-operator#457)
- No DefaultTransform: managedFields cached for all objects (wasted memory). Add cache.DefaultTransform to strip managedFields and reduce memory footprint
- No GOMEMLIMIT set in deployment (Go GC cannot pressure-tune). Set GOMEMLIMIT to 80-90% of container memory limit for optimal GC behavior
- Type ClusterRole is watched but has no cache filter (cluster-wide informer)
- Type ClusterRoleBinding is watched but has no cache filter (cluster-wide informer)
- Type ClusterServingRuntime is watched but has no cache filter (cluster-wide informer)
- Type DaemonSet is watched but has no cache filter (cluster-wide informer)
- Type DisaggregatedSet is watched but has no cache filter (cluster-wide informer)
- Type DisaggregatedSetRoleScaler is watched but has no cache filter (cluster-wide informer)
- Type Gateway is watched but has no cache filter (cluster-wide informer)
- Type HTTPRoute is watched but has no cache filter (cluster-wide informer)
- Type InferenceGraph is watched but has no cache filter (cluster-wide informer)
- Type InferencePool is watched but has no cache filter (cluster-wide informer)
- Type InferenceService is watched but has no cache filter (cluster-wide informer)
- Type Ingress is watched but has no cache filter (cluster-wide informer)
- Type KernelCacheCapture is watched but has no cache filter (cluster-wide informer)
- Type KernelCacheNodeGroup is watched but has no cache filter (cluster-wide informer)
- Type Kserve is watched but has no cache filter (cluster-wide informer)
- Type LLMInferenceService is watched but has no cache filter (cluster-wide informer)
- Type LLMInferenceServiceConfig is watched but has no cache filter (cluster-wide informer)
- Type LeaderWorkerSet is watched but has no cache filter (cluster-wide informer)
- Type LocalModelCache is watched but has no cache filter (cluster-wide informer)
- Type LocalModelNamespaceCache is watched but has no cache filter (cluster-wide informer)
- Type MutatingWebhookConfiguration is watched but has no cache filter (cluster-wide informer)
- Type NetworkPolicy is watched but has no cache filter (cluster-wide informer)
- Type OpenTelemetryCollector is watched but has no cache filter (cluster-wide informer)
- Type ResourceClaimTemplate is watched but has no cache filter (cluster-wide informer)
- Type Role is watched but has no cache filter (cluster-wide informer)
- Type RoleBinding is watched but has no cache filter (cluster-wide informer)
- Type RuntimeClass is watched but has no cache filter (cluster-wide informer)
- Type ScaledObject is watched but has no cache filter (cluster-wide informer)
- Type SecurityContextConstraints is watched but has no cache filter (cluster-wide informer)
- Type ServiceAccount is watched but has no cache filter (cluster-wide informer)
- Type ServingRuntime is watched but has no cache filter (cluster-wide informer)
- Type TrainedModel is watched but has no cache filter (cluster-wide informer)
- Type ValidatingWebhookConfiguration is watched but has no cache filter (cluster-wide informer)
- Type VirtualService is watched but has no cache filter (cluster-wide informer)

