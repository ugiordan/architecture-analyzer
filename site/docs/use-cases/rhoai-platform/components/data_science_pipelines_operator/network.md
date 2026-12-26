# data-science-pipelines-operator: Network

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Service Map

```mermaid
graph LR
    classDef svc fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef test fill:#95a5a6,stroke:#7f8c8d,color:#fff
    classDef component fill:#3498db,stroke:#2980b9,color:#fff
    classDef ext fill:#e74c3c,stroke:#c0392b,color:#fff

    data_science_pipelines_operator["data-science-pipelines-operator"]:::component
    data_science_pipelines_operator --> svc_0["__template_value__\nClusterIP: 8443/TCP,8445/TCP,8887/TCP,8888/TCP"]:::svc
    data_science_pipelines_operator --> svc_1["__template_value__\nClusterIP: 8443/TCP"]:::svc
    data_science_pipelines_operator --> svc_2["data-science-pipelines-operator-service\nClusterIP: 8443/TCP"]:::svc
    data_science_pipelines_operator --> svc_3["ds-pipeline-workflow-controller-metrics-__template_value__\nClusterIP: 9090/TCP"]:::svc
    data_science_pipelines_operator --> svc_4["mariadb-__template_value__\nClusterIP: 3306/TCP"]:::svc
    data_science_pipelines_operator --> svc_5["minio-__template_value__\nClusterIP: 80/TCP,9000/TCP"]:::svc
    data_science_pipelines_operator --> svc_6["minio-service\nClusterIP: 9000/TCP"]:::svc
    data_science_pipelines_operator --> svc_7["ml-pipeline\nClusterIP: 8443/TCP,8887/TCP,8888/TCP"]:::svc
    data_science_pipelines_operator -.-> ext_requests[["requests\napi"]]:::ext
    data_science_pipelines_operator -.-> ext_postgres[["postgres\ndatabase"]]:::ext
    data_science_pipelines_operator -.-> ext_minio[["minio\nobject-storage"]]:::ext
```

### Services

| Name | Type | Ports | Source |
|------|------|-------|--------|
| __template_value__ | ClusterIP | 8443/TCP, 8445/TCP, 8888/TCP, 8887/TCP | [`config/internal/apiserver/default/service.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/apiserver/default/service.yaml.tmpl) |
| __template_value__ | ClusterIP | 8443/TCP | [`config/internal/webhook/service.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/webhook/service.yaml.tmpl) |
| data-science-pipelines-operator-service | ClusterIP | 8443/TCP | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/kustomize:config/overlays/odh) |
| ds-pipeline-workflow-controller-metrics-__template_value__ | ClusterIP | 9090/TCP | [`config/internal/workflow-controller/service.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/workflow-controller/service.yaml.tmpl) |
| mariadb-__template_value__ | ClusterIP | 3306/TCP | [`config/internal/mariadb/default/service.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/mariadb/default/service.yaml.tmpl) |
| minio-__template_value__ | ClusterIP | 9000/TCP, 80/TCP | [`config/internal/minio/default/service.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/minio/default/service.yaml.tmpl) |
| minio-service | ClusterIP | 9000/TCP | [`config/internal/minio/default/service.minioservice.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/minio/default/service.minioservice.yaml.tmpl) |
| ml-pipeline | ClusterIP | 8443/TCP, 8888/TCP, 8887/TCP | [`config/internal/apiserver/default/service.ml-pipeline.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/apiserver/default/service.ml-pipeline.yaml.tmpl) |

### Ingress / Routing

| Kind | Name | Hosts | Paths | TLS | Source |
|------|------|-------|-------|-----|--------|
| Ingress | rbac-inferred |  |  | no | [`rbac/manager-role`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/rbac/manager-role) |
| Route | __template_value__ |  |  | yes | [`config/internal/apiserver/route/route.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/apiserver/route/route.yaml.tmpl) |
| Route | ds-pipeline-md-__template_value__ |  |  | yes | [`config/internal/ml-metadata/route/metadata-envoy.route.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/ml-metadata/route/metadata-envoy.route.yaml.tmpl) |
| Route | minio-__template_value__ |  |  | yes | [`config/internal/minio/route.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/minio/route.yaml.tmpl) |

### Network Policies

