# odh-dashboard: Dataflow

[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Cache](cache.md) · [Dataflow](dataflow.md)

## Controller Watches

Kubernetes resources this controller monitors for changes. Each watch triggers reconciliation when the watched resource is created, updated, or deleted.

No controller watches found in analyzed sources.

## Reconciliation Flow

How the controller interacts with the Kubernetes API during reconciliation.

```mermaid
sequenceDiagram
    %% Static dataflow for odh-dashboard

    participant KubernetesAPI as Kubernetes API
    participant agent_ops_ui as agent-ops-ui
    participant automl_ui as automl-ui
    participant autorag_ui as autorag-ui
    participant dashboard_operator as dashboard-operator
    participant data_connect_hub_ui as data-connect-hub-ui
    participant data_registry_ui as data-registry-ui
    participant eval_hub_ui as eval-hub-ui
    participant gen_ai_ui as gen-ai-ui
    participant maas_portal as maas-portal
    participant maas_ui as maas-ui
    participant mlflow_ui as mlflow-ui
    participant model_registry_ui as model-registry-ui
    participant notebooks_ui as notebooks-ui
    participant odh_dashboard as odh-dashboard
    participant rhaii_dashboard as rhaii-dashboard


    Note over agent_ops_ui: Exposed Services
    Note right of agent_ops_ui: maas-portal:8443/TCP [portal-ui]
    Note right of agent_ops_ui: odh-dashboard:8443/TCP [dashboard-ui]
    Note right of agent_ops_ui: odh-dashboard:8943/TCP [core-bff]
    Note right of agent_ops_ui: odh-dashboard-agent-ops-ui:8843/TCP [agent-ops-ui]
    Note right of agent_ops_ui: odh-dashboard-automl-ui:8643/TCP [automl-ui]
    Note right of agent_ops_ui: odh-dashboard-autorag-ui:8743/TCP [autorag-ui]
    Note right of agent_ops_ui: odh-dashboard-data-connect-hub-ui:9243/TCP [dch-ui]
    Note right of agent_ops_ui: odh-dashboard-data-registry-ui:9143/TCP [data-registry-ui]
    Note right of agent_ops_ui: odh-dashboard-eval-hub-ui:8543/TCP [eval-hub-ui]
    Note right of agent_ops_ui: odh-dashboard-gen-ai-ui:8143/TCP [gen-ai-ui]
    Note right of agent_ops_ui: odh-dashboard-maas-ui:8243/TCP [maas-ui]
    Note right of agent_ops_ui: odh-dashboard-mlflow-ui:8343/TCP [mlflow-ui]
    Note right of agent_ops_ui: odh-dashboard-model-registry-ui:8043/TCP [mr-ui]
    Note right of agent_ops_ui: odh-dashboard-notebooks-ui:9043/TCP [notebooks-ui]
    Note right of agent_ops_ui: rhaii-dashboard:8443/TCP [dashboard]
```

### Webhooks

