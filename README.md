# KiteKV

KiteKV is a **Redis-inspired in-memory key-value server in Go** (TCP + RESP2).

[![Go](https://img.shields.io/badge/Go-1.x-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Redis](https://img.shields.io/badge/RESP2-Redis--shaped-D82C20?style=for-the-badge&logo=redis&logoColor=white)](https://redis.io/docs/latest/develop/reference/protocol-spec/)
[![Prometheus](https://img.shields.io/badge/Metrics-Prometheus-E6522C?style=for-the-badge&logo=prometheus&logoColor=white)](https://prometheus.io/docs/instrumenting/exposition_formats/)
[![Vercel](https://img.shields.io/badge/Docs-Vercel-000000?style=for-the-badge&logo=vercel&logoColor=white)](https://vercel.com/)
[![Mermaid](https://img.shields.io/badge/Diagrams-Mermaid-FF3670?style=for-the-badge&logo=mermaid&logoColor=white)](https://mermaid.js.org/)
[![JavaScript](https://img.shields.io/badge/Site-JavaScript-F7DF1E?style=for-the-badge&logo=javascript&logoColor=000000)](https://developer.mozilla.org/en-US/docs/Web/JavaScript)

- Live site (tour + docs): `https://kitekv.vercel.app`
- Repo docs: [`docs/`](docs/)
- Command reference (site): [`web/docs/reference.html`](web/docs/reference.html)

## What this project is

KiteKV is a small-but-real **networked database server** you can run locally. It accepts client connections over **TCP**, parses a **Redis-shaped RESP2** protocol, executes commands against an **in-memory store**, and optionally persists writes to disk.

It’s intentionally scoped as a **systems-learning / portfolio project**: readable end-to-end, but with “production-shaped” concerns like concurrency, request parsing, durability trade-offs, metrics, benchmarks, and integration tests.

## Quickstart (server)

```bash
go run ./cmd/kitekvd
```

Defaults to **`127.0.0.1:6379`**. Configure with:

- `KITEKV_ADDR` (TCP listen address)
- `KITEKV_METRICS_ADDR` (optional `GET /metrics`)
- `-config <path>` or `KITEKV_CONFIG` (optional JSON config; see [`config.sample.json`](config.sample.json))

Full setup notes: [Local development](docs/runbooks/local-dev.md).

## Features (v1)

- **RESP2 over TCP (Redis-shaped)**: speak to KiteKV with `redis-cli` for supported commands; useful for learning protocol parsing and framing. See protocol notes in the site docs.
- **Core KV commands**: `PING`, `SET`, `GET`, `DEL`, `EXISTS` form the basic read/write/delete surface area; the behavior and edge cases are documented in the command reference.
- **TTL + expiration**: `EXPIRE`/`TTL` let keys expire. Expiration is enforced via **lazy checks on access** plus a **background sweeper**, so the store stays bounded without scanning on every request.
- **Optional durability (AOF/WAL)**: an **append-only log** can record mutations so the server can replay state on restart. The fsync policy is configurable to demonstrate the latency vs durability trade-off.
- **Metrics endpoint**: optional `GET /metrics` exposes Prometheus text metrics (counters + histograms) so you can observe throughput/latency and validate changes with benchmarks.

## Testing

```bash
go test -race ./...
```

Integration tests that talk to a real server: [`test/integration`](test/integration).

## Docs

- **Architecture + flows (site):** [`web/`](web/) and `https://kitekv.vercel.app`
- **Local dev:** [`docs/runbooks/local-dev.md`](docs/runbooks/local-dev.md)
- **Metrics + benchmarks:** [`docs/metrics.md`](docs/metrics.md) and [`docs/runbooks/benchmarks-and-coverage.md`](docs/runbooks/benchmarks-and-coverage.md)
- **Decision records (ADRs):** [`docs/adr/`](docs/adr/)
