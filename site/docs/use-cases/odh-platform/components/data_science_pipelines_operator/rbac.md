# data-science-pipelines-operator: RBAC

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

ServiceAccount bindings, roles, and resource permissions.

## RBAC Overview

This component defines a large RBAC surface (253 diagram lines). The graph below groups roles by permission scope.

```mermaid
graph LR
    classDef wide fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef medium fill:#f39c12,stroke:#d68910,color:#fff
    classDef narrow fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef subject fill:#3498db,stroke:#2980b9,color:#fff

    subgraph wide["Wide Scope (>30 resources)"]
    manager_role["manager-role\n82 resources"]:::wide
    end
    subgraph med["Medium Scope (10-30)"]
    manager_argo_role["manager-argo-role\n22 resources"]:::medium
    end
    subgraph nar["Narrow Scope (<10)"]
    aggregate_dspa_admin_edit["aggregate-dspa-admin-edit\n4 resources"]:::narrow
    aggregate_dspa_admin_view["aggregate-dspa-admin-view\n4 resources"]:::narrow
    leader_election_role["leader-election-role\n3 resources"]:::narrow
    prometheusrule_manager_role["prometheusrule-manager-role\n1 resources"]:::narrow
    end

    subj_controller_manager["controller-manager\nServiceAccount"]:::subject
    subj_controller_manager -->|binds| manager_argo_role
    subj_controller_manager -->|binds| manager_role
    subj_controller_manager -->|binds| leader_election_role
    subj_controller_manager -->|binds| prometheusrule_manager_role
```

## Bindings

Subject-to-role mappings defining who has access to what.

| Binding | Type | Role | Subject |
|---------|------|------|---------|
| manager-argo-rolebinding | ClusterRoleBinding | manager-argo-role | ServiceAccount/controller-manager |
| manager-rolebinding | ClusterRoleBinding | manager-role | ServiceAccount/controller-manager |
| leader-election-rolebinding | RoleBinding | leader-election-role | ServiceAccount/controller-manager |
| prometheusrule-manager-rolebinding | RoleBinding | prometheusrule-manager-role | ServiceAccount/controller-manager |

## Role Details

Per-rule breakdown of API groups, resources, and verbs for each role.

