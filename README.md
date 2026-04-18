# KiteKV

A **Redis-inspired in-memory key-value store** in Go: TCP + RESP2, TTL, optional append-only persistence, and integration tests. Application code lives under **`cmd/`** and **`internal/`**; design notes live under **`docs/`**.

## Quickstart

```bash
go run ./cmd/kitekvd
```

Default listen address is `:6379` (override with `KITEKV_ADDR`). Optional **JSON** config: `-config` or `KITEKV_CONFIG` (see [`config.sample.json`](config.sample.json) and [ADR 0007](docs/adr/0007-runtime-configuration-and-max-keys.md)). **`KITEKV_METRICS_ADDR`** enables **`GET /metrics`** ([ADR 0006](docs/adr/0006-http-prometheus-text-metrics.md), [metrics doc](docs/metrics.md)). Full env list: [Local development](docs/runbooks/local-dev.md).

## Testing

```bash
go test -race ./...
```

Integration tests live under [`test/integration`](test/integration).

## Benchmarks and coverage

Recorded **benchmarks** (latency, implied ops/s, allocations) and **coverage** totals are in [docs/metrics.md](docs/metrics.md). Reproduction commands and methodology are in [Benchmarks and coverage](docs/runbooks/benchmarks-and-coverage.md). One-shot script:

```bash
./scripts/metrics.sh
```

## Architecture visual site

Interactive diagrams (Mermaid) and a guided tour of flows: open [`web/`](web/) in a browser after `make web-serve` or `cd web && python3 -m http.server 8765`. Design notes: [`web/DESIGN.md`](web/DESIGN.md).

## Docs

- **Metrics (benchmarks & coverage):** [`docs/metrics.md`](docs/metrics.md)
- **Evolution roadmap (correctness → perf → ops):** [`docs/roadmap.md`](docs/roadmap.md)
- **Architecture decisions:** [`docs/adr/`](docs/adr/) — see [`docs/adr/README.md`](docs/adr/README.md)
- **System design:** [`docs/architecture/`](docs/architecture/)
- **Runbooks:** [`docs/runbooks/`](docs/runbooks/)
- **ADR template:** [`ADR_TEMPLATE.md`](ADR_TEMPLATE.md)
- **PR checklist:** [`.github/pull_request_template.md`](.github/pull_request_template.md)

## Repository layout

| Path | Purpose |
|------|---------|
| [`cmd/kitekvd`](cmd/kitekvd) | Server entrypoint (`main`) |
| [`internal/`](internal/) | Libraries: config, protocol (RESP), store, server, persistence, metrics |
| [`test/integration`](test/integration) | Black-box tests against a real listener |
| [`web/`](web/) | Static visual architecture site (HTML/CSS/JS + Mermaid) |
| [`docs/`](docs/) | ADRs, architecture notes, runbooks |
| [`go.mod`](go.mod) | Go module definition (`module kitek`) |
