# kuberay: Network

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Service Map

```mermaid
graph LR
    classDef svc fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef test fill:#95a5a6,stroke:#7f8c8d,color:#fff
    classDef component fill:#3498db,stroke:#2980b9,color:#fff
    classDef ext fill:#e74c3c,stroke:#c0392b,color:#fff

    kuberay["kuberay"]:::component
    kuberay --> svc_0["kuberay-operator\nClusterIP: 8080/TCP"]:::svc
    kuberay --> svc_1["webhook-service\nClusterIP: 443/TCP"]:::svc
    kuberay -.-> ext_requests[["requests\napi"]]:::ext
    kuberay -.-> ext_urllib[["urllib\napi"]]:::ext
    kuberay -.-> ext_grpc[["grpc\ngrpc"]]:::ext
    kuberay -.-> ext_azure_blob[["azure-blob\nobject-storage"]]:::ext
    kuberay -.-> ext_gcs[["gcs\nobject-storage"]]:::ext
```

### Services

| Name | Type | Ports | Source |
|------|------|-------|--------|
| kuberay-operator | ClusterIP | 8080/TCP | [`ray-operator/config/manager/service.yaml`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/config/manager/service.yaml) |
| webhook-service | ClusterIP | 443/TCP | [`ray-operator/config/webhook/service.yaml`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/ray-operator/config/webhook/service.yaml) |

### Network Policies

| Name | Policy Types | Source |
|------|-------------|--------|
| kuberay-apiserver-allow-ingress | Ingress | [`apiserver/deploy/base/insecure/network-policy.yaml`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/apiserver/deploy/base/insecure/network-policy.yaml) |
| kuberay-apiserver-allow-ingress | Ingress | [`apiserver/deploy/base/secure/network-policy.yaml`](https://github.com/red-hat-data-services/kuberay/blob/ceed121f2aacdb733388aad98c26fe4d50d61204/apiserver/deploy/base/secure/network-policy.yaml) |

## Network Policy Graph

Visual representation of NetworkPolicy rules. Ingress rules show what traffic is allowed into pods, egress rules show what traffic is allowed out.

```mermaid
graph LR
    classDef policy fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef pod fill:#3498db,stroke:#2980b9,color:#fff
    classDef external fill:#95a5a6,stroke:#7f8c8d,color:#fff

    kuberay["kuberay\nPods"]:::pod
    np_0_kuberay_apiserver_allow_ingress{{"kuberay-apiserver-allow-ingress\nIngress"}}:::policy
    src_0_0_all["all pods"]:::external
    src_0_0_all -->|ingress| np_0_kuberay_apiserver_allow_ingress
    np_0_kuberay_apiserver_allow_ingress --> kuberay
    np_1_kuberay_apiserver_allow_ingress{{"kuberay-apiserver-allow-ingress\nIngress"}}:::policy
    src_1_0_all["all pods"]:::external
    src_1_0_all -->|ingress| np_1_kuberay_apiserver_allow_ingress
    np_1_kuberay_apiserver_allow_ingress --> kuberay
```

