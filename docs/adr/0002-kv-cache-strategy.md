# ADR 0002: KV Cache Strategy

## Status

Proposed

## Date

2026-04-18

## Context

KiteKV needs a clear strategy for how key-value cache (or KV state) is stored, invalidated, and observed under load. Requirements and traffic patterns should drive the final shape.

## Decision

_To be filled after review._ Candidate direction: document chosen backend(s), TTL or versioning policy, and consistency guarantees.

## Alternatives Considered

- In-process LRU with optional spill to shared store
- Dedicated remote cache (e.g. Redis-compatible) with explicit key schema
- Partitioned / sharded store for horizontal scale

## Rationale

_To be filled._ Tie choice to measured latency, cost, and operational burden.

## Consequences

### Positive

-

### Negative

-

## AI Context

-

## Related

- docs/architecture/data-flow.md
