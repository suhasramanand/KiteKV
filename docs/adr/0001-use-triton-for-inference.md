# ADR 0001: Use Triton for Model Serving

## Status

Accepted

## Date

2026-04-18

## Context

We need a production-grade inference server that supports GPU execution, batching, and integration with model backends.

## Decision

We will use NVIDIA Triton Inference Server as the primary serving layer.

## Serving topology

```mermaid
flowchart LR
  subgraph Clients
    G[Gateways and apps]
  end
  subgraph Triton["Triton Inference Server"]
    FE[HTTP gRPC C API]
    SCH[Scheduler and batching]
    BE[Model backends]
    FE --> SCH
    SCH --> BE
  end
  subgraph Hardware
    GPU[(GPU optional)]
  end
  G --> FE
  BE --> GPU
```

## Alternatives Considered

- vLLM
- Custom FastAPI-based inference server
- TensorRT-LLM directly

## Rationale

Triton gives us multi-model serving, batching, and mature production support. It reduces the amount of custom serving code we need to maintain.

## Consequences

### Positive

- Faster production readiness
- Built-in batching support
- Strong ecosystem around GPU inference

### Negative

- More operational complexity than a minimal custom server
- Steeper learning curve for configuration

## AI Context

- AI tools suggested Triton, vLLM, and custom FastAPI paths
- We rejected custom FastAPI because it adds too much serving logic to maintain
- Final choice was validated with manual review of serving requirements

## Related

- PR #12
- docs/architecture/system-overview.md
