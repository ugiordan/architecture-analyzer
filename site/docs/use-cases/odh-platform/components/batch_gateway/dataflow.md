# batch-gateway: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

No controller watches found in analyzed sources.

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for batch-gateway

    participant KubernetesAPI as Kubernetes API
    participant batch_gateway as batch-gateway
```

### HTTP Endpoints

| Method | Path | Source |
|--------|------|--------|
| * | / | [`internal/apiserver/common/rest.go:74`](https://github.com/opendatahub-io/batch-gateway/blob/02b7a2dcc311308b5d1835d666084ba39dd0c904/internal/apiserver/common/rest.go#L74) |
| * | /health | [`cmd/batch-gc/main.go:183`](https://github.com/opendatahub-io/batch-gateway/blob/02b7a2dcc311308b5d1835d666084ba39dd0c904/cmd/batch-gc/main.go#L183) |
| * | /metrics | [`cmd/batch-gc/main.go:182`](https://github.com/opendatahub-io/batch-gateway/blob/02b7a2dcc311308b5d1835d666084ba39dd0c904/cmd/batch-gc/main.go#L182) |

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

### Helm

**Chart:** batch-gateway v0.1.0