| Role | Kind | API Groups | Resources | Verbs |
|------|------|------------|-----------|-------|
| aggregate-dspa-admin-edit | ClusterRole |  | datasciencepipelinesapplications, datasciencepipelinesapplications/api | get, list, watch, create, update, patch, delete |
| aggregate-dspa-admin-edit | ClusterRole |  | pipelines, pipelineversions | get, list, watch, create, update, patch, delete |
| aggregate-dspa-admin-view | ClusterRole |  | datasciencepipelinesapplications, datasciencepipelinesapplications/api | get, list, watch |
| aggregate-dspa-admin-view | ClusterRole |  | pipelines, pipelineversions | get, list, watch |
| manager-argo-role | ClusterRole |  | leases | create, get, update |
| manager-argo-role | ClusterRole |  | pods, pods/exec | create, get, list, watch, update, patch, delete |
| manager-argo-role | ClusterRole |  | configmaps | get, watch, list |
| manager-argo-role | ClusterRole |  | persistentvolumeclaims, persistentvolumeclaims/finalizers | create, update, delete, get |
| manager-argo-role | ClusterRole |  | workflows, workflows/finalizers, workflowtasksets, workflowtasksets/finalizers, workflowartifactgctasks, workflowartifactgctasks/finalizers | get, list, watch, update, patch, delete, create |
| manager-argo-role | ClusterRole |  | workflowtemplates, workflowtemplates/finalizers | get, list, watch |
| manager-argo-role | ClusterRole |  | serviceaccounts | get, list |
| manager-argo-role | ClusterRole |  | workflowtaskresults | list, watch, deletecollection |
| manager-argo-role | ClusterRole |  | serviceaccounts | get, list |
| manager-argo-role | ClusterRole |  | secrets | get |
| manager-argo-role | ClusterRole |  | cronworkflows, cronworkflows/finalizers | get, list, watch, update, patch, delete |
| manager-argo-role | ClusterRole |  | events | create, patch |
| manager-argo-role | ClusterRole |  | poddisruptionbudgets | create, get, delete |
| manager-role | ClusterRole |  |  | get |
| manager-role | ClusterRole |  | configmaps, persistentvolumeclaims, pods, pods/exec, pods/log, serviceaccounts, services | create, delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | events | create, list, patch |
| manager-role | ClusterRole |  | namespaces | get, list, watch |
| manager-role | ClusterRole |  | secrets | create, delete, get, list, update, watch |
| manager-role | ClusterRole |  | deployments, deployments/finalizers, replicasets | create, delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | mutatingwebhookconfigurations, validatingwebhookconfigurations | create |
| manager-role | ClusterRole |  | mutatingwebhookconfigurations, validatingwebhookconfigurations | delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | customresourcedefinitions | get, list, patch, update, watch |
| manager-role | ClusterRole |  | customresourcedefinitions | list, watch |
| manager-role | ClusterRole |  | deployments | create, delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | clusterworkflowtemplates, clusterworkflowtemplates/finalizers, cronworkflows, cronworkflows/finalizers, workfloweventbindings, workfloweventbindings/finalizers, workflows, workflows/finalizers, workflowtaskresults, workflowtaskresults/finalizers, workflowtasksets, workflowtasksets/finalizers, workflowtemplates, workflowtemplates/finalizers | create, delete, deletecollection, get, list, patch, update, watch |
| manager-role | ClusterRole |  | workflowartifactgctasks, workflowartifactgctasks/finalizers | create, delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | tokenreviews | create |
| manager-role | ClusterRole |  | subjectaccessreviews | create |
| manager-role | ClusterRole |  | jobs | create, delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | aipipelines | get, list, patch, update, watch |
| manager-role | ClusterRole |  | aipipelines/finalizers | update |
| manager-role | ClusterRole |  | aipipelines/status | get, patch, update |
| manager-role | ClusterRole |  | datasciencepipelines | delete, get |
| manager-role | ClusterRole |  | apiservers | get, list, watch |
| manager-role | ClusterRole |  | datasciencepipelinesapplications | delete, get, list, update, watch |
| manager-role | ClusterRole |  | datasciencepipelinesapplications/api | create, delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | datasciencepipelinesapplications/finalizers, datasciencepipelinesapplications/status | update |
| manager-role | ClusterRole |  | datasciencepipelinesapplications/metrics | get |
| manager-role | ClusterRole |  | imagestreamtags | get |
| manager-role | ClusterRole |  | scheduledworkflows, scheduledworkflows/finalizers | create, delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | experiments, runs | create, get, list, update |
| manager-role | ClusterRole |  | mlflows | get, list, watch |
| manager-role | ClusterRole |  | servicemonitors | create, delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | prometheusrules | get, patch, update |
| manager-role | ClusterRole |  | ingresses | get, list |
| manager-role | ClusterRole |  | networkpolicies | create, delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | pipelines, pipelines/finalizers, pipelineversions, pipelineversions/finalizers, pipelineversions/status | create, delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | rayclusters, rayjobs, rayservices | create, delete, get, list, patch |
| manager-role | ClusterRole |  | clusterrolebindings | create, delete, get, list, update, watch |
| manager-role | ClusterRole |  | clusterrolebindings, rolebindings, roles | delete, get, update |
| manager-role | ClusterRole |  | clusterroles | create, list, watch |
| manager-role | ClusterRole |  | clusterroles | delete, get, update |
| manager-role | ClusterRole |  | clusterroles | delete, get, update |
| manager-role | ClusterRole |  | rolebindings, roles | create, delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | routes | create, delete, get, list, patch, update, watch |
| manager-role | ClusterRole |  | inferenceservices | create, delete, get, list, patch |
| manager-role | ClusterRole |  | volumesnapshots | create, delete, get |
| manager-role | ClusterRole |  | appwrappers, appwrappers/finalizers, appwrappers/status | create, delete, deletecollection, get, list, patch, update, watch |
| leader-election-role | Role |  | configmaps | get, list, watch, create, update, patch, delete |
| leader-election-role | Role |  | leases | get, list, watch, create, update, patch, delete |
| leader-election-role | Role |  | events | create, patch |
| prometheusrule-manager-role | Role |  | prometheusrules | create |

