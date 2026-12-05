# llm-d

> **Architecture snapshot: 2026-12-05** (2026-12-05)


[Overview](index.md) · [Agent Context](agent-context.md) · [Extracted Data](details.md) · [Network](network.md) · [RBAC](rbac.md) · [Security](security.md) · [Dataflow](dataflow.md)

**Repository:** llm-d/llm-d  
**Analyzer:** arch-analyzer 38b24267ad379636973f678b4ca92689c2c6fdf3  
**Extracted:** 2026-12-05T07:07:04Z

## Summary

| Metric | Count |
|--------|-------|
| CRDs | 0 |
| Deployments | 7 |
| Services | 9 |
| Secrets | 1 |
| Cluster Roles | 0 |
| Controller Watches | 0 |

## Component Architecture

CRDs, controllers, and owned Kubernetes resources.

```mermaid
graph LR
    %% Component architecture for llm-d

    classDef crd fill:#e74c3c,stroke:#c0392b,color:#fff
    classDef controller fill:#3498db,stroke:#2980b9,color:#fff
    classDef component fill:#3498db,stroke:#2980b9,color:#fff
    classDef owned fill:#2ecc71,stroke:#27ae60,color:#fff
    classDef external fill:#95a5a6,stroke:#7f8c8d,color:#fff
    classDef dep fill:#f39c12,stroke:#e67e22,color:#fff

    subgraph controller["llm-d Controller"]
        dep_1["fma-requester"]
        class dep_1 controller
        dep_2["interactive-pod"]
        class dep_2 controller
        dep_3["llm-d-coordinator"]
        class dep_3 controller
        dep_4["mooncake-master-store"]
        class dep_4 controller
        dep_5["multimedia-downloader"]
        class dep_5 controller
        dep_6["render"]
        class dep_6 controller
        dep_7["tokenizer"]
        class dep_7 controller
    end
```

### CRDs

No CRDs found in analyzed sources.

## Dependencies

