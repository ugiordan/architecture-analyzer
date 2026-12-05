# RBAC Surface

125 cluster roles across the platform.

## Permission Scope by Component

How many distinct Kubernetes resource types can each component's most powerful ClusterRole access? A wider scope means the component can read/write more types of resources, which increases its blast radius if compromised. Color: 🔴 wide (>30 types), 🟠 medium (10-30), 🟢 narrow (<10).

<div markdown class="bar-chart-container" style="margin: 1em 0; padding: 1em; border: 1px solid var(--md-default-fg-color--lightest); border-radius: 8px;">

**Widest Role Scope (resource types)**

<div style="display: flex; flex-direction: column; gap: 6px;">
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">argo-workflows</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 9%; background: #f39c12; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">21</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">codeflare-operator</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 14%; background: #e74c3c; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">34</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">data-science-pipelines</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 5%; background: #f39c12; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">13</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">data-science-pipelines-operator</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 36%; background: #e74c3c; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">82</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">kserve</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 17%; background: #e74c3c; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">40</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">kserve-autogluon-server</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 18%; background: #e74c3c; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">42</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">mcp-lifecycle-module-operator</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 16%; background: #e74c3c; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">38</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">mlflow-operator</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 10%; background: #f39c12; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">23</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">model-registry</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 2%; background: #27ae60; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">3</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">model-registry-operator</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 12%; background: #f39c12; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">29</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">odh-dashboard</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 16%; background: #e74c3c; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">37</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">odh-model-controller</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 19%; background: #e74c3c; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">45</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">ogx-k8s-operator</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 7%; background: #f39c12; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">18</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">opendatahub-operator</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 100%; background: #e74c3c; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">227</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">spark-operator</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 7%; background: #f39c12; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">17</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">trainer</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 11%; background: #f39c12; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">25</span>
</div>
<div style="display: flex; align-items: center; gap: 8px;">
  <span style="min-width: 220px; text-align: right; font-size: 0.85em; white-space: nowrap;">trainer-operator</span>
  <div style="flex: 1; background: var(--md-default-fg-color--lightest); border-radius: 4px; height: 22px; position: relative;">
    <div style="width: 23%; background: #e74c3c; height: 100%; border-radius: 4px; min-width: 20px;"></div>
  </div>
  <span style="min-width: 30px; font-size: 0.85em; font-weight: 600;">53</span>
</div>
</div>
</div>

## RBAC Binding Graph

Subject-to-role bindings across all platform components. Edge direction shows who has access to what.

*61 bindings total. Showing the first 50.*

