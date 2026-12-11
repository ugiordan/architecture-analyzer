# llm-d-inference-scheduler: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

| Type | GVK | Source |
|------|-----|--------|
| For | apix/v1/InferenceObjective | [`pkg/epp/controller/inferenceobjective_reconciler.go:170`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/449701231d9676fc5355c5638cd544b9cd3e33cd/pkg/epp/controller/inferenceobjective_reconciler.go#L170) |
| For | apix/v1alpha2/InferenceModelRewrite | [`pkg/epp/controller/inferencemodelrewrite_reconciler.go:82`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/449701231d9676fc5355c5638cd544b9cd3e33cd/pkg/epp/controller/inferencemodelrewrite_reconciler.go#L82) |
| For | apix/v1alpha2/InferenceObjective | [`pkg/epp/controller/inferenceobjective_reconciler.go:217`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/449701231d9676fc5355c5638cd544b9cd3e33cd/pkg/epp/controller/inferenceobjective_reconciler.go#L217) |

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for llm-d-inference-scheduler

    participant KubernetesAPI as Kubernetes API
    participant llm_d_inference_scheduler as llm-d-inference-scheduler

    KubernetesAPI->>+llm_d_inference_scheduler: Watch InferenceObjective (reconcile)
    KubernetesAPI->>+llm_d_inference_scheduler: Watch InferenceModelRewrite (reconcile)
    KubernetesAPI->>+llm_d_inference_scheduler: Watch InferenceObjective (reconcile)

    Note over KubernetesAPI: Defined CRDs
    Note right of KubernetesAPI: InferenceModelRewrite (llm-d.ai/v1alpha2)
    Note right of KubernetesAPI: InferenceObjective (llm-d.ai/v1alpha2)
```

### HTTP Endpoints

| Method | Path | Source |
|--------|------|--------|
| * | / | [`pkg/sidecar/proxy/proxy.go:639`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/449701231d9676fc5355c5638cd544b9cd3e33cd/pkg/sidecar/proxy/proxy.go#L639) |
| * | /metrics | [`cmd/coordinator/main.go:298`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/449701231d9676fc5355c5638cd544b9cd3e33cd/cmd/coordinator/main.go#L298) |
| * | /metrics | [`cmd/epp/runner/runner.go:1675`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/449701231d9676fc5355c5638cd544b9cd3e33cd/cmd/epp/runner/runner.go#L1675) |
| * | /metrics | [`pkg/sidecar/proxy/dns_metrics.go:147`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/449701231d9676fc5355c5638cd544b9cd3e33cd/pkg/sidecar/proxy/dns_metrics.go#L147) |
| * | GET /health | [`pkg/sidecar/proxy/proxy.go:606`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/449701231d9676fc5355c5638cd544b9cd3e33cd/pkg/sidecar/proxy/proxy.go#L606) |
| * | POST  | [`pkg/sidecar/proxy/proxy.go:611`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/449701231d9676fc5355c5638cd544b9cd3e33cd/pkg/sidecar/proxy/proxy.go#L611) |
| * | POST  | [`pkg/sidecar/proxy/proxy.go:612`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/449701231d9676fc5355c5638cd544b9cd3e33cd/pkg/sidecar/proxy/proxy.go#L612) |

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

### Helm

**Chart:** llm-d-router-gateway v0.0.0

