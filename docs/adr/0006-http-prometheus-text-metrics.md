# ADR 0006: HTTP `/metrics` (Prometheus text exposition)

## Status

Accepted

## Date

2026-04-18

## Context

KiteKV tracks operational signals inside the process. Production-style systems expose **observable** metrics for dashboards and alerting. [Prometheus exposition format](https://prometheus.io/docs/instrumenting/exposition_formats/) is widely supported and does not require pulling in the full Prometheus server.

Sources consulted:

- [Prometheus text-based exposition format](https://prometheus.io/docs/instrumenting/exposition_formats/)
- Go standard library `net/http` for a minimal scrape endpoint.

## Decision

1. Expose an optional **HTTP listener** on `KITEKV_METRICS_ADDR` (for example `:2112`). If unset or empty, **no** metrics HTTP server is started (zero overhead by default).
2. Serve **`GET /metrics`** with **Prometheus text format 0.0.4**-compatible lines (HELP/TYPE + samples) built manually to avoid new third-party dependencies in v1.
3. **Counters and gauges** (implemented):
   - **`kitekv_connections_accepted_total`** — lifetime accepted TCP connections (before semaphore saturation).
   - **`kitekv_commands_processed_total`** — commands successfully parsed and dispatched to the store.
   - **`kitekv_command_errors_total`** — protocol errors (`ErrProtocol`) and store/handler write failures.
   - **`kitekv_keys_expired_total`** — keys removed due to TTL (lazy delete + sweeper).
   - **`kitekv_keys_evicted_total`** — keys removed due to **`max_keys`** capacity eviction ([ADR 0007](./0007-runtime-configuration-and-max-keys.md)).
   - **`kitekv_tcp_bytes_read_total` / `kitekv_tcp_bytes_written_total`** — bytes observed on the wrapped `net.Conn` per client connection.
   - **`kitekv_commands_total{type="…"}`** — per command name (`ping`, `set`, `get`, …).
   - **`kitekv_active_handlers`** — connections currently inside `handleConn`.
   - **`kitekv_keys_current`** — `Store.Len()` at scrape time (includes not-yet-swept expired keys).
   - **`kitekv_goroutines`** — `runtime.NumGoroutine()` snapshot.
4. **Histograms** (implemented, manual cumulative buckets):
   - **`kitekv_request_duration_seconds_*`** — wall time from start of command read through successful `Handle` return (parse + execute + reply flush for that command).
   - **`kitekv_aof_append_duration_seconds_*`** — wall time for each `AOF.Append`, including `Sync` when `appendfsync` is **`always`** (observed via `SetAppendHook` on the AOF writer).
5. Implementation detail: counters live on **`metrics.Counters`**; histograms use internal fixed upper-bound buckets; **`metrics.NewCounters()`** must be used so histogram state is initialized.

## Alternatives Considered

- **`github.com/prometheus/client_golang`:** Richer types and registration; adds dependency and learning surface; rejected for v1 minimal footprint.
- **`expvar` only:** Very small, but not Prometheus-native without extra translation; rejected as primary UX.
- **Separate sidecar:** Rejected; in-process scrape endpoint matches single-binary story.

## Rationale

Manual Prometheus text stays testable and keeps `go.mod` lean while still supporting Grafana scrape targets, histograms, and byte counters without a heavy client library.

## Consequences

### Positive

- Grafana/Prometheus can scrape KiteKV with zero code generation.
- Latency and AOF append cost are visible for tuning `appendfsync` and client behavior.

### Negative

- Manual exposition must stay in sync with metric names; **`internal/metrics/metrics_test.go`** reduces drift risk.
- Default-off address means operators must configure `KITEKV_METRICS_ADDR`.
- Histogram bucket layout is fixed in code; changing buckets is a breaking change for dashboard queries unless versioned metric names.

## AI Context

ADR updated after implementing histograms, byte counters, and eviction counter; aligns documentation with `internal/metrics` and `internal/server/metrics_http.go`.

## Related

- [ADR 0004](./0004-kitek-resp2-subset-and-tcp-handler.md)
- [ADR 0007](./0007-runtime-configuration-and-max-keys.md)
- [docs/metrics.md](../metrics.md)
