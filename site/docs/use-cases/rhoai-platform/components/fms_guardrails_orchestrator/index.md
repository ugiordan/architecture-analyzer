# fms-guardrails-orchestrator

> **Architecture snapshot: 2026-12-11** (2026-12-11)


[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Dataflow](dataflow.md)

**Repository:** red-hat-data-services/fms-guardrails-orchestrator  
**Analyzer:** arch-analyzer 38f92f9d5d2d8792a67ab934006037997888b5eb  
**Extracted:** 2026-12-11T14:35:28Z

## Summary

| Metric | Count |
|--------|-------|
| CRDs | 0 |
| Deployments | 0 |
| Services | 0 |
| Secrets | 0 |
| Cluster Roles | 0 |
| Controller Watches | 0 |

## Component Architecture

CRDs, controllers, and owned Kubernetes resources.

```mermaid
graph LR
    %% Component architecture for fms-guardrails-orchestrator

    classDef crd fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef controller fill:#3498db,stroke:#2980b9,color:#fff
    classDef component fill:#3498db,stroke:#2980b9,color:#fff
    classDef owned fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef external fill:#95a5a6,stroke:#7f8c8d,color:#fff
    classDef dep fill:#f39c12,stroke:#e67e22,color:#fff

    component_fms_guardrails_orchestrator["fms-guardrails-orchestrator"]:::component
```

### CRDs

No CRDs found in analyzed sources.

## Dependencies