| Name | Type | Path | Failure Policy | Service | Overlays | Enable Condition | Sources |
|------|------|------|----------------|---------|----------|------------------|----------|
| validate.dashboards.components.platform.opendatahub.io | validating | /validate-dashboard | Fail | system/dashboard-operator-webhook-service |  |  | [`dashboard-operator/config/webhook/webhook.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/dashboard-operator/config/webhook/webhook.yaml) |

### HTTP Endpoints

| Method | Path | Source |
|--------|------|--------|
| * | / | [`distributions/core-bff/bff/internal/api/routes_branding.go:53`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/distributions/core-bff/bff/internal/api/routes_branding.go#L53) |
| * | / | [`distributions/core-bff/bff/internal/api/routes.go:151`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/distributions/core-bff/bff/internal/api/routes.go#L151) |
| * | / | [`packages/notebooks/upstream/workspaces/backend/api/app.go:152`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/api/app.go#L152) |
| GET | /api/v1/admin-subscriptions | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/all-groups | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/all-maas-models | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/all-policies | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/all-subscriptions | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/api-keys | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/api-keys-config | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/api-keys/bulk-revoke | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/api-keys/search | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/api-keys/search/tenant | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| DELETE | /api/v1/api-keys/{id} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/api-keys/{id} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| DELETE | /api/v1/delete-policy/{name} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/externalmodel | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/externalmodel | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| DELETE | /api/v1/externalmodel/{namespace}/{name} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| PUT | /api/v1/externalmodel/{namespace}/{name} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/externalprovider | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/externalprovider | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| DELETE | /api/v1/externalprovider/{namespace}/{name} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| PUT | /api/v1/externalprovider/{namespace}/{name} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/gateway-url | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/is-maas-admin | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/maasmodel | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| DELETE | /api/v1/maasmodel/{namespace}/{name} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| PUT | /api/v1/maasmodel/{namespace}/{name} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/models | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/namespaces | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/new-policy | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/new-subscription | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/organization-service-templates | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/organization-service-templates/{id}/disable | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/organization-service-templates/{id}/enable | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| PUT | /api/v1/organization-service-templates/{id}/groups | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/secrets | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/secrets | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/service-templates | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1/service-templates | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| DELETE | /api/v1/service-templates/{id} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/service-templates/{id} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| PUT | /api/v1/service-templates/{id} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/subscription-info/{name} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| DELETE | /api/v1/subscription/{name} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/subscriptions | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/subscriptions/{id} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/tenants | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| PUT | /api/v1/update-policy/{name} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| PUT | /api/v1/update-subscription/{name} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/usage-dashboards | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/user | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/view-policy/{name} | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/whoami | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /api/v1/yaml | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| POST | /api/v1alpha1/data/connections | [`packages/data-connect-hub/bff/internal/api/connection_create_handler.go:95`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/data-connect-hub/bff/internal/api/connection_create_handler.go#L95) |
| DELETE | /api/v1alpha1/data/connections/ | [`packages/data-connect-hub/bff/internal/api/connection_delete_handler.go:56`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/data-connect-hub/bff/internal/api/connection_delete_handler.go#L56) |
| POST | /api/v1alpha1/data/connections/ | [`packages/data-connect-hub/bff/internal/api/connection_readiness_handler.go:61`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/data-connect-hub/bff/internal/api/connection_readiness_handler.go#L61) |
| POST | /api/v1alpha1/data/test/credentials | [`packages/data-connect-hub/bff/internal/api/test_credentials_handler.go:80`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/data-connect-hub/bff/internal/api/test_credentials_handler.go#L80) |
| GET | /healthcheck | [`packages/maas/bff/openapi.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/maas/bff/openapi.yaml) |
| GET | /healthcheck | [`packages/model-registry/upstream/bff/openapi/swagger.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/model-registry/upstream/bff/openapi/swagger.yaml) |
| GET | /healthcheck | [`packages/model-registry/upstream/bff/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/model-registry/upstream/bff/openapi/swagger.json) |
| GET | /healthcheck | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /namespaces | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /persistentvolumeclaims/{namespace} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| POST | /persistentvolumeclaims/{namespace} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| DELETE | /persistentvolumeclaims/{namespace}/{name} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /secrets/{namespace} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| POST | /secrets/{namespace} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| DELETE | /secrets/{namespace}/{name} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /secrets/{namespace}/{name} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| PUT | /secrets/{namespace}/{name} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /storageclasses | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /user | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /workspacekinds | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| POST | /workspacekinds | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| DELETE | /workspacekinds/{name} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /workspacekinds/{name} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| PUT | /workspacekinds/{name} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /workspacekinds/{name}/assets/icon | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /workspacekinds/{name}/assets/logo | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| POST | /workspacekinds/{name}/podtemplate/options/listvalues | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /workspaces | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /workspaces/{namespace} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| POST | /workspaces/{namespace} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| DELETE | /workspaces/{namespace}/{name} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /workspaces/{namespace}/{name} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| PUT | /workspaces/{namespace}/{name} | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| POST | /workspaces/{namespace}/{name}/actions/pause | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /workspaces/{namespace}/{name}/podtemplate/details | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /workspaces/{namespace}/{name}/podtemplate/logs/batch | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| GET | /workspaces/{namespace}/{name}/podtemplate/resources | [`packages/notebooks/upstream/workspaces/backend/openapi/swagger.json`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/packages/notebooks/upstream/workspaces/backend/openapi/swagger.json) |
| * | GET /events | [`distributions/rhaii/developing/segment/local-segment.go:56`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/distributions/rhaii/developing/segment/local-segment.go#L56) |
| * | GET /healthz | [`distributions/rhaii/developing/segment/local-segment.go:49`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/distributions/rhaii/developing/segment/local-segment.go#L49) |
| * | GET /{$} | [`distributions/rhaii/developing/segment/local-segment.go:45`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/distributions/rhaii/developing/segment/local-segment.go#L45) |
| * | OPTIONS  | [`distributions/rhaii/developing/segment/local-segment.go:67`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/distributions/rhaii/developing/segment/local-segment.go#L67) |
| * | POST  | [`distributions/rhaii/developing/segment/local-segment.go:72`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/distributions/rhaii/developing/segment/local-segment.go#L72) |
| * | auth | [`distributions/core-bff/bff/internal/config/logvalue.go:36`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/distributions/core-bff/bff/internal/config/logvalue.go#L36) |
| * | development | [`distributions/core-bff/bff/internal/config/logvalue.go:51`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/distributions/core-bff/bff/internal/config/logvalue.go#L51) |
| * | services | [`distributions/core-bff/bff/internal/config/logvalue.go:58`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/distributions/core-bff/bff/internal/config/logvalue.go#L58) |
| * | transport | [`distributions/core-bff/bff/internal/config/logvalue.go:43`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/distributions/core-bff/bff/internal/config/logvalue.go#L43) |

## Configuration

ConfigMaps and Helm values that control this component's runtime behavior.

### ConfigMaps

| Name | Data Keys | Source |
|------|-----------|--------|
| autorag-router-ca-bundle |  | [`manifests/modules/autorag/router-ca-configmap.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/manifests/modules/autorag/router-ca-configmap.yaml) |
| data-registry-config | apiURL | [`manifests/modules/data-registry/configmap.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/manifests/modules/data-registry/configmap.yaml) |
| model-registry-ui-config | images-jobs-async-upload, images-oci-base-image | [`manifests/base/model-registry/configmap.yaml`](https://github.com/opendatahub-io/odh-dashboard/blob/504f9a868f364824b87cc448bf8d6337446eab9d/manifests/base/model-registry/configmap.yaml) |

### Helm

**Chart:** dashboard v0.1.0

