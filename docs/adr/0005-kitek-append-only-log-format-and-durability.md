# ADR 0005: KiteKV append-only log format and durability

## Status

Accepted

## Date

2026-04-18

## Context

KiteKV needs **durable replay** of mutating operations for learning write-ahead logging (WAL) tradeoffs. Redis documents **AOF (Append Only File)** persistence at a high level in [Redis persistence](https://redis.io/docs/latest/management/persistence/). Redis AOF is **RESP-encoded** and integrated with Redis command semantics (including `SELECT`, replication markers in some modes, etc.).

KiteKV v1 **does not** target binary compatibility with `redis-check-aof` or Redis AOF files. That keeps the implementation small while still teaching the core idea: append mutating commands, replay on startup.

**Framing requirement:** AOF records must not rely on **newline-delimited** “lines,” because RESP bulk strings are binary-safe and may contain `\n` bytes.

## On-disk record layout

```mermaid
flowchart LR
  M["4 bytes magic KTA1"] --> L["4 bytes uint32 BE payload length"]
  L --> P["payload RESP2 array one command"]
```

## Live write versus replay

```mermaid
flowchart TB
  subgraph Live["Live traffic"]
    C[Client command] --> ST[Store mutate under Lock]
    ST --> A[Append framed record]
    A --> F{appendfsync}
    F -->|always| SY[File.Sync]
    F -->|everysec| BG[Periodic Sync goroutine]
    F -->|no| OS[OS page cache]
    ST --> R[RESP reply to client]
  end
  subgraph Boot["Startup replay"]
    RD[Read next record] --> DEC[Decode RESP]
    DEC --> AP[Apply SET DEL EXPIRE no AOF append]
  end
```

## Decision

1. **Format:** A **Kite-native** append-only log with explicit per-record framing:
   - Magic: 4 ASCII bytes **`KTA1`**
   - **UInt32 big-endian** `payload_len` (length of the following bytes only)
   - **Payload:** a single RESP2 **array value** encoding one command (same bytes a client would send as one request frame: `*N\r\n$...\r\n...`)
2. **Logged commands:** `SET`, `DEL`, `EXPIRE` (each logged after it succeeds in memory, see ordering below). **`DEL`** is also logged when **`max_keys`** eviction removes a key ([ADR 0007](./0007-runtime-configuration-and-max-keys.md)).
3. **Fsync policy (v1):** Configurable **`appendfsync`-style** behavior:
   - `always`: `fsync` (via `File.Sync`) after each appended record (slowest, strongest durability on a single machine).
   - `everysec`: append without syncing every write; a background timer calls `Sync` periodically (Redis-like tradeoff; **not** a full Redis reimplementation of the policy).
   - `no`: rely on OS page cache (fastest, weakest).
4. **Lock ordering:** Under the store’s **`Lock`** (same critical section as the mutation): apply the in-memory change, append the framed record to the AOF, then optionally `Sync` per policy, then release `Lock`. This avoids reordering between memory and disk and prevents publishing a response before the mutation is stable **when** `always` is selected (still not a distributed system guarantee).
5. **Replay:** On startup, before accepting client connections, read framed records and apply them without re-appending to the AOF (internal **`replaying`** flag). **Implementation (post-ADR):** file replay uses **offset-based reads** (`ReadNextFromFile`) so a **truncated last record** after a crash does not corrupt the read cursor; the open AOF file is **`Truncate`**d back to the last complete record offset before the append writer is attached. **Undecodable payloads** (framed length valid but bytes not a RESP command array) are **skipped** to recover from partial corruption while keeping earlier records. Mid-file garbage that breaks magic/alignment still fails startup (no resync scan in v1).
6. **TTL semantics on replay:** Logged `EXPIRE` replays as `EXPIRE`; logged `SET` restores value and clears expiry unless extended later with `SET` options. Wall-clock based expiry (`time.Time`) is documented as **best-effort** across restarts if the system clock jumps.

## Alternatives Considered

- **Byte-for-byte Redis AOF compatibility:** Rejected for v1 due to scope (Redis version differences, auxiliary commands, multi-db semantics).
- **JSON lines per command:** Rejected; awkward for binary-safe values and escaping rules.
- **Length-prefixed raw key/value tuples without RESP:** Rejected; would duplicate a second encoding; RESP payload reuse keeps one codec.

## Rationale

Length-prefixed RESP payloads are newline-safe, self-describing, and reuse the project’s RESP parser for replay. A Kite-native magic prefix makes accidental mis-identification with Redis AOF files unlikely.

## Consequences

### Positive

- Clear, implementable on-disk format; safe for arbitrary bulk string contents.
- Replay path exercises the same command execution logic as the network path.

### Negative

- Standard Redis AOF tools will not validate KiteKV files.
- `everysec` still allows up to ~1s of loss on crash (plus OS behavior), matching the pedagogical tradeoff rather than full Redis parity.

## AI Context

Drafted by AI assistant; framing and non-Redis-compat scope chosen to satisfy the “no ambiguous newline AOF records” requirement from planning.

## Related

- [ADR 0004: KiteKV RESP2 subset and TCP handler](./0004-kitek-resp2-subset-and-tcp-handler.md)
- [ADR 0007: Runtime configuration and max-keys](./0007-runtime-configuration-and-max-keys.md)
- [Redis persistence (AOF overview)](https://redis.io/docs/latest/management/persistence/)
