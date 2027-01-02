# opendatahub-operator: RBAC

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

ServiceAccount bindings, roles, and resource permissions.

## RBAC Overview

This component defines a large RBAC surface (523 diagram lines). The graph below groups roles by permission scope.

```mermaid
graph LR
    classDef wide fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef medium fill:#f39c12,stroke:#d68910,color:#fff
    classDef narrow fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef subject fill:#3498db,stroke:#2980b9,color:#fff

    subgraph wide["Wide Scope (>30 resources)"]
    controller_manager_role["controller-manager-role\n229 resources"]:::wide
    end
    subgraph nar["Narrow Scope (<10)"]
    auth_editor_role["auth-editor-role\n2 resources"]:::narrow
    auth_viewer_role["auth-viewer-role\n2 resources"]:::narrow
    dashboard_editor_role["dashboard-editor-role\n2 resources"]:::narrow
    dashboard_viewer_role["dashboard-viewer-role\n2 resources"]:::narrow
    kserve_editor_role["kserve-editor-role\n2 resources"]:::narrow
    kserve_viewer_role["kserve-viewer-role\n2 resources"]:::narrow
    kueue_editor_role["kueue-editor-role\n2 resources"]:::narrow
    kueue_viewer_role["kueue-viewer-role\n2 resources"]:::narrow
    metrics_reader["metrics-reader"]:::narrow
    ray_editor_role["ray-editor-role\n2 resources"]:::narrow
    ray_viewer_role["ray-viewer-role\n2 resources"]:::narrow
    trustyai_editor_role["trustyai-editor-role\n2 resources"]:::narrow
    trustyai_viewer_role["trustyai-viewer-role\n2 resources"]:::narrow
    workbenches_editor_role["workbenches-editor-role\n2 resources"]:::narrow
    workbenches_viewer_role["workbenches-viewer-role\n2 resources"]:::narrow
    end

    subj_controller_manager["controller-manager\nServiceAccount"]:::subject
    subj_controller_manager -->|binds| controller_manager_role
```

## Bindings

Subject-to-role mappings defining who has access to what.

| Binding | Type | Role | Subject |
|---------|------|------|---------|
| controller-manager-rolebinding | ClusterRoleBinding | controller-manager-role | ServiceAccount/controller-manager |

## Role Details

Per-rule breakdown of API groups, resources, and verbs for each role.

