# odh-dashboard: RBAC

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

ServiceAccount bindings, roles, and resource permissions.

## RBAC Overview

This component defines a large RBAC surface (361 diagram lines). The graph below groups roles by permission scope.

```mermaid
graph LR
    classDef wide fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef medium fill:#f39c12,stroke:#d68910,color:#fff
    classDef narrow fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef subject fill:#3498db,stroke:#2980b9,color:#fff

    subgraph wide["Wide Scope (>30 resources)"]
    odh_dashboard["odh-dashboard\n36 resources"]:::wide
    end
    subgraph med["Medium Scope (10-30)"]
    odh_dashboard_gen_ai["odh-dashboard-gen-ai\n19 resources"]:::medium
    odh_dashboard_notebooks["odh-dashboard-notebooks\n13 resources"]:::medium
    odh_dashboard["odh-dashboard\n19 resources"]:::medium
    end
    subgraph nar["Narrow Scope (<10)"]
    maas_portal["maas-portal\n3 resources"]:::narrow
    odh_dashboard_agent_ops["odh-dashboard-agent-ops\n5 resources"]:::narrow
    odh_dashboard_automl["odh-dashboard-automl\n2 resources"]:::narrow
    odh_dashboard_autorag["odh-dashboard-autorag\n4 resources"]:::narrow
    odh_dashboard_data_connect_hub_ui["odh-dashboard-data-connect-hub-ui\n3 resources"]:::narrow
    odh_dashboard_data_registry_ui["odh-dashboard-data-registry-ui\n2 resources"]:::narrow
    odh_dashboard_eval_hub["odh-dashboard-eval-hub\n2 resources"]:::narrow
    odh_dashboard_maas["odh-dashboard-maas\n5 resources"]:::narrow
    odh_dashboard_mlflow["odh-dashboard-mlflow\n3 resources"]:::narrow
    odh_dashboard_model_registry["odh-dashboard-model-registry\n3 resources"]:::narrow
    rhaii_dashboard["rhaii-dashboard\n2 resources"]:::narrow
    rhaii_dashboard_access["rhaii-dashboard-access\n1 resources"]:::narrow
    rhaii_dashboard_gateway_reader["rhaii-dashboard-gateway-reader\n1 resources"]:::narrow
    maas_portal_dashboard_brand["maas-portal-dashboard-brand\n1 resources"]:::narrow
    maas_portal_opendatahub_operator_subscription["maas-portal-opendatahub-operator-subscription\n1 resources"]:::narrow
    maas_portal_rhods_operator_subscription["maas-portal-rhods-operator-subscription\n1 resources"]:::narrow
    odh_dashboard_maas_usage_dashboards["odh-dashboard-maas-usage-dashboards\n1 resources"]:::narrow
    rhaii_dashboard["rhaii-dashboard\n3 resources"]:::narrow
    servingruntimes_config_updater["servingruntimes-config-updater\n2 resources"]:::narrow
    end

    subj_maas_portal["maas-portal\nServiceAccount"]:::subject
    subj_maas_portal -->|binds| maas_portal
    subj_odh_dashboard["odh-dashboard\nServiceAccount"]:::subject
    subj_odh_dashboard -->|binds| odh_dashboard
    subj_odh_dashboard_agent_ops["odh-dashboard-agent-ops\nServiceAccount"]:::subject
    subj_odh_dashboard_agent_ops -->|binds| odh_dashboard_agent_ops
    subj_odh_dashboard -->|binds| system_auth_delegator
    subj_odh_dashboard_automl["odh-dashboard-automl\nServiceAccount"]:::subject
    subj_odh_dashboard_automl -->|binds| odh_dashboard_automl
    subj_odh_dashboard_autorag["odh-dashboard-autorag\nServiceAccount"]:::subject
    subj_odh_dashboard_autorag -->|binds| odh_dashboard_autorag
    subj_odh_dashboard_data_connect_hub_ui["odh-dashboard-data-connect-hub-ui\nServiceAccount"]:::subject
    subj_odh_dashboard_data_connect_hub_ui -->|binds| odh_dashboard_data_connect_hub_ui
    subj_odh_dashboard_data_registry_ui["odh-dashboard-data-registry-ui\nServiceAccount"]:::subject
    subj_odh_dashboard_data_registry_ui -->|binds| odh_dashboard_data_registry_ui
    subj_odh_dashboard_eval_hub["odh-dashboard-eval-hub\nServiceAccount"]:::subject
    subj_odh_dashboard_eval_hub -->|binds| odh_dashboard_eval_hub
    subj_odh_dashboard_gen_ai["odh-dashboard-gen-ai\nServiceAccount"]:::subject
    subj_odh_dashboard_gen_ai -->|binds| odh_dashboard_gen_ai
    subj_odh_dashboard_maas["odh-dashboard-maas\nServiceAccount"]:::subject
    subj_odh_dashboard_maas -->|binds| odh_dashboard_maas
    subj_odh_dashboard_mlflow["odh-dashboard-mlflow\nServiceAccount"]:::subject
    subj_odh_dashboard_mlflow -->|binds| odh_dashboard_mlflow
    subj_odh_dashboard_model_registry["odh-dashboard-model-registry\nServiceAccount"]:::subject
    subj_odh_dashboard_model_registry -->|binds| odh_dashboard_model_registry
    subj_odh_dashboard_notebooks["odh-dashboard-notebooks\nServiceAccount"]:::subject
    subj_odh_dashboard_notebooks -->|binds| odh_dashboard_notebooks
    subj_rhaii_dashboard["rhaii-dashboard\nServiceAccount"]:::subject
    subj_rhaii_dashboard -->|binds| rhaii_dashboard
    subj_system_serviceaccounts["system:serviceaccounts\nGroup"]:::subject
    subj_system_serviceaccounts -->|binds| system_image_puller
    subj_maas_portal -->|binds| maas_portal_dashboard_brand
    subj_maas_portal -->|binds| maas_portal_opendatahub_operator_subscription
    subj_maas_portal -->|binds| maas_portal_rhods_operator_subscription
    subj_odh_dashboard -->|binds| odh_dashboard
    subj_odh_dashboard_maas -->|binds| odh_dashboard_maas_usage_dashboards
    subj_rhaii_dashboard -->|binds| rhaii_dashboard
    subj_system_authenticated["system:authenticated\nGroup"]:::subject
    subj_system_authenticated -->|binds| servingruntimes_config_updater
```

