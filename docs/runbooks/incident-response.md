# Incident response

KiteKV is a **small single-binary service** with no built-in HA. Use this runbook for on-call expectations when you run it in an environment that matters.

## Severity (suggested)

| Level | Meaning | Example |
|-------|---------|--------|
| **Sev1** | Data loss or total unavailability for all clients | Host disk full with AOF enabled; process crash loop; wrong port exposed. |
| **Sev2** | Degraded service or partial impact | Hit `KITEKV_MAX_CONNS` and new connections rejected; elevated latency under load. |
| **Sev3** | Minor / single-tenant | One bad client; misconfiguration on a non-prod instance. |

Adjust definitions to match your org.

## Triage flow

```mermaid
flowchart TD
  A[Symptom reported] --> B{Process running}
  B -->|no| R[Supervisor logs OOM restart loop]
  B -->|yes| C{TCP PING succeeds}
  C -->|no| N[Port bind firewall address]
  C -->|yes| D{KITEKV_AOF_PATH set}
  D -->|yes| E{Disk space and inode headroom}
  D -->|no| F[Concurrency timeouts max conns]
  E -->|low or full| G[Free space rotate AOF appendfsync load]
  E -->|ok| F
```

## Triage

1. **Is the process up?** — Check PID / container / `systemctl status` (or equivalent).
2. **Can clients connect?** — `redis-cli -h <host> -p <port> PING` or `nc`/TCP check to `KITEKV_ADDR`.
3. **Disk / AOF** — If `KITEKV_AOF_PATH` is set, check free space and file growth; `appendfsync=always` increases write load.
4. **Logs / metrics** — `kitekvd` uses **`log/slog`** (text or JSON via `KITEKV_LOG_JSON`). If **`KITEKV_METRICS_ADDR`** is set, scrape **`GET /metrics`** for errors, latency histograms, and AOF append time ([ADR 0006](../adr/0006-http-prometheus-text-metrics.md)).

## Rollback / mitigation

- **Restart** the binary; in-memory keys not in AOF are lost.
- **Stop writes** by stopping clients or blocking the port at the firewall/load balancer if needed.
- **Restore from AOF** only if you have a **known-good copy** of the AOF file; replay happens automatically on startup when the path is set.

## Communication

- Record timeline, impact, and root cause in your ticket system.
- If an architectural or durability decision changes, capture it in an ADR under [`docs/adr/`](../adr/).

## Follow-ups

- Add dashboards (connections, command rate, AOF fsync errors) as you mature the deployment.
- Link on-call rotations and escalation paths here when defined.