| Role | Kind | API Groups | Resources | Verbs |
|------|------|------------|-----------|-------|
| auth-editor-role | ClusterRole |  | auths | create, delete, get, list, patch, update, watch |
| auth-editor-role | ClusterRole |  | auths/status | get |
| auth-viewer-role | ClusterRole |  | auths | get, list, watch |
| auth-viewer-role | ClusterRole |  | auths/status | get |
| controller-manager-role | ClusterRole |  | clusterversions, rhmis | get, list, watch |
| controller-manager-role | ClusterRole |  | configmaps, deployments, events, namespaces, persistentvolumeclaims, persistentvolumes, pods, secrets, secrets/finalizers, serviceaccounts, services, services/finalizers | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | configmaps/status | delete, get, patch, update |
| controller-manager-role | ClusterRole |  | endpoints | create, delete, get, list, update, watch |
| controller-manager-role | ClusterRole |  | namespaces/finalizers | delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | nodes | get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | pods/log | get |
| controller-manager-role | ClusterRole |  | deployments, services, statefulsets | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | replicasets | get, list, watch |
| controller-manager-role | ClusterRole |  | mutatingwebhookconfigurations, validatingadmissionpolicies, validatingadmissionpolicybindings, validatingwebhookconfigurations | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | customresourcedefinitions | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | customresourcedefinitions/status | patch |
| controller-manager-role | ClusterRole |  | customresourcedefinitions/status | patch |
| controller-manager-role | ClusterRole |  | customresourcedefinitions/status | patch |
| controller-manager-role | ClusterRole |  | apiservices | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | daemonsets, deployments, deployments/finalizers, statefulsets | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | tokenreviews | create, get |
| controller-manager-role | ClusterRole |  | subjectaccessreviews | create, get |
| controller-manager-role | ClusterRole |  | horizontalpodautoscalers | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | machineautoscalers, machinesets | delete, get, list, patch |
| controller-manager-role | ClusterRole |  | cronjobs, jobs, jobs/status | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | buildconfigs | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | builds | delete, get, list, watch |
| controller-manager-role | ClusterRole |  | certificates, issuers | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | clusterissuers | get, list, watch |
| controller-manager-role | ClusterRole |  | aigateways, aihubs, aipipelines, dashboards, feastoperators, kserves, kueues, mcplifecycleoperators, mlflowoperators, modelmeshservings, ogxs, rays, sparkoperators, trainers, trustyais, workbenches | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | aigateways/finalizers, aihubs/finalizers, dashboards/finalizers, feastoperators/finalizers, kserves/finalizers, kueues/finalizers, mcplifecycleoperators/finalizers, mlflowoperators/finalizers, modelmeshservings/finalizers, ogxs/finalizers, rays/finalizers, sparkoperators/finalizers, trainers/finalizers, trustyais/finalizers, workbenches/finalizers | update |
| controller-manager-role | ClusterRole |  | aigateways/status, aihubs/status, dashboards/status, feastoperators/status, kserves/status, kueues/status, mcplifecycleoperators/status, mlflowoperators/status, modelmeshservings/status, ogxs/status, rays/status, sparkoperators/status, trainers/status, trustyais/status, workbenches/status | get, patch, update |
| controller-manager-role | ClusterRole |  | aipipelines/status, codeflares/status | get |
| controller-manager-role | ClusterRole |  | codeflares | get, list, watch |
| controller-manager-role | ClusterRole |  | platformmodules, platforms | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | platformmodules/finalizers, platforms/finalizers | update |
| controller-manager-role | ClusterRole |  | platformmodules/status, platforms/status | get, patch, update |
| controller-manager-role | ClusterRole |  | apiservers, authentications, clusterversions, infrastructures, ingresses | get, list, watch |
| controller-manager-role | ClusterRole |  | consolelinks | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | controllermanagerconfigs | create, delete, get, patch |
| controller-manager-role | ClusterRole |  | leases | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | acceleratorprofiles | get, list, watch |
| controller-manager-role | ClusterRole |  | datascienceclusters | create, delete, deletecollection, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | datascienceclusters/finalizers | patch, update |
| controller-manager-role | ClusterRole |  | datascienceclusters/status | get, patch, update |
| controller-manager-role | ClusterRole |  | dscinitializations | create, delete, deletecollection, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | dscinitializations/finalizers, dscinitializations/status | get, patch, update |
| controller-manager-role | ClusterRole |  | events | create, delete, get, list, patch, watch |
| controller-manager-role | ClusterRole |  | deployments | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | ingresses | delete, get, list, patch, watch |
| controller-manager-role | ClusterRole |  | backendtlspolicies, gatewayclasses, gateways, httproutes | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | imagestreams | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | registry/metrics | get |
| controller-manager-role | ClusterRole |  | hardwareprofiles | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | hardwareprofiles/finalizers | update |
| controller-manager-role | ClusterRole |  | hardwareprofiles/status | get, patch, update |
| controller-manager-role | ClusterRole |  | rhmis | delete, get, list, patch, watch |
| controller-manager-role | ClusterRole |  | notebooks | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | kueues | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | kueues/status | get, patch, update |
| controller-manager-role | ClusterRole |  | clusterqueues, localqueues, resourceflavors | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | clusterqueues/status, localqueues/status | get, patch, update |
| controller-manager-role | ClusterRole |  | seldondeployments | get, list, watch |
| controller-manager-role | ClusterRole |  | nodes, pods | get, list, watch |
| controller-manager-role | ClusterRole |  | storageversionmigrations | create, delete, get |
| controller-manager-role | ClusterRole |  | alertmanagerconfigs, alertmanagers, alertmanagers/finalizers, alertmanagers/status, probes, prometheuses, prometheuses/finalizers, prometheuses/status, thanosrulers, thanosrulers/finalizers, thanosrulers/status | create, delete, deletecollection, get, patch |
| controller-manager-role | ClusterRole |  | podmonitors | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | prometheusrules, servicemonitors | create, delete, deletecollection, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | monitoringstacks, prometheusrules, servicemonitors, thanosqueriers | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | monitoringstacks/finalizers, prometheusrules/finalizers, servicemonitors/finalizers, thanosqueriers/finalizers | update |
| controller-manager-role | ClusterRole |  | monitoringstacks/status, prometheusrules/status, servicemonitors/status, thanosqueriers/status | get, patch, update |
| controller-manager-role | ClusterRole |  | destinationrules, envoyfilters | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | ingresses, networkpolicies | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | oauthclients | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | clustercatalogs | get, list, watch |
| controller-manager-role | ClusterRole |  | clusterextensions | delete, get, list, watch |
| controller-manager-role | ClusterRole |  | odhdashboardconfigs | get, list, watch |
| controller-manager-role | ClusterRole |  | instrumentations, opentelemetrycollectors | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | instrumentations/finalizers, opentelemetrycollectors/finalizers | update |
| controller-manager-role | ClusterRole |  | instrumentations/status, opentelemetrycollectors/status | get, patch, update |
| controller-manager-role | ClusterRole |  | consoles, ingresscontrollers | delete, get, list, patch, watch |
| controller-manager-role | ClusterRole |  | jobsetoperators | get, list, watch |
| controller-manager-role | ClusterRole |  | catalogsources, operatorconditions | get, list, watch |
| controller-manager-role | ClusterRole |  | clusterserviceversions | delete, get, list, update, watch |
| controller-manager-role | ClusterRole |  | customresourcedefinitions | create, delete, get, patch |
| controller-manager-role | ClusterRole |  | subscriptions | delete, get, list, watch |
| controller-manager-role | ClusterRole |  | perses, persesdashboards, persesdatasources | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | perses/finalizers, persesdashboards/finalizers, persesdatasources/finalizers | update |
| controller-manager-role | ClusterRole |  | perses/status, persesdashboards/status, persesdatasources/status | get, patch, update |
| controller-manager-role | ClusterRole |  | poddisruptionbudgets | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | clusterrolebindings, rolebindings | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | clusterroles, roles | bind, create, delete, escalate, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | routers/federate, routers/metrics | get |
| controller-manager-role | ClusterRole |  | routes | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | routes/custom-host | create, patch, update |
| controller-manager-role | ClusterRole |  | securitycontextconstraints | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | auths, databaseservices, gatewayconfigs, monitorings | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | auths/finalizers, databaseservices/finalizers, gatewayconfigs/finalizers, monitorings/finalizers | update |
| controller-manager-role | ClusterRole |  | auths/status, databaseservices/status, gatewayconfigs/status, monitorings/status | get, patch, update |
| controller-manager-role | ClusterRole |  | volumesnapshots | create, delete, get, patch |
| controller-manager-role | ClusterRole |  | tempomonolithics, tempostacks | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | clustertrainingruntimes | create, delete, get, list, patch, update, watch |
| controller-manager-role | ClusterRole |  | groups | create, delete, get, list, patch, watch |
| controller-manager-role | ClusterRole |  | users | delete, get, list, patch, update, watch |
| dashboard-editor-role | ClusterRole |  | dashboards | create, delete, get, list, patch, update, watch |
| dashboard-editor-role | ClusterRole |  | dashboards/status | get |
| dashboard-viewer-role | ClusterRole |  | dashboards | get, list, watch |
| dashboard-viewer-role | ClusterRole |  | dashboards/status | get |
| kserve-editor-role | ClusterRole |  | kserves | create, delete, get, list, patch, update, watch |
| kserve-editor-role | ClusterRole |  | kserves/status | get |
| kserve-viewer-role | ClusterRole |  | kserves | get, list, watch |
| kserve-viewer-role | ClusterRole |  | kserves/status | get |
| kueue-editor-role | ClusterRole |  | kueues | create, delete, get, list, patch, update, watch |
| kueue-editor-role | ClusterRole |  | kueues/status | get |
| kueue-viewer-role | ClusterRole |  | kueues | get, list, watch |
| kueue-viewer-role | ClusterRole |  | kueues/status | get |
| metrics-reader | ClusterRole |  |  | get |
| ray-editor-role | ClusterRole |  | rays | create, delete, get, list, patch, update, watch |
| ray-editor-role | ClusterRole |  | rays/status | get |
| ray-viewer-role | ClusterRole |  | rays | get, list, watch |
| ray-viewer-role | ClusterRole |  | rays/status | get |
| trustyai-editor-role | ClusterRole |  | trustyais | create, delete, get, list, patch, update, watch |
| trustyai-editor-role | ClusterRole |  | trustyais/status | get |
| trustyai-viewer-role | ClusterRole |  | trustyais | get, list, watch |
| trustyai-viewer-role | ClusterRole |  | trustyais/status | get |
| workbenches-editor-role | ClusterRole |  | workbenches | create, delete, get, list, patch, update, watch |
| workbenches-editor-role | ClusterRole |  | workbenches/status | get |
| workbenches-viewer-role | ClusterRole |  | workbenches | get, list, watch |
| workbenches-viewer-role | ClusterRole |  | workbenches/status | get |

