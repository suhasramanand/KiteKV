# Deployment

KiteKV ships as a **single Go binary** (`kitekvd`). There is no built-in orchestration in this repository.

## Release flow

```mermaid
flowchart LR
  T[Tag commit] --> B["go build kitekvd"]
  B --> C[Set KITEKV env vars]
  C --> R[Run under systemd or container]
  R --> O[Observe PING and metrics]
```

## Release checklist

1. **Version** — Tag the commit and record the Go version used to build.
2. **Build** — `GOOS` / `GOARCH` as needed, e.g. `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o kitekvd ./cmd/kitekvd`.
3. **Configuration** — Set `KITEKV_ADDR`, optional `KITEKV_AOF_PATH`, `KITEKV_APPEND_FSYNC`, optional **`KITEKV_METRICS_ADDR`**, **`KITEKV_MAX_KEYS`**, and/or a **JSON** file via **`-config`** / **`KITEKV_CONFIG`** (see [ADR 0005](../adr/0005-kitek-append-only-log-format-and-durability.md), [ADR 0006](../adr/0006-http-prometheus-text-metrics.md), [ADR 0007](../adr/0007-runtime-configuration-and-max-keys.md)).
4. **Runtime** — Run under `systemd`, a container supervisor, or a platform scheduler; ensure file descriptor limits (`ulimit -n`) suit `KITEKV_MAX_CONNS`.
5. **ADRs** — If rollout behavior changes (ports, persistence, protocol), update or add an ADR and link it in the PR.

## Rollout notes

- **No migrations** — in-memory state plus optional AOF; backup the AOF file if you rely on it for recovery.
- **No remote feature-flag service** — behavior is controlled by **JSON file (optional) + environment** and CLI **`-config`** ([ADR 0007](../adr/0007-runtime-configuration-and-max-keys.md)).

The repository includes a **`Dockerfile`** and **`docker-compose.yml`** for local container runs; extend this runbook when you add production Helm/Terraform.
