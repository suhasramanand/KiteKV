# KiteKV metrics

This document records **benchmark throughput/latency**, **allocation pressure**, **test coverage**, and the **Prometheus `/metrics`** surface for the KiteKV server. Numbers are **environment-specific**; treat them as a baseline to reproduce on your hardware, not a SLA.

## Runtime: `GET /metrics` (Prometheus text)

When **`KITEKV_METRICS_ADDR`** is set (for example `:2112`), `kitekvd` serves Prometheus **0.0.4**-style text on **`GET /metrics`** ([ADR 0006](../adr/0006-http-prometheus-text-metrics.md)). Implemented series include:

| Name | Type | Meaning |
|------|------|---------|
| `kitekv_connections_accepted_total` | counter | Accepted TCP connections (lifetime). |
| `kitekv_commands_processed_total` | counter | Commands parsed and dispatched. |
| `kitekv_command_errors_total` | counter | Protocol / handler errors. |
| `kitekv_keys_expired_total` | counter | Keys removed due to TTL. |
| `kitekv_keys_evicted_total` | counter | Keys removed due to **`max_keys`** eviction. |
| `kitekv_tcp_bytes_read_total` | counter | Bytes read from clients (wrapped `net.Conn`). |
| `kitekv_tcp_bytes_written_total` | counter | Bytes written to clients. |
| `kitekv_commands_total{type="…"}` | counter | Per command (`ping`, `set`, …). |
| `kitekv_active_handlers` | gauge | Connections inside `handleConn`. |
| `kitekv_keys_current` | gauge | `Store.Len()` at scrape time. |
| `kitekv_goroutines` | gauge | `runtime.NumGoroutine()`. |
| `kitekv_request_duration_seconds_*` | histogram | Parse→successful handle latency per command. |
| `kitekv_aof_append_duration_seconds_*` | histogram | Wall time per `AOF.Append` (includes `Sync` when `always`). |

Quick check:

```bash
KITEKV_METRICS_ADDR=:2112 go run ./cmd/kitekvd &
curl -s localhost:2112/metrics | head
```

## How these numbers were produced

| Step | Command |
|------|---------|
| Go benchmarks (no tests) | `go test -run='^$' -bench=. -benchmem -benchtime=300ms -count=1 ./internal/store/... ./internal/protocol/... ./test/integration/...` |
| Integration-driven coverage | `go test ./test/integration -count=1 -timeout=120s -coverpkg=./internal/... -coverprofile=coverage.integration.out` |
| Full suite + race | `go test -race -count=1 ./...` |

One-shot wrapper: [`scripts/metrics.sh`](../scripts/metrics.sh). Methodology and optional `benchstat` workflow: [Benchmarks and coverage runbook](runbooks/benchmarks-and-coverage.md).

## Recorded environment (snapshot)

| Field | Value |
|-------|--------|
| Date | 2026-04-18 |
| `go version` | `go1.25.5 darwin/arm64` |
| OS | `Darwin arm64` (Apple Silicon) |
| Bench flags | `-benchmem -benchtime=300ms -count=1` |

Re-run after meaningful code changes and update this file (or attach `bench.txt` / coverage HTML in CI artifacts).

---

## Graphs (same snapshot as tables)

