# Local development

## Prerequisites

- [Go](https://go.dev/dl/) 1.22 or newer (see [`go.mod`](../../go.mod)).

## Dev loop

```mermaid
flowchart LR
  Repo[Clone repo] --> Run["go run cmd/kitekvd"]
  Run --> Try["redis-cli PING SET GET"]
  Run --> Met["curl /metrics optional"]
  Run --> Test["go test -race ./..."]
```

## Run the server

From the repository root:

```bash
go run ./cmd/kitekvd
```

Optional JSON defaults (env still overrides); see [ADR 0007](../adr/0007-runtime-configuration-and-max-keys.md) and repo [`config.sample.json`](../../config.sample.json):

```bash
go run ./cmd/kitekvd -config=config.sample.json
```

Build a binary:

```bash
go build -o kitekvd ./cmd/kitekvd
./kitekvd
```

## Configuration

**Precedence:** built-in defaults → optional **JSON** file (`-config` or `KITEKV_CONFIG`) → **environment** (env wins). Same keys as below appear as snake_case in JSON (`metrics_addr`, `max_keys`, …).

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `KITEKV_CONFIG` | _(empty)_ | Default path for `-config` if you pass no flag (see `cmd/kitekvd` help). |
| `KITEKV_ADDR` | `:6379` | TCP address to listen on (e.g. `127.0.0.1:6380` to avoid colliding with Redis). |
| `KITEKV_MAX_CONNS` | `10000` | Maximum concurrent client connections. |
| `KITEKV_READ_TIMEOUT` | `5m` | Per-command read deadline (Go duration). |
| `KITEKV_WRITE_TIMEOUT` | `1m` | Write deadline for replies. |
| `KITEKV_AOF_PATH` | _(empty)_ | If set, append-only log file path for durability. |
| `KITEKV_APPEND_FSYNC` | `everysec` | `always`, `everysec`, or `no` — see [ADR 0005](../adr/0005-kitek-append-only-log-format-and-durability.md). |
| `KITEKV_METRICS_ADDR` | _(empty)_ | If set (e.g. `:2112`), exposes **`GET /metrics`** (Prometheus text; [ADR 0006](../adr/0006-http-prometheus-text-metrics.md)). |
| `KITEKV_LOG_JSON` | off | Set `1` or `true` for JSON logs on stdout. |
| `KITEKV_MAX_KEYS` | `0` | If `>0`, max distinct keys; excess **`SET`** triggers eviction ([ADR 0007](../adr/0007-runtime-configuration-and-max-keys.md)). |

Example with AOF on a temp file:

```bash
export KITEKV_ADDR=":6380"
export KITEKV_AOF_PATH="/tmp/kitek.aof"
export KITEKV_APPEND_FSYNC=always
go run ./cmd/kitekvd
```

## Try it with redis-cli

If `redis-cli` is installed:

```bash
redis-cli -p 6380 PING
redis-cli -p 6380 SET foo bar
redis-cli -p 6380 GET foo
```

## Tests

```bash
go test -race ./...
```

## Architecture visual site

From repo root, serve the static site under [`web/`](../../web/) (diagrams need a local HTTP origin for the Mermaid CDN):

```bash
make web-serve
# open http://localhost:8765
```

See [`web/DESIGN.md`](../../web/DESIGN.md) for UX/UI intent.

**Documentation pages** (same static server): open **`/docs/`** or [`web/docs/index.html`](../../web/docs/index.html) for quickstart, configuration, command reference, and links into the repo `docs/` tree.

## Further reading

- [System overview](../architecture/system-overview.md)
- [Data flow](../architecture/data-flow.md)
- [ADR 0004: RESP2 and TCP handler](../adr/0004-kitek-resp2-subset-and-tcp-handler.md)
- [ADR 0006: HTTP metrics](../adr/0006-http-prometheus-text-metrics.md)
- [ADR 0007: Config and max-keys](../adr/0007-runtime-configuration-and-max-keys.md)
