# ADR 0007: Runtime configuration (JSON + env) and max-keys capacity

## Status

Accepted

## Date

2026-04-18

## Context

KiteKV originally read **environment variables only** (`internal/config.Load`). Operators and demos benefit from a **checked-in sample config**, reproducible defaults, and a single place to document optional features. Separately, an in-memory store without bounds can grow without bound on hostile or buggy clients; a **simple capacity control** improves teachability (“what happens when RAM is full?”) without committing to full Redis eviction policies in v1.

## Decision

1. **Configuration precedence:** **`hardcoded defaults` → optional JSON file → environment variables** (env **wins** over the file for every field that env sets). This matches common “12-factor” expectations: local `config.json` for defaults, CI/production inject overrides via env.
2. **JSON file:** Optional path via **`-config /path/to.json`** on `kitekvd` or **`KITEKV_CONFIG`** as the default flag value. Schema mirrors env-backed fields (snake_case keys in JSON): `addr`, `max_conns`, `read_timeout`, `write_timeout`, `aof_path`, `append_fsync`, `metrics_addr`, `log_json`, `max_keys`. A sample file lives at repo root: [`config.sample.json`](../../config.sample.json).
3. **`Load` API:** `config.Load(configFile string) (Config, error)` returns an error if the file path is non-empty but unreadable or invalid JSON.
4. **Max keys (`max_keys` / `KITEKV_MAX_KEYS`):** When **`max_keys > 0`**, a **`SET`** that would introduce a **new** key while the store already holds **`max_keys`** entries **evicts one other key** first (implementation uses map iteration order—**allkeys-random**-style, not LRU). If AOF is enabled, eviction appends a **`DEL`** for the evicted key so replay stays consistent. **`max_keys == 0`** means unlimited (default).

## Alternatives Considered

- **Env only:** Simplest; rejected as sole mechanism because it is harder to share a standard dev config in-repo.
- **Strict LRU:** Better UX for cache-like workloads; deferred—requires per-key recency structure and more test surface.
- **Viper / full config frameworks:** Rejected to keep dependencies zero and parsing obvious.

## Rationale

JSON in the stdlib keeps `go.mod` lean. Env override preserves production flexibility. Random eviction under a hard cap is small, testable, and honest about not being Redis LRU.

## Consequences

### Positive

- One file documents all tunables for new contributors.
- Capacity bound is observable (`kitekv_keys_evicted_total` when metrics are enabled).

### Negative

- Two configuration sources can confuse operators if not documented (this ADR + runbooks).
- Eviction policy is not LRU; callers must not assume LRU semantics.

## Related

- [ADR 0005: AOF format](./0005-kitek-append-only-log-format-and-durability.md) — `DEL` logging on eviction.
- [ADR 0006: HTTP metrics](./0006-http-prometheus-text-metrics.md) — `kitekv_keys_evicted_total`.
- [Local development runbook](../runbooks/local-dev.md)
