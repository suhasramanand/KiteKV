# System overview

KiteKV is a **single-process, in-memory key-value store** with a **Redis-compatible wire protocol (RESP2)** over TCP. It is intended for learning and demos, not as a drop-in production replacement for Redis.

## High-level architecture

```mermaid
flowchart TB
  subgraph External["External"]
    C["TCP clients e.g. redis-cli"]
  end
  subgraph Process["kitekvd single OS process"]
    E["cmd/kitekvd"]
    SV["server listener and per-conn goroutines"]
    PR["protocol RESP2 codec"]
    ST["store map TTL max-keys eviction"]
    PS["persistence AOF optional"]
    CF["config JSON plus env"]
    MT["metrics HTTP Prometheus"]
    E --> SV
    E --> CF
    SV --> PR
    PR --> ST
    ST --> PS
    SV --> MT
  end
  C <-->|RESP2| SV
  PS <-->|append optional| D[("Local AOF file")]
```

## Components

| Component | Location | Responsibility |
|-----------|----------|------------------|
| **kitekvd** | [`cmd/kitekvd`](../../cmd/kitekvd) | Process entrypoint: configuration, OS signals, server lifecycle. |
| **Server** | [`internal/server`](../../internal/server) | TCP listener, connection limits (semaphore), per-connection goroutines, graceful shutdown, expiry sweeper wiring. |
| **Protocol** | [`internal/protocol`](../../internal/protocol) | RESP2 framing: decode client command arrays; encode replies (`+`, `-`, `:`, `$`). |
| **Store** | [`internal/store`](../../internal/store) | Authoritative in-memory state: `map[string]Value`, TTL semantics, optional **`max_keys`** capacity eviction (allkeys-random style), `sync.RWMutex`, command dispatch. |
| **Persistence** | [`internal/persistence`](../../internal/persistence) | Append-only file (`KTA1` magic + length-prefixed RESP command per record), optional `fsync` policies; startup replay with tail truncate / skip bad frames ([ADR 0005](../adr/0005-kitek-append-only-log-format-and-durability.md)). |
| **Config** | [`internal/config`](../../internal/config) | Defaults, optional **JSON file**, then **environment** overrides ([ADR 0007](../adr/0007-runtime-configuration-and-max-keys.md)); `-config` flag on `kitekvd`. |
| **Metrics** | [`internal/metrics`](../../internal/metrics) | Prometheus text exposition: counters, gauges, TCP byte counters, request and AOF-append histograms ([ADR 0006](../adr/0006-http-prometheus-text-metrics.md)). |

## Boundaries and trust

- **Trust zone:** Clients on the listening TCP port are assumed to be authorized for whatever that network implies. There is **no authentication**, TLS, or ACL layer in v1.
- **Durability boundary:** Mutations may be appended to an AOF file per [ADR 0005](../adr/0005-kitek-append-only-log-format-and-durability.md). Durability depends on `appendfsync` and host crash behavior; this is **not** multi-node replication.
- **Process boundary:** All state lives in one OS process. Restart + AOF replay restores a best-effort snapshot of logged commands.

## Non-goals (v1)

- Redis Cluster, Sentinel, or replication.
- RESP3, ACLs, TLS, Lua, modules, streams, or the full Redis command surface.
- Redis-compatible AOF/RDB file formats or `redis-check-aof` interoperability.
- Strong multi-tenant isolation or quota enforcement beyond configurable **max connections** and optional **`max_keys`** ([ADR 0007](../adr/0007-runtime-configuration-and-max-keys.md)).

## Related decisions

- [ADR 0004: RESP2 subset and TCP handler](../adr/0004-kitek-resp2-subset-and-tcp-handler.md)
- [ADR 0005: Append-only log format and durability](../adr/0005-kitek-append-only-log-format-and-durability.md)
- [ADR 0006: HTTP Prometheus metrics](../adr/0006-http-prometheus-text-metrics.md)
- [ADR 0007: Runtime configuration and max-keys](../adr/0007-runtime-configuration-and-max-keys.md)

Other numbered ADRs under `docs/adr/` may describe different initiatives in this repository; the ones linked above govern the KiteKV server as implemented today.