```mermaid
graph LR
    classDef role fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef subject fill:#3498db,stroke:#2980b9,color:#fff

    sa_argo["argo\nServiceAccount"]:::subject
    role_argo_cluster_role["argo-cluster-role"]:::role
    sa_argo -->|argo-workflows| role_argo_cluster_role
    sa_argo_server["argo-server\nServiceAccount"]:::subject
    role_argo_server_cluster_role["argo-server-cluster-role"]:::role
    sa_argo_server -->|argo-workflows| role_argo_server_cluster_role
    sa_controller_manager["controller-manager\nServiceAccount"]:::subject
    role_manager_role["manager-role"]:::role
    sa_controller_manager -->|codeflare-operator| role_manager_role
    role_manager_argo_role["manager-argo-role"]:::role
    sa_controller_manager -->|data-science-pipelines-operator| role_manager_argo_role
    sa_controller_manager -->|data-science-pipelines-operator| role_manager_role
    sa_kubeflow_pipelines_cache["kubeflow-pipelines-cache\nServiceAccount"]:::subject
    role_kubeflow_pipelines_cache_role["kubeflow-pipelines-cache-role"]:::role
    sa_kubeflow_pipelines_cache -->|data-science-pipelines| role_kubeflow_pipelines_cache_role
    sa_kubeflow_pipelines_cache_deployer_sa["kubeflow-pipelines-cache-deployer-sa\nServiceAccount"]:::subject
    role_kubeflow_pipelines_cache_deployer_clusterrole["kubeflow-pipelines-cache-deployer-clusterrole"]:::role
    sa_kubeflow_pipelines_cache_deployer_sa -->|data-science-pipelines| role_kubeflow_pipelines_cache_deployer_clusterrole
    sa_kubeflow_pipelines_metadata_writer["kubeflow-pipelines-metadata-writer\nServiceAccount"]:::subject
    role_kubeflow_pipelines_metadata_writer_role["kubeflow-pipelines-metadata-writer-role"]:::role
    sa_kubeflow_pipelines_metadata_writer -->|data-science-pipelines| role_kubeflow_pipelines_metadata_writer_role
    sa_meta_controller_service["meta-controller-service\nServiceAccount"]:::subject
    role_kubeflow_metacontroller["kubeflow-metacontroller"]:::role
    sa_meta_controller_service -->|data-science-pipelines| role_kubeflow_metacontroller
    sa_ml_pipeline["ml-pipeline\nServiceAccount"]:::subject
    role_ml_pipeline["ml-pipeline"]:::role
    sa_ml_pipeline -->|data-science-pipelines| role_ml_pipeline
    sa_ml_pipeline_persistenceagent["ml-pipeline-persistenceagent\nServiceAccount"]:::subject
    role_ml_pipeline_persistenceagent_role["ml-pipeline-persistenceagent-role"]:::role
    sa_ml_pipeline_persistenceagent -->|data-science-pipelines| role_ml_pipeline_persistenceagent_role
    sa_ml_pipeline_scheduledworkflow["ml-pipeline-scheduledworkflow\nServiceAccount"]:::subject
    role_ml_pipeline_scheduledworkflow_role["ml-pipeline-scheduledworkflow-role"]:::role
    sa_ml_pipeline_scheduledworkflow -->|data-science-pipelines| role_ml_pipeline_scheduledworkflow_role
    sa_ml_pipeline_ui["ml-pipeline-ui\nServiceAccount"]:::subject
    role_ml_pipeline_ui["ml-pipeline-ui"]:::role
    sa_ml_pipeline_ui -->|data-science-pipelines| role_ml_pipeline_ui
    sa_ml_pipeline_viewer_crd_service_account["ml-pipeline-viewer-crd-service-account\nServiceAccount"]:::subject
    role_ml_pipeline_viewer_controller_role["ml-pipeline-viewer-controller-role"]:::role
    sa_ml_pipeline_viewer_crd_service_account -->|data-science-pipelines| role_ml_pipeline_viewer_controller_role
    sa_kserve_controller_manager["kserve-controller-manager\nServiceAccount"]:::subject
    role_kserve_manager_role["kserve-manager-role"]:::role
    sa_kserve_controller_manager -->|kserve-autogluon-server| role_kserve_manager_role
    role_kserve_proxy_role["kserve-proxy-role"]:::role
    sa_kserve_controller_manager -->|kserve-autogluon-server| role_kserve_proxy_role
    sa_kserve_controller_manager -->|kserve| role_kserve_manager_role
    sa_kserve_controller_manager -->|kserve| role_kserve_proxy_role
    role_mcp_lifecycle_module_operator_manager_role["mcp-lifecycle-module-operator-manager-role"]:::role
    sa_controller_manager -->|mcp-lifecycle-module-operator| role_mcp_lifecycle_module_operator_manager_role
    sa_controller_manager -->|mlflow-operator| role_manager_role
    role_metrics_auth_role["metrics-auth-role"]:::role
    sa_controller_manager -->|mlflow-operator| role_metrics_auth_role
    sa_controller_manager -->|model-registry-operator| role_manager_role
    sa_controller_manager -->|model-registry-operator| role_metrics_auth_role
    sa_controller_manager -->|model-registry| role_metrics_auth_role
    sa_model_registry_ui["model-registry-ui\nServiceAccount"]:::subject
    role_model_registry_create_sars["model-registry-create-sars"]:::role
    sa_model_registry_ui -->|model-registry| role_model_registry_create_sars
    role_model_registry_manager_role["model-registry-manager-role"]:::role
    sa_controller_manager -->|model-registry| role_model_registry_manager_role
    role_model_registry_retrieve_clusterrolebindings["model-registry-retrieve-clusterrolebindings"]:::role
    sa_model_registry_ui -->|model-registry| role_model_registry_retrieve_clusterrolebindings
    role_model_registry_ui_services_reader["model-registry-ui-services-reader"]:::role
    sa_model_registry_ui -->|model-registry| role_model_registry_ui_services_reader
    sa_maas_portal["maas-portal\nServiceAccount"]:::subject
    role_maas_portal["maas-portal"]:::role
    sa_maas_portal -->|odh-dashboard| role_maas_portal
    sa_odh_dashboard["odh-dashboard\nServiceAccount"]:::subject
    role_odh_dashboard["odh-dashboard"]:::role
    sa_odh_dashboard -->|odh-dashboard| role_odh_dashboard
    sa_odh_dashboard_agent_ops["odh-dashboard-agent-ops\nServiceAccount"]:::subject
    role_odh_dashboard_agent_ops["odh-dashboard-agent-ops"]:::role
    sa_odh_dashboard_agent_ops -->|odh-dashboard| role_odh_dashboard_agent_ops
    role_system_auth_delegator["system:auth-delegator"]:::role
    sa_odh_dashboard -->|odh-dashboard| role_system_auth_delegator
    sa_odh_dashboard_automl["odh-dashboard-automl\nServiceAccount"]:::subject
    role_odh_dashboard_automl["odh-dashboard-automl"]:::role
    sa_odh_dashboard_automl -->|odh-dashboard| role_odh_dashboard_automl
    sa_odh_dashboard_autorag["odh-dashboard-autorag\nServiceAccount"]:::subject
    role_odh_dashboard_autorag["odh-dashboard-autorag"]:::role
    sa_odh_dashboard_autorag -->|odh-dashboard| role_odh_dashboard_autorag
    sa_odh_dashboard_data_connect_hub_ui["odh-dashboard-data-connect-hub-ui\nServiceAccount"]:::subject
    role_odh_dashboard_data_connect_hub_ui["odh-dashboard-data-connect-hub-ui"]:::role
    sa_odh_dashboard_data_connect_hub_ui -->|odh-dashboard| role_odh_dashboard_data_connect_hub_ui
    sa_odh_dashboard_data_registry_ui["odh-dashboard-data-registry-ui\nServiceAccount"]:::subject
    role_odh_dashboard_data_registry_ui["odh-dashboard-data-registry-ui"]:::role
    sa_odh_dashboard_data_registry_ui -->|odh-dashboard| role_odh_dashboard_data_registry_ui
    sa_odh_dashboard_eval_hub["odh-dashboard-eval-hub\nServiceAccount"]:::subject
    role_odh_dashboard_eval_hub["odh-dashboard-eval-hub"]:::role
    sa_odh_dashboard_eval_hub -->|odh-dashboard| role_odh_dashboard_eval_hub
    sa_odh_dashboard_gen_ai["odh-dashboard-gen-ai\nServiceAccount"]:::subject
    role_odh_dashboard_gen_ai["odh-dashboard-gen-ai"]:::role
    sa_odh_dashboard_gen_ai -->|odh-dashboard| role_odh_dashboard_gen_ai
    sa_odh_dashboard_maas["odh-dashboard-maas\nServiceAccount"]:::subject
    role_odh_dashboard_maas["odh-dashboard-maas"]:::role
    sa_odh_dashboard_maas -->|odh-dashboard| role_odh_dashboard_maas
    sa_odh_dashboard_mlflow["odh-dashboard-mlflow\nServiceAccount"]:::subject
    role_odh_dashboard_mlflow["odh-dashboard-mlflow"]:::role
    sa_odh_dashboard_mlflow -->|odh-dashboard| role_odh_dashboard_mlflow
    sa_odh_dashboard_model_registry["odh-dashboard-model-registry\nServiceAccount"]:::subject
    role_odh_dashboard_model_registry["odh-dashboard-model-registry"]:::role
    sa_odh_dashboard_model_registry -->|odh-dashboard| role_odh_dashboard_model_registry
    sa_odh_dashboard_notebooks["odh-dashboard-notebooks\nServiceAccount"]:::subject
    role_odh_dashboard_notebooks["odh-dashboard-notebooks"]:::role
    sa_odh_dashboard_notebooks -->|odh-dashboard| role_odh_dashboard_notebooks
    sa_rhaii_dashboard["rhaii-dashboard\nServiceAccount"]:::subject
    role_rhaii_dashboard["rhaii-dashboard"]:::role
    sa_rhaii_dashboard -->|odh-dashboard| role_rhaii_dashboard
    sa_controller_manager -->|odh-model-controller| role_metrics_auth_role
    sa_odh_model_controller["odh-model-controller\nServiceAccount"]:::subject
    role_odh_model_controller_role["odh-model-controller-role"]:::role
    sa_odh_model_controller -->|odh-model-controller| role_odh_model_controller_role
    role_proxy_role["proxy-role"]:::role
    sa_odh_model_controller -->|odh-model-controller| role_proxy_role
    sa_controller_manager -->|ogx-k8s-operator| role_manager_role
    sa_controller_manager -->|ogx-k8s-operator| role_proxy_role
    role_controller_manager_role["controller-manager-role"]:::role
    sa_controller_manager -->|opendatahub-operator| role_controller_manager_role
    sa_spark_operator_controller["spark-operator-controller\nServiceAccount"]:::subject
    role_spark_operator_controller["spark-operator-controller"]:::role
    sa_spark_operator_controller -->|spark-operator| role_spark_operator_controller
```

