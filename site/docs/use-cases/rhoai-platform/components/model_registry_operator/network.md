# model-registry-operator: Network

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Dataflow](dataflow.md)

## Service Map

*4 unique services (5 total, duplicates from test fixtures collapsed).*

```mermaid
graph LR
    classDef svc fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef test fill:#95a5a6,stroke:#7f8c8d,color:#fff
    classDef component fill:#3498db,stroke:#2980b9,color:#fff
    classDef ext fill:#e74c3c,stroke:#c0392b,color:#fff

    model_registry_operator["model-registry-operator"]:::component
    model_registry_operator --> svc_0["__template_value__-postgres\nClusterIP: 5432/TCP"]:::svc
    model_registry_operator --> svc_1["catalog-webhook-service\nClusterIP: 443/TCP"]:::svc
    model_registry_operator --> svc_2["model-registry-operator-controller-manager-metrics-service\nClusterIP: 8443/TCP"]:::svc
    model_registry_operator --> svc_3["model-registry-operator-webhook-service\nClusterIP: 443/TCP"]:::svc
```

### Services

| Name | Type | Ports | Source |
|------|------|-------|--------|
| __template_value__-postgres | ClusterIP | 5432/TCP | [`internal/controller/config/templates/catalog/catalog-postgres-service.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/catalog/catalog-postgres-service.yaml.tmpl) |
| __template_value__-postgres | ClusterIP | 5432/TCP | [`internal/controller/config/templates/postgres-service.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/postgres-service.yaml.tmpl) |
| catalog-webhook-service | ClusterIP | 443/TCP | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/kustomize:config/overlays/odh) |
| model-registry-operator-controller-manager-metrics-service | ClusterIP | 8443/TCP | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/kustomize:config/overlays/odh) |
| model-registry-operator-webhook-service | ClusterIP | 443/TCP | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/kustomize:config/overlays/odh) |

### Ingress / Routing

