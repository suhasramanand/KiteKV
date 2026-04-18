# Benchmarks and coverage

This runbook defines **reproducible** commands for throughput (ops/sec), latency (ns/op from Go’s benchmark harness), allocations, and statement coverage.

**Canonical recorded numbers** (including **Mermaid graphs**) for a sample machine live in [`docs/metrics.md`](../metrics.md); update that file when you refresh benchmarks in CI or before a release.

## Quick commands

```bash
# Full test suite (race detector)
go test -race -count=1 ./...

# Benchmarks only (no tests) — fast
go test -run='^$' -bench=. -benchmem -benchtime=300ms -count=1 \
  ./internal/store/... ./internal/protocol/... ./test/integration/...

# Coverage: integration tests attributing hits to all internal packages
go test ./test/integration -count=1 -timeout=120s \
  -coverprofile=coverage.integration.out \
  -coverpkg=./internal/...
go tool cover -func=coverage.integration.out | grep total
```

Or run the wrapper: [`scripts/metrics.sh`](../../scripts/metrics.sh)

## How to read the numbers

| Output field | Meaning |
|--------------|--------|
| `ns/op` | Nanoseconds per iteration; **1 / ns/op × 1e9 ≈ ops/sec** for that loop body (single-threaded). |
| `B/op`, `allocs/op` | Bytes allocated and heap allocations per iteration (pressure on GC). |
| `coverage: X% of statements` | With `-coverpkg=./internal/...`, integration tests **execute** server/store/protocol code even though test code lives under `test/integration`. |

## Recorded snapshot

Tables for a **checked-in baseline** (date, Go version, ns/op, implied ops/s, coverage %) live in **[`docs/metrics.md`](../metrics.md)**. Re-run the commands above after changes and update that file so the repo stays honest.

For multi-client throughput, use **`redis-benchmark`** against a running `kitekvd` (see [Local development](./local-dev.md)).

Package-only `go test ./internal/... -coverprofile=...` omits **`internal/server`** unless you use `-coverpkg` from integration tests; see [`docs/metrics.md`](../metrics.md) for the combined coverage note. **`internal/config`** is additionally covered by **`go test ./internal/config`** (JSON + env `Load`).

HTML drill-down:

```bash
go tool cover -html=coverage.integration.out
```

## Optional: `benchstat` for stable comparisons

```bash
go install golang.org/x/perf/cmd/benchstat@latest
go test -run='^$' -bench=BenchmarkSetGet -count=10 ./internal/store/... > bench.txt
benchstat bench.txt
```

## Related

- [Local development](./local-dev.md) — `redis-cli` / `redis-benchmark`
- [Data flow](../architecture/data-flow.md)
