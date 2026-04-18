# ADR 0003: Request Batching Model

## Status

Proposed

## Date

2026-04-18

## Context

The TCP RESP handler may need a defined model for how work is scheduled under burst traffic (pipelined commands, fairness between connections) so behavior stays predictable.

## Decision

_To be filled after review._ Should align with [ADR 0004](./0004-kitek-resp2-subset-and-tcp-handler.md) and measured load on `kitekvd`.

## Alternatives Considered

- RESP pipelining on the client only (no server-side coalescing)
- Per-connection FIFO with bounded read buffer
- Optional server-side batching or coalescing of compatible operations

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

- [ADR 0004: KiteKV RESP2 subset and TCP handler](./0004-kitek-resp2-subset-and-tcp-handler.md)
- docs/architecture/system-overview.md