Charts use [Mermaid](https://mermaid.js.org/) (`xychart-beta`, `pie`). They render on **GitHub** and many Markdown previews; if a viewer does not support `xychart-beta`, rely on the numeric tables above.

### Store: latency per op (lower is better)

Values are **ns/op** from `internal/store` benchmarks (`io.Discard` replies, no TCP).

```mermaid
xychart-beta
    title "Store micro-benchmarks ns/op"
    x-axis [Ping, Set, GetHit, GetMiss, SetGet]
    y-axis "ns/op" 0 --> 1500
    bar [354.4, 396.9, 520.1, 363.1, 1364]
```

### Store: approximate single-thread throughput

**Millions of ops/s** ≈ \(10^9 / \text{ns/op}\). `SetGet` is one **SET+GET pair** per iteration (not two independent ops).

```mermaid
xychart-beta
    title "Store approx throughput Mops per logical iteration"
    x-axis [Ping, Set, GetHit, GetMiss, SetGet]
    y-axis "Mops" 0 --> 3.0
    bar [2.82, 2.52, 1.92, 2.75, 0.73]
```

### RESP codec: latency per op

```mermaid
xychart-beta
    title "Protocol micro-benchmarks ns/op"
    x-axis [Encode, Decode, ReadArr]
    y-axis "ns/op" 0 --> 500
    bar [86.29, 443.6, 462.1]
```

### In-process vs TCP: one SET+GET pair

Compares **`BenchmarkSetGet`** (handler + store, no network) to **`BenchmarkTCP_SetGet`** (new TCP connection each iteration + handler + store).

```mermaid
xychart-beta
    title "SET plus GET pair latency ns/op"
    x-axis [StoreOnly, TCPLoopback]
    y-axis "ns/op" 0 --> 90000
    bar [1364, 81113]
```

### Allocation pressure (bytes per iteration)

```mermaid
xychart-beta
    title "Store B per op"
    x-axis [Ping, Set, GetHit, GetMiss, SetGet]
    y-axis "B/op" 0 --> 9000
    bar [4177, 4177, 4169, 4160, 8347]
```

```mermaid
xychart-beta
    title "Protocol B per op"
    x-axis [Encode, Decode, ReadArr]
    y-axis "B/op" 0 --> 5000
    bar [120, 4360, 4312]
```

### Statement coverage (`-coverpkg=./internal/...`)

```mermaid
pie title Integration test coverage of internal packages percent
    "Covered" : 65.5
    "Not covered" : 34.5
```

---

## Micro-benchmarks: in-process store

Source: [`internal/store`](../internal/store) — `Handle` with replies written to `io.Discard` (no TCP). **≈ ops/s** = \(10^9 / \text{ns/op}\) for a single goroutine.

| Benchmark | ns/op | ≈ ops/s (1 thread) | B/op | allocs/op |
|-----------|------:|-------------------:|-----:|----------:|
| `BenchmarkPing` | 354.4 | 2.82M | 4177 | 3 |
| `BenchmarkSet` | 396.9 | 2.52M | 4177 | 3 |
| `BenchmarkGetHit` | 520.1 | 1.92M | 4169 | 3 |
| `BenchmarkGetMiss` | 363.1 | 2.75M | 4160 | 2 |
| `BenchmarkSetGet` | 1364 | 0.73M SET+GET *pairs*/s | 8347 | 6 |

Interpretation: the hot path is dominated by mutex work, RESP encoding to a discard writer, and per-iteration allocations (~4 KiB/op) from `bufio` / reply buffers.

---

## Micro-benchmarks: RESP codec

Source: [`internal/protocol`](../internal/protocol).

| Benchmark | ns/op | ≈ ops/s | B/op | allocs/op |
|-----------|------:|--------:|-----:|----------:|
| `BenchmarkEncodeArrayOfBulkStrings` | 86.29 | 11.6M | 120 | 4 |
| `BenchmarkDecodeCommandPayload` | 443.6 | 2.25M | 4360 | 11 |
| `BenchmarkReadArrayOfBulkStrings` | 462.1 | 2.16M | 4312 | 10 |

---

## End-to-end benchmark: TCP + server + store

Source: [`test/integration`](../test/integration) — `BenchmarkTCP_SetGet` performs **one TCP connection per iteration**, one `SET` and one `GET` over the real listener and handler stack.

| Benchmark | ns/op | ≈ SET+GET pairs/s | B/op | allocs/op |
|-----------|------:|------------------:|-----:|----------:|
| `BenchmarkTCP_SetGet` | 81,113 | **12.3k** | 18,026 | 59 |

For multi-client, sustained load, use **`redis-benchmark`** against a running `kitekvd` (see [Local development](runbooks/local-dev.md)).

---

## Statement coverage (integration → `internal/...`)

Command:

```bash
go test ./test/integration -count=1 -timeout=120s \
  -coverpkg=./internal/... \
  -coverprofile=coverage.integration.out
go tool cover -func=coverage.integration.out
```

### Snapshot total

| Metric | Value |
|--------|--------|
| **Statements in `./internal/...`** | **65.5%** covered when integration tests run with `-coverpkg` |

This mode attributes execution of **`internal/server`**, **`internal/store`**, **`internal/protocol`**, **`internal/persistence`**, etc., even though test code lives under `test/integration`.

### Per-area highlights (same run, `go tool cover -func`)

| Package / symbol | Coverage | Note |
|------------------|----------|------|
| `internal/config` (`Load`, JSON merge) | **>0%** in `go test ./internal/config` | Integration still uses `config.Config` literals; unit tests cover `Load` / file+env precedence. |
| `internal/protocol` (`DecodeCommandPayload`, `EncodeArrayOfBulkStrings`) | 100% | Hot codec paths well exercised. |
| `internal/protocol` (`ReadArrayOfBulkStrings`) | 73.7% | Partial branches (errors, edge sizes) less hit. |
| `internal/server` (`handleConn`, `Run`, `acceptLoop`) | 86–93% | Real connections in tests. |
| `internal/store` (`Handle`, command handlers) | 61–92% | Core commands covered; `DebugDump` / `WriteSnapshot` 0%. |
| `internal/persistence` (`Append`, `ReadNext`, `Open`, `Close`) | 62–70% | AOF tests hit main paths; `syncLoop` / `OpenRead` often 0% in this profile. |

HTML report:

```bash
go tool cover -html=coverage.integration.out
```

---

## Related docs

- [ADR 0006: HTTP Prometheus metrics](../adr/0006-http-prometheus-text-metrics.md)
- [ADR 0007: Runtime configuration and max-keys](../adr/0007-runtime-configuration-and-max-keys.md)
- [Benchmarks and coverage](runbooks/benchmarks-and-coverage.md) — reproduction, `benchstat`, reading `ns/op`
- [Data flow](architecture/data-flow.md) — where time is spent logically
- [Local development](runbooks/local-dev.md) — `redis-cli`, `redis-benchmark`
