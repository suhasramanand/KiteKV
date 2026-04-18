# Deployment architecture

KiteKV **kitekvd** is deployed as a **single static binary** (or `go run`) per host or container. There is no built-in clustering, service mesh, or sidecar in v1.

## Topology (v1)

```mermaid
flowchart LR
  subgraph Clients
    A["redis-cli apps services"]
  end
  subgraph Host["Host or container"]
    K["kitekvd"]
    F[("KITEKV_AOF_PATH optional")]
  end
  A -->|TCP KITEKV_ADDR| K
  K --> F
```

One **kitekvd** instance per box (or per pod); clients talk only to that process. There is no load balancer or replica set inside the binary.

## Runtime model

| Concern | Approach |
|---------|----------|
| **Process** | One `kitekvd` process per instance. |
| **Networking** | Listens on a configurable TCP address (default `:6379` from env). |
| **Configuration** | Optional JSON file plus environment overrides (see [`internal/config`](../../internal/config), [ADR 0007](../adr/0007-runtime-configuration-and-max-keys.md)); no remote config service. |
| **Persistence** | Optional single local file path via `KITEKV_AOF_PATH`; not a distributed volume protocol. |
| **Secrets** | None required for v1 (no auth). If TLS or passwords are added later, they should be injected via env or secret stores standard to your platform. |

## Environments

| Environment | Typical use |
|-------------|-------------|
| **Local dev** | `go run ./cmd/kitekvd` or `go build -o kitekvd ./cmd/kitekvd` with `KITEKV_ADDR=:6380` to avoid colliding with a real Redis; optional `docker compose up` using the repo [`Dockerfile`](../../Dockerfile) / [`docker-compose.yml`](../../docker-compose.yml). |
| **CI** | `go test ./...` including [`test/integration`](../../test/integration); optional `redis-cli` tests skip if the CLI is absent. |
| **Single-node “prod-like”** | Binary + `systemd` (or container) with raised `ulimit -n`, `KITEKV_MAX_CONNS`, and an explicit `KITEKV_AOF_PATH` on durable local disk if you care about recovery. |

KiteKV does not ship production Helm charts or Terraform in this repository. Add a top-level `infra/` (or `.github/workflows`) directory when you introduce packaging or IaC.

## Configuration surface

Precedence: **defaults → JSON file (if any) → environment** (env wins). File path: **`-config`** flag on `kitekvd` or **`KITEKV_CONFIG`**; see [`config.sample.json`](../../config.sample.json).

| Variable / flag | Role |
|-----------------|------|
| `-config` | Path to JSON config; defaults from `KITEKV_CONFIG` if set. |
| `KITEKV_ADDR` | TCP listen address (e.g. `:6379`, `127.0.0.1:6380`). |
| `KITEKV_MAX_CONNS` | Upper bound on concurrent client connections (semaphore). |
| `KITEKV_READ_TIMEOUT` | Per-command read deadline (Go duration string). |
| `KITEKV_WRITE_TIMEOUT` | Write deadline for sending replies. |
| `KITEKV_AOF_PATH` | If set, enables append-only logging to this path. |
| `KITEKV_APPEND_FSYNC` | `always`, `everysec`, or `no` (see ADR 0005). |
| `KITEKV_METRICS_ADDR` | If set (e.g. `:2112`), serves **`GET /metrics`** (Prometheus text; see ADR 0006). |
| `KITEKV_LOG_JSON` | `1` / `true` for JSON logs to stdout. |
| `KITEKV_MAX_KEYS` | If `>0`, max distinct keys before **`SET`** evicts another key (see ADR 0007). |

## Alignment with runbooks

- Operational commands and troubleshooting belong in [`docs/runbooks/`](../runbooks/).
- When you add CI/CD or IaC, keep entrypoints documented in the deployment runbook and link any new ADRs that affect rollout.

## Related decisions

- [ADR 0004: RESP2 subset and TCP handler](../adr/0004-kitek-resp2-subset-and-tcp-handler.md) — timeouts and connection limits.
- [ADR 0005: Append-only log format and durability](../adr/0005-kitek-append-only-log-format-and-durability.md) — fsync behavior and disk layout.
- [ADR 0006: HTTP Prometheus metrics](../adr/0006-http-prometheus-text-metrics.md)
- [ADR 0007: Runtime configuration and max-keys](../adr/0007-runtime-configuration-and-max-keys.md)
