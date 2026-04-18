# KiteKV evolution roadmap

This document turns the **“serious systems repo”** checklist into an ordered plan: **correctness first**, then **performance**, **observability**, **persistence depth**, **concurrency**, **realistic benchmarks**, **developer UX**, and **one standout feature**. It complements [metrics](metrics.md), [ADR 0004](adr/0004-kitek-resp2-subset-and-tcp-handler.md), and [ADR 0005](adr/0005-kitek-append-only-log-format-and-durability.md).

---

## Where the codebase is today (honest snapshot)

| Area | Today | Gap vs “production-shaped” |
|------|--------|------------------------------|
| RESP | RESP2 decode/encode for command arrays + common replies | Stricter spec edge cases, richer errors, fuzzing |
| TTL | Lazy delete on reads + sweeper | More edge-case tests, clock/jump policy documented |
| AOF | Framed `KTA1` log, replay, `appendfsync` modes | Truncated/corrupt tail policy, compaction, snapshot + tail replay |
| Concurrency | Global `sync.RWMutex` | Sharding / per-shard locks under measured contention |
| Observability | Minimal atomic counters | Prometheus-style `/metrics`, histograms, dashboards |
| Benchmarks | Micro + TCP pair bench + [metrics graphs](metrics.md) | p50/p95/p99 under load, multi-client, workload mixes |
| UX | `go run`, env config, `scripts/metrics.sh` | CLI, compose, Makefile, structured logs, sample config |

### Answers to the “force clarity” questions (current behavior)

Document these in tests and in [data flow](architecture/data-flow.md) so they stay true as code evolves.

| Question | Current answer (verify in tests) |
|----------|----------------------------------|
| Client sends **half a command** then disconnects? | Read fails or decoder hits **EOF / protocol error**; connection handler returns (no half-applied command). |
| **AOF ends mid-record** (partial write)? | `ReadNext` returns **`io.ErrUnexpectedEOF`** on short payload; replay today **fails the process** unless you change policy to truncate/repair. |
| **EXPIRE** on a **missing** key? | Returns **`:0`** (Redis-shaped). |
| **GET** on expired key — lazy delete? | **Yes**: upgrade to write lock, **delete if expired**, return null bulk. **Sweeper** also removes idle expired keys. |

---

## Phase 1 — Correctness before speed (unglamorous, high signal)

**Goal:** Interviewers and strong engineers can read tests and ADRs and trust edge behavior.

| Work item | Notes |
|-----------|--------|
| Stricter RESP compliance | Reject invalid array lengths, bad bulk lengths, nested types where disallowed; align error strings with Redis where cheap. |
| Malformed command handling | Consistent `-ERR` vs connection close; no panics on garbage. |
| **Fuzz** decoder | `go test -fuzz` on `ReadArrayOfBulkStrings` / full command decode with cross-check vs a reference or golden corpus. |
| AOF **crash / tail** tests | Last record partial: document **truncate vs fail-fast**; test both once decided. |
| TTL edge tests | Boundary seconds, `EXPIRE` refresh, key deleted between `TTL` and `GET`, etc. |
| **Graceful shutdown** | Already have listener close + `WaitGroup`; add tests: in-flight command completes; AOF closed; no new accepts after signal. |
| Startup with **corrupt** AOF | Magic wrong vs length wrong vs truncated payload — expected error path and logging. |

**Deliverable:** Tests + small ADR updates where behavior is policy (especially AOF tail corruption).

---

## Phase 2 — Allocation story (you already have metrics pointing here)

**Goal:** A credible narrative: *benchmarked → identified alloc hotspots → pooled / reused*.

| Technique | Target |
|-----------|--------|
| `sync.Pool` | `[]byte` scratch buffers for encoding/decoding hot paths |
| Prebuilt static replies | `+PONG\r\n`, `+OK\r\n`, `$-1\r\n`, small integers where safe |
| Parser hot path | Fewer ephemeral `string`/`[]byte` conversions; reuse `bufio.Reader` peek/read patterns |
| Per-connection state | Stable `bufio.Reader`/`Writer` (already on conn); avoid per-command reallocation of large slices |

**Deliverable:** Before/after rows in [metrics](metrics.md) + short note in ADR 0004 or new micro-ADR for pooling policy.

---

## Phase 3 — Observability (look like infrastructure)

