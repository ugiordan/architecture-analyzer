# eval-hub: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

No controller watches found in analyzed sources.

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for eval-hub

    participant KubernetesAPI as Kubernetes API
    participant eval_hub as eval-hub
```

### HTTP Endpoints

| Method | Path | Source |
|--------|------|--------|
| * | / | [`internal/evalhub_mcp/server/server.go:258`](https://github.com/red-hat-data-services/eval-hub/blob/9a770124caccb486e743d01d7e1b84a5992f5bb1/internal/evalhub_mcp/server/server.go#L258) |
| * | /health | [`internal/evalhub_mcp/server/server.go:253`](https://github.com/red-hat-data-services/eval-hub/blob/9a770124caccb486e743d01d7e1b84a5992f5bb1/internal/evalhub_mcp/server/server.go#L253) |
| * | /metrics | [`internal/eval_hub/server/metrics_server.go:28`](https://github.com/red-hat-data-services/eval-hub/blob/9a770124caccb486e743d01d7e1b84a5992f5bb1/internal/eval_hub/server/metrics_server.go#L28) |

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