| Kind | Name | Hosts | Paths | TLS | Source |
|------|------|-------|-------|-----|--------|
| HTTPRoute | model-catalog |  | /catalog/ | no | [`internal/controller/config/templates/catalog/catalog-gateway-httproute.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/catalog/catalog-gateway-httproute.yaml.tmpl) |
| HTTPRoute | model-registry-__template_value__ |  | /model-registry/__template_value__/ | no | [`internal/controller/config/templates/gateway/gateway-httproute.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/gateway/gateway-httproute.yaml.tmpl) |
| Route | __template_value__-http |  |  | no | [`internal/controller/config/templates/http-route.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/http-route.yaml.tmpl) |
| Route | __template_value__-https | __template_value__.__template_value__ |  | yes | [`internal/controller/config/templates/catalog/catalog-kube-rbac-proxy-https-route.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/catalog/catalog-kube-rbac-proxy-https-route.yaml.tmpl) |
| Route | __template_value__-https | __template_value__-rest.__template_value__ |  | yes | [`internal/controller/config/templates/kube-rbac-proxy/kube-rbac-proxy-https-route.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/kube-rbac-proxy/kube-rbac-proxy-https-route.yaml.tmpl) |

### Network Policies

| Name | Policy Types | Source |
|------|-------------|--------|
| __template_value__-egress | Egress | [`internal/controller/config/templates/catalog/catalog-egress-network-policy.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/catalog/catalog-egress-network-policy.yaml.tmpl) |
| __template_value__-egress | Egress | [`internal/controller/config/templates/egress-network-policy.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/egress-network-policy.yaml.tmpl) |
| __template_value__-https-route | Ingress | [`internal/controller/config/templates/catalog/catalog-kube-rbac-proxy-network-policy.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/catalog/catalog-kube-rbac-proxy-network-policy.yaml.tmpl) |
| __template_value__-https-route | Ingress | [`internal/controller/config/templates/ingress-network-policy.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/ingress-network-policy.yaml.tmpl) |
| __template_value__-postgres | Ingress | [`internal/controller/config/templates/catalog/catalog-postgres-network-policy.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/catalog/catalog-postgres-network-policy.yaml.tmpl) |
| __template_value__-postgres | Ingress | [`internal/controller/config/templates/postgres-network-policy.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/postgres-network-policy.yaml.tmpl) |
| __template_value__-postgres-egress | Egress | [`internal/controller/config/templates/catalog/catalog-postgres-egress-network-policy.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/catalog/catalog-postgres-egress-network-policy.yaml.tmpl) |
| __template_value__-postgres-egress | Egress | [`internal/controller/config/templates/postgres-egress-network-policy.yaml.tmpl`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/internal/controller/config/templates/postgres-egress-network-policy.yaml.tmpl) |
| catalog-controller-manager | Ingress, Egress | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/kustomize:config/overlays/odh) |
| model-registry-operator-controller-manager | Ingress, Egress | [`kustomize:config/overlays/odh`](https://github.com/red-hat-data-services/model-registry-operator/blob/0d9d5e69b5db461bcd6d48b3b4215582587ff9ee/kustomize:config/overlays/odh) |

## Network Policy Graph

Visual representation of NetworkPolicy rules. Ingress rules show what traffic is allowed into pods, egress rules show what traffic is allowed out.

```mermaid
graph LR
    classDef policy fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef pod fill:#3498db,stroke:#2980b9,color:#fff
    classDef external fill:#95a5a6,stroke:#7f8c8d,color:#fff

    model_registry_operator["model-registry-operator\nPods"]:::pod
    np_0___template_value___egress{{"__template_value__-egress\nEgress"}}:::policy
    np_0___template_value___egress --> model_registry_operator
    dst_0_0_all["all destinations"]:::external
    model_registry_operator -->|egress| dst_0_0_all
    np_1___template_value___egress{{"__template_value__-egress\nEgress"}}:::policy
    np_1___template_value___egress --> model_registry_operator
    dst_1_0_all["all destinations"]:::external
    model_registry_operator -->|egress| dst_1_0_all
    np_2___template_value___https_route{{"__template_value__-https-route\nIngress"}}:::policy
    src_2_0_0["ns: network.openshift.io/policy-group=ingress"]:::external
    src_2_0_0 -->|ingress| np_2___template_value___https_route
    src_2_0_1["ns: kubernetes.io/metadata.name=__template_value__"]:::external
    src_2_0_1 -->|ingress| np_2___template_value___https_route
    np_2___template_value___https_route --> model_registry_operator
    np_3___template_value___https_route{{"__template_value__-https-route\nIngress"}}:::policy
    src_3_0_0["ns: network.openshift.io/policy-group=ingress"]:::external
    src_3_0_0 -->|ingress| np_3___template_value___https_route
    src_3_0_1["ns: opendatahub.io/generated-namespace=true"]:::external
    src_3_0_1 -->|ingress| np_3___template_value___https_route
    np_3___template_value___https_route --> model_registry_operator
    np_4___template_value___postgres{{"__template_value__-postgres\nIngress"}}:::policy
    src_4_0_0["pods: app.kubernetes.io/name=__template_value__, app=__template_value__, component=model-catalog"]:::external
    src_4_0_0 -->|ingress| np_4___template_value___postgres
    np_4___template_value___postgres --> model_registry_operator
    np_5___template_value___postgres{{"__template_value__-postgres\nIngress"}}:::policy
    src_5_0_0["pods: app.kubernetes.io/name=__template_value__, app=__template_value__, component=model-registry"]:::external
    src_5_0_0 -->|ingress| np_5___template_value___postgres
    np_5___template_value___postgres --> model_registry_operator
    np_6___template_value___postgres_egress{{"__template_value__-postgres-egress\nEgress"}}:::policy
    np_6___template_value___postgres_egress --> model_registry_operator
    np_7___template_value___postgres_egress{{"__template_value__-postgres-egress\nEgress"}}:::policy
    np_7___template_value___postgres_egress --> model_registry_operator
    np_8_catalog_controller_manager{{"catalog-controller-manager\nIngress, Egress"}}:::policy
    src_8_0_0["ns: policy-group.network.openshift.io/host-network="]:::external
    src_8_0_0 -->|ingress| np_8_catalog_controller_manager
    np_8_catalog_controller_manager --> model_registry_operator
    dst_8_0_all["all destinations"]:::external
    model_registry_operator -->|egress| dst_8_0_all
    np_9_model_registry_operator_controller_manager{{"model-registry-operator-controller-manager\nIngress, Egress"}}:::policy
    src_9_0_0["ns: kubernetes.io/metadata.name=openshift-monitoring"]:::external
    src_9_0_0 -->|ingress| np_9_model_registry_operator_controller_manager
    src_9_0_1["ns: kubernetes.io/metadata.name=openshift-user-workload-monitoring"]:::external
    src_9_0_1 -->|ingress| np_9_model_registry_operator_controller_manager
    src_9_0_2["ns: kubernetes.io/metadata.name=redhat-ods-monitoring"]:::external
    src_9_0_2 -->|ingress| np_9_model_registry_operator_controller_manager
    src_9_0_3["ns: kubernetes.io/metadata.name=opendatahub-monitoring"]:::external
    src_9_0_3 -->|ingress| np_9_model_registry_operator_controller_manager
    src_9_1_0["ns: policy-group.network.openshift.io/host-network="]:::external
    src_9_1_0 -->|ingress| np_9_model_registry_operator_controller_manager
    np_9_model_registry_operator_controller_manager --> model_registry_operator
    dst_9_0_all["all destinations"]:::external
    model_registry_operator -->|egress| dst_9_0_all
```

