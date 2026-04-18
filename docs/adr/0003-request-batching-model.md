# ADR 0003: Request Batching Model

## Status

Proposed

## Date

2026-04-18

## Context

Serving and gateway layers need a defined model for how requests are batched (window size, deadlines, fairness) so behavior is predictable under burst traffic.

## Decision

_To be filled after review._ Align with ADR 0001 (Triton) and any gateway components once defined.

## Alternatives Considered

- Client-side batching only
- Server-side dynamic batching with max wait time
- Fixed micro-batch sizes per model

## Rationale

_To be filled._ Reference measured tail latency and throughput targets.

## Consequences

### Positive

-

### Negative

-

## AI Context

-

## Related

- [ADR 0001: Use Triton for Model Serving](./0001-use-triton-for-inference.md)
- docs/architecture/system-overview.md
