# Data flow

This document describes how requests, memory state, and optional disk persistence interact in KiteKV. Wire format and persistence tradeoffs are specified in [ADR 0004](../adr/0004-kitek-resp2-subset-and-tcp-handler.md) and [ADR 0005](../adr/0005-kitek-append-only-log-format-and-durability.md).

## Read path (example: `GET`)

```mermaid
sequenceDiagram
  participant C as Client
  participant TCP as ConnGoroutine
  participant RESP as RESPDecoder
  participant S as Store

  C->>TCP: TCP bytes RESP array
  TCP->>RESP: ReadArrayOfBulkStrings
  RESP->>S: Handle GET args
  Note over S: RLock lazy expiry check
  S->>TCP: WriteBulkString or NullBulk
  TCP->>C: RESP reply
```

1. A **client goroutine** reads from `net.Conn` through a `bufio.Reader` with a per-command read deadline.
2. The **decoder** consumes one RESP2 **array of bulk strings** (the command).
3. The **store** executes the command under `sync.RWMutex` (`RLock` for `GET` on the happy path; may take `Lock` if a key must be lazily removed after expiry).
4. The handler **writes** a RESP2 reply (`$…` bulk string or `$-1` for missing) and flushes the `bufio.Writer`.

There is **no separate cache layer**: the in-memory map is the source of truth.

## Write path (example: `SET`)

```mermaid
sequenceDiagram
  participant C as Client
  participant TCP as ConnGoroutine
  participant S as Store
  participant AOF as AOFFile

  C->>TCP: SET key value
  TCP->>S: Handle SET
  Note over S: Lock maybe evict then mutate map
  S->>AOF: Append framed RESP command
  Note over AOF: optional Sync per policy
  S->>TCP: plus OK
  TCP->>C: plus OK
```

1. Under the store **`Lock`**, if **`max_keys`** is enabled and the `SET` introduces a **new** key while the map is at capacity, one **other** key is deleted first and a **`DEL`** may be appended before the `SET` ([ADR 0007](../adr/0007-runtime-configuration-and-max-keys.md)).
2. The value is written and any previous TTL on that key is cleared (`SET` semantics as implemented).
3. If persistence is enabled and the process is **not** in AOF replay mode, the same critical section **appends** a framed record: `KTA1` + big-endian length + RESP-encoded `SET` command bytes.
4. Depending on `KITEKV_APPEND_FSYNC`, `Sync` may run on every append (`always`), on a timer (`everysec`), or rarely (`no`).
5. The client receives `+OK` after the store work (and append) completes for that command.

`DEL` and `EXPIRE` follow the same pattern: mutation and optional AOF append occur **under one store mutex acquisition**, per ADR 0005.

## TTL and expiry

- **Lazy expiry:** On reads (`GET`, `EXISTS`, `TTL`, etc.), expired keys are detected and removed when observed.
- **Active expiry:** A **background ticker** periodically scans the map and deletes expired entries so idle keys do not retain memory forever.

```mermaid
flowchart TB
  subgraph Lazy["Lazy expiry on read-style commands"]
    R[Command observes key] --> Q{Key expired}
    Q -->|yes| X[Remove under lock]
    Q -->|no| Y[Serve value or TTL reply]
  end
  subgraph Active["Active expiry sweeper"]
    T[Ticker fires] --> S[Scan in-memory map]
    S --> Z[Delete keys past ExpiresAt]
  end
```

Clock basis is **wall clock** (`time.Time`), consistent with a Redis-like teaching model; clock jumps are not specially compensated.

## Startup (AOF replay)

```mermaid
sequenceDiagram
  participant M as main
  participant FS as AOF file
  participant ST as Store
  participant L as TCP listener

  M->>FS: Open for read replay
  loop each framed record
    M->>FS: Read KTA1 plus length plus payload
    M->>ST: Decode RESP apply SET DEL EXPIRE
    Note over ST: replay mode no append
  end
  M->>FS: Reopen or continue for append
  M->>L: Bind and accept clients
```

1. If `KITEKV_AOF_PATH` points at an existing file, the server **replays framed records** using **offset-based reads**, truncates an **incomplete tail** record in the file to the last good offset, **skips** frames that do not decode as a RESP command array, then applies each remaining command to an empty store **without** writing back to the AOF during replay.
2. The append-only writer is opened for subsequent live traffic **after** replay completes.
3. Only then does the TCP listener accept new client connections, so clients never interleave with replay.

## What this is not

- There is **no request batching pipeline** or separate inference cache; older ADRs in this repo (for example batching or unrelated cache strategy) do not describe KiteKV’s data path unless explicitly cross-linked for a future feature.