## Bindings

Subject-to-role mappings defining who has access to what.

| Binding | Type | Role | Subject |
|---------|------|------|---------|
| maas-portal | ClusterRoleBinding | maas-portal | ServiceAccount/maas-portal |
| odh-dashboard | ClusterRoleBinding | odh-dashboard | ServiceAccount/odh-dashboard |
| odh-dashboard-agent-ops | ClusterRoleBinding | odh-dashboard-agent-ops | ServiceAccount/odh-dashboard-agent-ops |
| odh-dashboard-auth-delegator | ClusterRoleBinding | system:auth-delegator | ServiceAccount/odh-dashboard |
| odh-dashboard-automl | ClusterRoleBinding | odh-dashboard-automl | ServiceAccount/odh-dashboard-automl |
| odh-dashboard-autorag | ClusterRoleBinding | odh-dashboard-autorag | ServiceAccount/odh-dashboard-autorag |
| odh-dashboard-data-connect-hub-ui | ClusterRoleBinding | odh-dashboard-data-connect-hub-ui | ServiceAccount/odh-dashboard-data-connect-hub-ui |
| odh-dashboard-data-registry-ui | ClusterRoleBinding | odh-dashboard-data-registry-ui | ServiceAccount/odh-dashboard-data-registry-ui |
| odh-dashboard-eval-hub | ClusterRoleBinding | odh-dashboard-eval-hub | ServiceAccount/odh-dashboard-eval-hub |
| odh-dashboard-gen-ai | ClusterRoleBinding | odh-dashboard-gen-ai | ServiceAccount/odh-dashboard-gen-ai |
| odh-dashboard-maas | ClusterRoleBinding | odh-dashboard-maas | ServiceAccount/odh-dashboard-maas |
| odh-dashboard-mlflow | ClusterRoleBinding | odh-dashboard-mlflow | ServiceAccount/odh-dashboard-mlflow |
| odh-dashboard-model-registry | ClusterRoleBinding | odh-dashboard-model-registry | ServiceAccount/odh-dashboard-model-registry |
| odh-dashboard-notebooks | ClusterRoleBinding | odh-dashboard-notebooks | ServiceAccount/odh-dashboard-notebooks |
| rhaii-dashboard | ClusterRoleBinding | rhaii-dashboard | ServiceAccount/rhaii-dashboard |
| cluster-image-pullers | RoleBinding | system:image-puller | Group/system:serviceaccounts |
| maas-portal-dashboard-brand | RoleBinding | maas-portal-dashboard-brand | ServiceAccount/maas-portal |
| maas-portal-opendatahub-operator-subscription | RoleBinding | maas-portal-opendatahub-operator-subscription | ServiceAccount/maas-portal |
| maas-portal-rhods-operator-subscription | RoleBinding | maas-portal-rhods-operator-subscription | ServiceAccount/maas-portal |
| odh-dashboard | RoleBinding | odh-dashboard | ServiceAccount/odh-dashboard |
| odh-dashboard-maas-usage-dashboards | RoleBinding | odh-dashboard-maas-usage-dashboards | ServiceAccount/odh-dashboard-maas |
| rhaii-dashboard | RoleBinding | rhaii-dashboard | ServiceAccount/rhaii-dashboard |
| servingruntimes-config-updater | RoleBinding | servingruntimes-config-updater | Group/system:authenticated |

