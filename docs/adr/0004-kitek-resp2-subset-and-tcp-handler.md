# ADR 0004: KiteKV RESP2 subset and TCP handler behavior

## Status

Accepted

## Date

2026-04-18

## Context

KiteKV speaks a **Redis-compatible wire protocol** so standard clients (for example `redis-cli`) can be used for demos and integration checks. Redis documents **RESP2** as the baseline client–server encoding: clients send commands as a **RESP array of bulk strings**; the server replies with RESP types (`+`, `-`, `:`, `$`, `*`). See [Redis serialization protocol specification](https://redis.io/docs/latest/develop/reference/protocol-spec) and [RESP2 specification (redis-specifications)](https://github.com/redis/redis-specifications/blob/master/protocol/RESP2.md).

TCP is a byte stream: a single command may arrive split across multiple reads, so the decoder must be **incremental** (buffered framing), not “assume one `Read` equals one message.”

## Connection and command path

```mermaid
sequenceDiagram
  participant L as TCP listener
  participant G as Conn goroutine
  participant R as bufio Reader
  participant D as RESP decoder
  participant S as Store

  L->>G: Accept net.Conn
  loop until disconnect or error
    G->>R: Refresh read deadline
    R->>D: ReadArrayOfBulkStrings incremental
    D-->>G: command args
    G->>S: Handle write reply
    S-->>G: RESP bytes via bufio Writer
  end
```

## Decision

1. **Protocol version:** Implement **RESP2 only** for v1. No `HELLO`, no RESP3-only types.
2. **Requests:** Accept only a top-level **RESP array of bulk strings** as a command. Reject other top-level types with a simple error reply (`-ERR …`) and continue the connection if recoverable.
3. **Replies:** Use Redis-shaped reply types where practical: `+` / `-` / `:` / `$` / `*` as documented in the RESP2 spec.
4. **Command surface (v1):** `PING`, `SET`, `GET`, `DEL`, `EXISTS`, `EXPIRE`, `TTL` (case-insensitive command names), with Redis-compatible reply shapes for these commands.
5. **TCP handler:** One **goroutine per accepted connection**. Each connection uses `bufio.Reader` / `bufio.Writer` for protocol framing.
6. **Resource limits:** Configurable **maximum concurrent connections** (semaphore). If at capacity, accept then immediately close with an optional inline error or plain close (implementation: close after accept to avoid holding slots without reads).
7. **Timeouts:** Configurable **read deadline** refreshed per command read; optional write deadline on responses to avoid slow-client stalls.

## Alternatives Considered

- **RESP3 first:** Rejected for v1; adds handshake and new types without benefit for the initial command set.
- **Custom text protocol:** Rejected; loses `redis-cli` interoperability and does not meet the learning goal “protocol parsing like Redis.”
- **Epoll/event-loop networking (for example `gnet`):** Rejected for v1; standard library `net` + goroutines is sufficient for the intended scale and keeps the codebase teachable.

## Rationale

RESP2 is stable, well documented, and matches how Redis clients encode commands. Buffered incremental decoding is required for correctness over TCP. Goroutine-per-connection matches common Go practice and is easy to reason about while learning concurrency primitives.

## Consequences

### Positive

- `redis-cli` works against KiteKV for supported commands.
- Clear upgrade path: RESP3 could be introduced behind `HELLO` in a future ADR.

### Negative

- Some Redis commands and multi-key behaviors are intentionally not implemented; clients may send unsupported commands and receive errors.

## AI Context

Drafted by AI assistant; accepted as the working KiteKV protocol baseline for implementation.

## Related

- [ADR 0005: Append-only log format and durability](./0005-kitek-append-only-log-format-and-durability.md)
- [Redis RESP specification](https://redis.io/docs/latest/develop/reference/protocol-spec/)