| Name | Policy Types | Source |
|------|-------------|--------|
| __template_value__ | Ingress, Egress | [`config/internal/persistence-agent/networkpolicy.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/persistence-agent/networkpolicy.yaml.tmpl) |
| __template_value__ | Ingress, Egress | [`config/internal/scheduled-workflow/networkpolicy.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/scheduled-workflow/networkpolicy.yaml.tmpl) |
| __template_value__ | Ingress | [`config/internal/webhook/networkpolicy.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/webhook/networkpolicy.yaml.tmpl) |
| controller-manager | Ingress | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/kustomize:config/overlays/odh) |
| ds-pipeline-drivers-__template_value__ | Ingress, Egress | [`config/internal/common/default/driver-networkpolicy.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/common/default/driver-networkpolicy.yaml.tmpl) |
| ds-pipeline-metadata-grpc-__template_value__ | Ingress, Egress | [`config/internal/ml-metadata/metadata-grpc.networkpolicy.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/ml-metadata/metadata-grpc.networkpolicy.yaml.tmpl) |
| mariadb-__template_value__ | Ingress, Egress | [`config/internal/mariadb/default/networkpolicy.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/mariadb/default/networkpolicy.yaml.tmpl) |
| minio-__template_value__ | Ingress, Egress | [`config/internal/minio/default/networkpolicy.yaml.tmpl`](https://github.com/red-hat-data-services/data-science-pipelines-operator/blob/f016c2496a83d38afc69915a14d5ec57a01d1562/config/internal/minio/default/networkpolicy.yaml.tmpl) |

## Network Policy Graph

Visual representation of NetworkPolicy rules. Ingress rules show what traffic is allowed into pods, egress rules show what traffic is allowed out.

```mermaid
graph LR
    classDef policy fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef pod fill:#3498db,stroke:#2980b9,color:#fff
    classDef external fill:#95a5a6,stroke:#7f8c8d,color:#fff

    data_science_pipelines_operator["data-science-pipelines-operator\nPods"]:::pod
    np_0___template_value__{{"__template_value__\nIngress, Egress"}}:::policy
    np_0___template_value__ --> data_science_pipelines_operator
    dst_0_0_all["all destinations"]:::external
    data_science_pipelines_operator -->|egress| dst_0_0_all
    dst_0_1_all["all destinations"]:::external
    data_science_pipelines_operator -->|egress| dst_0_1_all
    dst_0_2_all["all destinations"]:::external
    data_science_pipelines_operator -->|egress| dst_0_2_all
    dst_0_3_0["pods: app=__template_value__, component=data-science-pipelines"]:::external
    data_science_pipelines_operator -->|egress| dst_0_3_0
    np_1___template_value__{{"__template_value__\nIngress, Egress"}}:::policy
    np_1___template_value__ --> data_science_pipelines_operator
    dst_1_0_all["all destinations"]:::external
    data_science_pipelines_operator -->|egress| dst_1_0_all
    dst_1_1_all["all destinations"]:::external
    data_science_pipelines_operator -->|egress| dst_1_1_all
    dst_1_2_all["all destinations"]:::external
    data_science_pipelines_operator -->|egress| dst_1_2_all
    dst_1_3_0["pods: app=__template_value__, component=data-science-pipelines"]:::external
    data_science_pipelines_operator -->|egress| dst_1_3_0
    np_2___template_value__{{"__template_value__\nIngress"}}:::policy
    src_2_0_all["all pods"]:::external
    src_2_0_all -->|ingress| np_2___template_value__
    np_2___template_value__ --> data_science_pipelines_operator
    np_3_controller_manager{{"controller-manager\nIngress"}}:::policy
    src_3_0_all["all pods"]:::external
    src_3_0_all -->|ingress| np_3_controller_manager
    src_3_1_all["all pods"]:::external
    src_3_1_all -->|ingress| np_3_controller_manager
    src_3_2_0["ns: kubernetes.io/metadata.name=openshift-monitoring"]:::external
    src_3_2_0 -->|ingress| np_3_controller_manager
    src_3_2_1["ns: kubernetes.io/metadata.name=openshift-user-workload-monitoring"]:::external
    src_3_2_1 -->|ingress| np_3_controller_manager
    src_3_2_2["ns: kubernetes.io/metadata.name=redhat-ods-monitoring"]:::external
    src_3_2_2 -->|ingress| np_3_controller_manager
    src_3_2_3["ns: kubernetes.io/metadata.name=opendatahub-monitoring"]:::external
    src_3_2_3 -->|ingress| np_3_controller_manager
    np_3_controller_manager --> data_science_pipelines_operator
    np_4_ds_pipeline_drivers___template_value__{{"ds-pipeline-drivers-__template_value__\nIngress, Egress"}}:::policy
    np_4_ds_pipeline_drivers___template_value__ --> data_science_pipelines_operator
    dst_4_0_all["all destinations"]:::external
    data_science_pipelines_operator -->|egress| dst_4_0_all
    dst_4_1_all["all destinations"]:::external
    data_science_pipelines_operator -->|egress| dst_4_1_all
    dst_4_2_0["pods: app=__template_value__, component=data-science-pipelines"]:::external
    data_science_pipelines_operator -->|egress| dst_4_2_0
    dst_4_3_0["pods: app=ds-pipeline-metadata-grpc-__template_value__, component=data-science-pipelines"]:::external
    data_science_pipelines_operator -->|egress| dst_4_3_0
    dst_4_4_0["ns: kubernetes.io/metadata.name=__template_value__"]:::external
    data_science_pipelines_operator -->|egress| dst_4_4_0
    np_5_ds_pipeline_metadata_grpc___template_value__{{"ds-pipeline-metadata-grpc-__template_value__\nIngress, Egress"}}:::policy
    src_5_0_0["pods: app=__template_value__, component=data-science-pipelines"]:::external
    src_5_0_0 -->|ingress| np_5_ds_pipeline_metadata_grpc___template_value__
    src_5_0_1["pods: app=ds-pipeline-metadata-envoy-__template_value__, component=data-science-pipelines"]:::external
    src_5_0_1 -->|ingress| np_5_ds_pipeline_metadata_grpc___template_value__
    src_5_0_2["pods: pipelines.kubeflow.org/v2_component=true"]:::external
    src_5_0_2 -->|ingress| np_5_ds_pipeline_metadata_grpc___template_value__
    np_5_ds_pipeline_metadata_grpc___template_value__ --> data_science_pipelines_operator
    dst_5_0_all["all destinations"]:::external
    data_science_pipelines_operator -->|egress| dst_5_0_all
    dst_5_1_0["pods: app=mariadb-__template_value__, component=data-science-pipelines"]:::external
    data_science_pipelines_operator -->|egress| dst_5_1_0
    dst_5_2_all["all destinations"]:::external
    data_science_pipelines_operator -->|egress| dst_5_2_all
    np_6_mariadb___template_value__{{"mariadb-__template_value__\nIngress, Egress"}}:::policy
    src_6_0_0["ns: kubernetes.io/metadata.name=__template_value__"]:::external
    src_6_0_0 -->|ingress| np_6_mariadb___template_value__
    src_6_0_1["pods: app=__template_value__, component=data-science-pipelines"]:::external
    src_6_0_1 -->|ingress| np_6_mariadb___template_value__
    src_6_0_2["pods: app=ds-pipeline-metadata-grpc-__template_value__, component=data-science-pipelines"]:::external
    src_6_0_2 -->|ingress| np_6_mariadb___template_value__
    np_6_mariadb___template_value__ --> data_science_pipelines_operator
    np_7_minio___template_value__{{"minio-__template_value__\nIngress, Egress"}}:::policy
    src_7_0_0["pods: app=__template_value__, component=data-science-pipelines"]:::external
    src_7_0_0 -->|ingress| np_7_minio___template_value__
    src_7_0_1["pods: pipelines.kubeflow.org/v2_component=true"]:::external
    src_7_0_1 -->|ingress| np_7_minio___template_value__
    src_7_0_2["ns: kubernetes.io/metadata.name=__template_value__"]:::external
    src_7_0_2 -->|ingress| np_7_minio___template_value__
    src_7_0_3["ns: policy-group.network.openshift.io/ingress="]:::external
    src_7_0_3 -->|ingress| np_7_minio___template_value__
    np_7_minio___template_value__ --> data_science_pipelines_operator
```

