# Architecture Decision Records

One decision per numbered file. Update this index when you add or supersede an ADR.

```mermaid
flowchart TB
  subgraph KiteKV["KiteKV server today"]
    A4[ADR 0004 RESP2 TCP]
    A5[ADR 0005 AOF durability]
    A6[ADR 0006 HTTP metrics]
    A7[ADR 0007 Config max-keys]
  end
  subgraph Serving["Model serving"]
    A1[ADR 0001 Triton]
  end
  subgraph Proposed["Proposed not tied to kitekvd"]
    A2[ADR 0002 KV cache]
    A3[ADR 0003 Request batching]
  end
  A3 -.-> A1
```

- [ADR 0001: Use Triton for Model Serving](./0001-use-triton-for-inference.md)
- [ADR 0002: KV Cache Strategy](./0002-kv-cache-strategy.md)
- [ADR 0003: Request Batching Model](./0003-request-batching-model.md)
- [ADR 0004: KiteKV RESP2 subset and TCP handler](./0004-kitek-resp2-subset-and-tcp-handler.md)
- [ADR 0005: KiteKV append-only log format and durability](./0005-kitek-append-only-log-format-and-durability.md)
- [ADR 0006: HTTP Prometheus text metrics](./0006-http-prometheus-text-metrics.md)
- [ADR 0007: Runtime configuration and max-keys](./0007-runtime-configuration-and-max-keys.md)