## Roles by Component

| Component | Roles | Widest Role | Resources | Scope |
|-----------|-------|-------------|-----------|-------|
| argo-workflows | 5 | argo-cluster-role | 21 | medium |
| codeflare-operator | 3 | manager-role | 34 | **wide** |
| data-science-pipelines | 13 | aggregate-to-kubeflow-pipelines-edit | 13 | medium |
| data-science-pipelines-operator | 4 | manager-role | 82 | **wide** |
| kserve | 3 | kserve-manager-role | 40 | **wide** |
| kserve-autogluon-server | 2 | kserve-manager-role | 42 | **wide** |
| mcp-lifecycle-module-operator | 1 | manager-role | 38 | **wide** |
| mlflow-operator | 6 | manager-role | 23 | medium |
| model-registry | 6 | model-registry-manager-role | 3 | narrow |
| model-registry-operator | 6 | manager-role | 29 | medium |
| odh-dashboard | 16 | odh-dashboard | 37 | **wide** |
| odh-model-controller | 7 | odh-model-controller-role | 45 | **wide** |
| ogx-k8s-operator | 5 | manager-role | 18 | medium |
| opendatahub-operator | 16 | controller-manager-role | 227 | **wide** |
| spark-operator | 6 | spark-operator-controller | 17 | medium |
| trainer | 11 | kubeflow-trainer-controller-manager | 25 | medium |
| trainer-operator | 15 | manager-role | 53 | **wide** |

