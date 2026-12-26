# llm-d-inference-scheduler: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

| Type | GVK | Source |
|------|-----|--------|
| For | apix/v1/InferenceObjective | [`pkg/epp/controller/inferenceobjective_reconciler.go:170`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/pkg/epp/controller/inferenceobjective_reconciler.go#L170) |
| For | apix/v1alpha2/InferenceModelRewrite | [`pkg/epp/controller/inferencemodelrewrite_reconciler.go:82`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/pkg/epp/controller/inferencemodelrewrite_reconciler.go#L82) |
| For | apix/v1alpha2/InferenceObjective | [`pkg/epp/controller/inferenceobjective_reconciler.go:217`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/pkg/epp/controller/inferenceobjective_reconciler.go#L217) |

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
| * | / | [`pkg/sidecar/proxy/proxy.go:651`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/pkg/sidecar/proxy/proxy.go#L651) |
| * | /metrics | [`cmd/coordinator/main.go:301`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/cmd/coordinator/main.go#L301) |
| * | /metrics | [`cmd/epp/runner/runner.go:902`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/cmd/epp/runner/runner.go#L902) |
| * | /metrics | [`cmd/router/main.go:361`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/cmd/router/main.go#L361) |
| * | /metrics | [`pkg/sidecar/proxy/dns_metrics.go:147`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/pkg/sidecar/proxy/dns_metrics.go#L147) |
| * | GET  | [`pkg/sidecar/proxy/proxy.go:616`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/pkg/sidecar/proxy/proxy.go#L616) |
| * | POST  | [`pkg/coordinator/server/vllm_grpc.go:53`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/pkg/coordinator/server/vllm_grpc.go#L53) |
| * | POST  | [`pkg/coordinator/server/vllm_grpc.go:54`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/pkg/coordinator/server/vllm_grpc.go#L54) |
| * | POST  | [`pkg/coordinator/server/vllm_grpc.go:55`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/pkg/coordinator/server/vllm_grpc.go#L55) |
| * | POST  | [`pkg/sidecar/proxy/proxy.go:623`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/pkg/sidecar/proxy/proxy.go#L623) |
| * | POST  | [`pkg/sidecar/proxy/proxy.go:624`](https://github.com/opendatahub-io/llm-d-inference-scheduler/blob/b7bd18c0671aded3bf080fd1d699f822451af492/pkg/sidecar/proxy/proxy.go#L624) |

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

### Helm

**Chart:** llm-d-router-gateway v0.0.0

