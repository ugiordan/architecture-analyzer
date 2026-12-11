# llm-d: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

No controller watches found in analyzed sources.

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for llm-d

    participant KubernetesAPI as Kubernetes API
    participant fma_requester as fma-requester
    participant interactive_pod as interactive-pod
    participant llm_d_coordinator as llm-d-coordinator
    participant mooncake_master_store as mooncake-master-store
    participant multimedia_downloader as multimedia-downloader
    participant render as render
    participant tokenizer as tokenizer


    Note over fma_requester: Exposed Services
    Note right of fma_requester: decode:8000/TCP [vllm]
    Note right of fma_requester: decode:6379/TCP [ray-gcs]
    Note right of fma_requester: mooncake-client:50052/TCP [rpc]
    Note right of fma_requester: mooncake-master-store:50051/TCP [rpc]
    Note right of fma_requester: mooncake-master-store:8080/TCP [metadata]
    Note right of fma_requester: mooncake-master-store:9003/TCP [metrics]
    Note right of fma_requester: multimedia-downloader:80/TCP [http-proxy]
    Note right of fma_requester: render:8000/TCP [render-http]
    Note right of fma_requester: render:8000/TCP [render-http]
    Note right of fma_requester: render:8000/TCP [render-http]
    Note right of fma_requester: render:8000/TCP [render-http]
    Note right of fma_requester: tokenizer:8000/TCP [http]
```

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

### ConfigMaps

| Name | Data Keys | Source |
|------|-----------|--------|
| deepseek-model-mapping | baseModel | [`guides/multi-model-routing/manifests/configmaps.yaml`](https://github.com/llm-d/llm-d/blob/6f84b97ad64375b091e873a0910e98a66bf09b79/guides/multi-model-routing/manifests/configmaps.yaml) |
| llm-d-coordinator-config | coordinator.yaml | [`guides/coord-disaggregation/coordinator/base/configmap.yaml`](https://github.com/llm-d/llm-d/blob/6f84b97ad64375b091e873a0910e98a66bf09b79/guides/coord-disaggregation/coordinator/base/configmap.yaml) |
| llm-d-inference-gateway | deployment, service | [`guides/recipes/gateway/istio/configmap.yaml`](https://github.com/llm-d/llm-d/blob/6f84b97ad64375b091e873a0910e98a66bf09b79/guides/recipes/gateway/istio/configmap.yaml) |
| mooncake-master-store-config | master.yaml | [`helpers/mooncake-master-store/base/configmap.yaml`](https://github.com/llm-d/llm-d/blob/6f84b97ad64375b091e873a0910e98a66bf09b79/helpers/mooncake-master-store/base/configmap.yaml) |
| mooncake-store-config | mooncake_config.json | [`guides/tiered-prefix-cache/modelserver/gpu/vllm/mooncake-store/cpu/base/configmap.yaml`](https://github.com/llm-d/llm-d/blob/6f84b97ad64375b091e873a0910e98a66bf09b79/guides/tiered-prefix-cache/modelserver/gpu/vllm/mooncake-store/cpu/base/configmap.yaml) |
| mooncake-store-config | mooncake_config.json | [`guides/tiered-prefix-cache/modelserver/gpu/vllm/mooncake-store/fs/base/configmap.yaml`](https://github.com/llm-d/llm-d/blob/6f84b97ad64375b091e873a0910e98a66bf09b79/guides/tiered-prefix-cache/modelserver/gpu/vllm/mooncake-store/fs/base/configmap.yaml) |
| qwen-model-mapping | baseModel | [`guides/multi-model-routing/manifests/configmaps.yaml`](https://github.com/llm-d/llm-d/blob/6f84b97ad64375b091e873a0910e98a66bf09b79/guides/multi-model-routing/manifests/configmaps.yaml) |