**Goal:** Expose internals beyond “it works.”

| Signal | Suggestion |
|--------|------------|
| Commands total / errors | Counter vec by command name + error class |
| Active connections / goroutines | Gauge |
| Keys / expirations | Gauge + counter for expired keys removed |
| AOF append / fsync | Histogram or summary latency |
| Request latency | Histogram (in-process handler time first; later end-to-end) |
| Bytes in/out | Counters per connection or global |

**Deliverable:** `/metrics` (Prometheus text) or sidecar exporter + **one Grafana screenshot** in README (high leverage).

---

## Phase 4 — Persistence with teeth

**Goal:** Classic tradeoff story: **latency vs durability**, **recovery time vs log size**.

| Feature | Notes |
|---------|--------|
| Fsync modes | Already have `always` / `everysec` / `no` — document measured tail latency per mode in [metrics](metrics.md). |
| **Snapshot** + AOF tail | Load snapshot, replay only post-snapshot AOF (needs manifest / offsets). |
| **AOF rewrite / compaction** | Rewrite live log to minimal command sequence or RDB-like blob (ADR). |
| Recovery tests | Kill -9 simulation, partial write, disk full (where testable). |

**Deliverable:** ADR for snapshot format + recovery ordering; tests for each failure class you support.

---

## Phase 5 — Concurrency design (beyond one global lock)

**Goal:** “Started coarse for correctness → sharded under evidence.”

| Step | Notes |
|------|--------|
| Baseline | Keep current `RWMutex` benchmarked as reference. |
| Sharded maps | `N` shards, hash key → shard mutex; benchmark `N` ∈ {16,32,64,256}. |
| Expiry | Shard-local sweeps or central index; avoid deadlocks with command path. |

**Deliverable:** Doc section + graphs: read-heavy vs write-heavy vs hot-key under different `N`.

---

## Phase 6 — Real benchmarking (not only micro)

**Goal:** p50 / p95 / p99 and throughput vs **client count** and **workload mix**.

| Scenario | Why |
|----------|-----|
| Persistent conn vs one-shot TCP | Quantifies connection amortization (your TCP microbench is one conn per iter). |
| Mixed read/write | Reflects real caches. |
| Hot key / large values / TTL-heavy | Stresses lock + expiry + allocator paths. |
| AOF fsync mode sweep | ties to Phase 4 narrative |

**Deliverable:** `redis-benchmark` / custom load gen scripts checked in; tables + Mermaid in [metrics](metrics.md).

---

## Phase 7 — CLI and developer UX

**Goal:** Pleasant to run and demo.

| Item | Notes |
|------|--------|
| `kitekv-cli` | Thin client using `internal/protocol` |
| **Makefile** | `test`, `bench`, `race`, `run`, `metrics`, `fuzz` |
| **docker-compose** | `kitekvd` + optional Prometheus/Grafana |
| Config file | YAML/TOML + env override; **sample** checked in |
| Structured logs | `slog` JSON with `trace_id` / `conn_id` |

---

## Phase 8 — One standout feature (pick one, do it deeply)

| Option | Why it’s strong |
|--------|-----------------|
| **A — LRU eviction** | Practical; ties metrics + memory cap + benchmarks. |
| **B — Pub/sub** | Exercises connection lifecycle + routing + backpressure. |
| **C — Replication** | Leader/follower + command stream; huge if clean. |
| **D — MULTI/EXEC** | Nice protocol stretch; less “systems” than replication unless very complete. |

**Recommendation in original note:** replication **or** LRU — align with your job story (storage vs messaging).

---

## Suggested execution order (visual)

```mermaid
flowchart LR
  P1[Phase1 Correctness] --> P2[Phase2 Allocations]
  P2 --> P3[Phase3 Metrics]
  P3 --> P4[Phase4 Persistence]
  P4 --> P5[Phase5 Sharding]
  P5 --> P6[Phase6 LoadBench]
  P6 --> P7[Phase7 UX]
  P7 --> P8[Phase8 OneFeature]
```

Phases **3** and **4** can overlap once correctness tests exist; **6** should track code after **2** and **5** for meaningful graphs.

---

## Related

- [System overview](architecture/system-overview.md)
- [Benchmarks and coverage runbook](runbooks/benchmarks-and-coverage.md)
- [Local development](runbooks/local-dev.md)