## Role Details

Per-rule breakdown of API groups, resources, and verbs for each role.

| Role | Kind | API Groups | Resources | Verbs |
|------|------|------------|-----------|-------|
| maas-portal | ClusterRole |  | datascienceclusters | get, list |
| maas-portal | ClusterRole |  | ingresses | get |
| maas-portal | ClusterRole |  | apiservers | get |
| odh-dashboard | ClusterRole |  | nodes | get, list |
| odh-dashboard | ClusterRole |  | machineautoscalers, machinesets | get, list |
| odh-dashboard | ClusterRole |  | clusterversions, ingresses | get, watch, list |
| odh-dashboard | ClusterRole |  | apiservers | get |
| odh-dashboard | ClusterRole |  | clusterserviceversions, subscriptions | get, list, watch |
| odh-dashboard | ClusterRole |  | clusterextensions | get, list, watch |
| odh-dashboard | ClusterRole |  | imagestreams/layers | get |
| odh-dashboard | ClusterRole |  | routes | get, list, watch |
| odh-dashboard | ClusterRole |  | consolelinks | get, list, watch |
| odh-dashboard | ClusterRole |  | consoles | get, list, watch |
| odh-dashboard | ClusterRole |  | rhmis | get, watch, list |
| odh-dashboard | ClusterRole |  | groups | get, list, watch |
| odh-dashboard | ClusterRole |  | users | get, list, watch |
| odh-dashboard | ClusterRole |  | pods, serviceaccounts, services | get, list, watch |
| odh-dashboard | ClusterRole |  | namespaces | get, patch |
| odh-dashboard | ClusterRole |  | rolebindings, roles | list, get, create, patch, delete |
| odh-dashboard | ClusterRole |  | events | get, list, watch |
| odh-dashboard | ClusterRole |  | events | get, list, watch |
| odh-dashboard | ClusterRole |  | notebooks | get, list, watch, create, update, patch, delete |
| odh-dashboard | ClusterRole |  | datascienceclusters | list, watch, get |
| odh-dashboard | ClusterRole |  | dscinitializations | list, watch, get |
| odh-dashboard | ClusterRole |  | aihubs | get |
| odh-dashboard | ClusterRole |  | inferenceservices | get, list, watch |
| odh-dashboard | ClusterRole |  | modelregistries | get, list, watch, create, update, patch, delete |
| odh-dashboard | ClusterRole |  | endpoints | get |
| odh-dashboard | ClusterRole |  | auths | get |
| odh-dashboard | ClusterRole |  | featurestores | get, list, watch |
| odh-dashboard | ClusterRole |  | mlflows | get, list, watch |
| odh-dashboard | ClusterRole |  | tokenreviews | create |
| odh-dashboard | ClusterRole |  | subjectaccessreviews | create |
| odh-dashboard-agent-ops | ClusterRole |  | sandboxes | get, list, patch |
| odh-dashboard-agent-ops | ClusterRole |  | routes | get, list |
| odh-dashboard-agent-ops | ClusterRole |  | mcpserverregistrations | get, list |
| odh-dashboard-agent-ops | ClusterRole |  | apiservers | get |
| odh-dashboard-agent-ops | ClusterRole |  | subjectaccessreviews | create |
| odh-dashboard-automl | ClusterRole |  | apiservers | get |
| odh-dashboard-automl | ClusterRole |  | subjectaccessreviews | create |
| odh-dashboard-autorag | ClusterRole |  | apiservers | get |
| odh-dashboard-autorag | ClusterRole |  | subjectaccessreviews | create |
| odh-dashboard-autorag | ClusterRole |  | secrets | get |
| odh-dashboard-autorag | ClusterRole |  | configmaps | get, update |
| odh-dashboard-data-connect-hub-ui | ClusterRole |  | configmaps | get, list, watch |
| odh-dashboard-data-connect-hub-ui | ClusterRole |  | apiservers | get |
| odh-dashboard-data-connect-hub-ui | ClusterRole |  | subjectaccessreviews | create |
| odh-dashboard-data-registry-ui | ClusterRole |  | configmaps | get, list, watch |
| odh-dashboard-data-registry-ui | ClusterRole |  | apiservers | get |
| odh-dashboard-eval-hub | ClusterRole |  | apiservers | get |
| odh-dashboard-eval-hub | ClusterRole |  | subjectaccessreviews | create |
| odh-dashboard-gen-ai | ClusterRole |  | mlflows | get, list, watch |
| odh-dashboard-gen-ai | ClusterRole |  | ingresses | get, list, watch |
| odh-dashboard-gen-ai | ClusterRole |  | apiservers | get |
| odh-dashboard-gen-ai | ClusterRole |  | secrets | get |
| odh-dashboard-gen-ai | ClusterRole |  | opentelemetrycollectors | get, list, create, update, delete |
| odh-dashboard-gen-ai | ClusterRole |  | subjectaccessreviews | create |
| odh-dashboard-gen-ai | ClusterRole |  | secrets, services, persistentvolumeclaims, configmaps | create |
| odh-dashboard-gen-ai | ClusterRole |  | secrets, services, persistentvolumeclaims, configmaps | get, update, delete |
| odh-dashboard-gen-ai | ClusterRole |  | deployments | create |
| odh-dashboard-gen-ai | ClusterRole |  | deployments | get, update, delete |
| odh-dashboard-gen-ai | ClusterRole |  | networkpolicies | create |
| odh-dashboard-gen-ai | ClusterRole |  | networkpolicies | get, update, delete |
| odh-dashboard-gen-ai | ClusterRole |  | storageclasses | list |
| odh-dashboard-maas | ClusterRole |  | aitenants | get, list, watch |
| odh-dashboard-maas | ClusterRole |  | datascienceclusters | list |
| odh-dashboard-maas | ClusterRole |  | ingresses | get, list, watch |
| odh-dashboard-maas | ClusterRole |  | apiservers | get |
| odh-dashboard-maas | ClusterRole |  | subjectaccessreviews | create |
| odh-dashboard-mlflow | ClusterRole |  | mlflows | get, list, watch |
| odh-dashboard-mlflow | ClusterRole |  | apiservers | get |
| odh-dashboard-mlflow | ClusterRole |  | subjectaccessreviews | create |
| odh-dashboard-model-registry | ClusterRole |  | apiservers | get |
| odh-dashboard-model-registry | ClusterRole |  | subjectaccessreviews | create |
| odh-dashboard-model-registry | ClusterRole |  | mcplifecycleoperators | get |
| odh-dashboard-notebooks | ClusterRole |  | namespaces, configmaps, pods, persistentvolumes | get, list, watch |
| odh-dashboard-notebooks | ClusterRole |  | secrets | get, list, watch, create, update, patch, delete |
| odh-dashboard-notebooks | ClusterRole |  | persistentvolumeclaims | get, list, watch, create, delete |
| odh-dashboard-notebooks | ClusterRole |  | storageclasses | get, list, watch |
| odh-dashboard-notebooks | ClusterRole |  | workspaces, workspacekinds | get, list, watch, create, update, patch, delete |
| odh-dashboard-notebooks | ClusterRole |  | subjectaccessreviews | create |
| odh-dashboard-notebooks | ClusterRole |  | tokenreviews | create |
| odh-dashboard-notebooks | ClusterRole |  | apiservers | get |
| odh-dashboard-notebooks | ClusterRole |  | apiservers | list, watch |
| rhaii-dashboard | ClusterRole |  | tokenreviews | create |
| rhaii-dashboard | ClusterRole |  | subjectaccessreviews | create |
| rhaii-dashboard-access | ClusterRole |  | rhaii-dashboard-access | list |
| rhaii-dashboard-gateway-reader | ClusterRole |  | gateways | list |
| maas-portal-dashboard-brand | Role |  | configmaps | get |
| maas-portal-opendatahub-operator-subscription | Role |  | subscriptions | get |
| maas-portal-rhods-operator-subscription | Role |  | subscriptions | get |
| odh-dashboard | Role |  | acceleratorprofiles | create, get, list, update, patch, delete |
| odh-dashboard | Role |  | routes | get, list, watch |
| odh-dashboard | Role |  | cronjobs | get, update, delete |
| odh-dashboard | Role |  | imagestreams | create, get, list, update, patch, delete |
| odh-dashboard | Role |  | builds, buildconfigs | list |
| odh-dashboard | Role |  | deployments | patch, update |
| odh-dashboard | Role |  | deploymentconfigs, deploymentconfigs/instantiate | get, list, watch, create, update, patch, delete |
| odh-dashboard | Role |  | odhdashboardconfigs | get, list, watch, create, update, patch, delete |
| odh-dashboard | Role |  | notebooks | get, list, watch, create, update, patch, delete |
| odh-dashboard | Role |  | odhapplications | get, list |
| odh-dashboard | Role |  | odhdocuments | get, list |
| odh-dashboard | Role |  | odhquickstarts | get, list |
| odh-dashboard | Role |  | templates | get, list, watch, create, update, patch, delete |
| odh-dashboard | Role |  | servingruntimes | get, list, watch, create, update, patch, delete |
| odh-dashboard | Role |  | accounts | get, list, watch, create, update, patch, delete |
| odh-dashboard | Role |  | configmaps | get, list, create, update, patch, delete |
| odh-dashboard | Role |  | secrets | get, create, update |
| odh-dashboard-maas-usage-dashboards | Role |  | persesdashboards | get |
| rhaii-dashboard | Role |  | configmaps | get, list |
| rhaii-dashboard | Role |  | odhdashboardconfigs | get |
| rhaii-dashboard | Role |  | odhapplications | list |
| servingruntimes-config-updater | Role |  | templates | get, list, watch |
| servingruntimes-config-updater | Role |  | odhdashboardconfigs | get, list |

