# KiteKV visual site — UX / UI design

## Goal

A **static, no-build** microsite that helps visitors **understand** KiteKV in under five minutes: what runs where, how a request moves, how persistence and metrics fit in, and how to run it. It is **documentation-first**, not a replacement for Redis CLI or Grafana.

## Audience

| Person | Need |
|--------|------|
| **Reviewer / interviewer** | Trust that the project is real: clear architecture, flows, observability story. |
| **New contributor** | Mental model before reading `internal/`; links into ADRs and code. |
| **You (author)** | A single URL (or local `index.html`) to walk someone through the design. |

## Information architecture (single page)

1. **Hero** — Name, one sentence value prop, primary CTA (GitHub) + secondary (run commands).
2. **At a glance** — Four compact **capability cards** (TCP/RESP, store + TTL, AOF, metrics) with icons (Unicode/SVG) and one line each.
3. **Inside the process** — A **horizontal pipeline** (visual strip) from client → listener → codec → store → disk/metrics so the “one OS process” story is instant.
4. **Flows** (main depth) — **Tabbed panels**: each tab = one story (overview diagram, GET, SET, startup replay, TTL, metrics scrape). **Mermaid** renders the same class of diagrams as `docs/architecture/` so docs and site stay aligned.
5. **Persistence strip** — Tiny **record layout** visual (magic + length + payload) + fsync policy bullets.
6. **Config & limits** — Precedence line (defaults → JSON → env), `max_keys` one-liner, link to `config.sample.json`.
7. **Run it** — Copy-paste blocks for `go run`, metrics URL, optional Docker.
8. **Footer** — ADR index, `docs/metrics.md`, license implied by repo.

**No** fake “live cluster” unless we later add optional WebSocket; scope stays honest.

## UX patterns

- **Sticky top nav** with anchor links; **active section** highlighting on scroll (reduced motion: no smooth-scroll hijack if `prefers-reduced-motion`).
- **Tabs** for flows: keyboard navigable (`role="tablist"`, arrow keys optional in v1 click-only is ok but we use buttons with `aria-selected`).
- **Skip link** to main content for keyboard users.
- **Code blocks**: always `user-select: all` friendly font (JetBrains Mono), subtle background, **copy** affordance optional (v1: native selection).

## Visual design system

**Tone:** Calm **infra / terminal** aesthetic—dark canvas, cool accent, high readability. Avoid purple-gradient “AI startup” cliché.

| Token | Role |
|-------|------|
| **Background** | Deep cool gray `#0c0f14` (body), elevated surfaces `#141a22`. |
| **Text** | Primary `#e8eaed`, muted `#8b98a8`, on-accent `#051014`. |
| **Accent** | Cyan-teal `#2dd4bf` (links, active tab, key highlights). |
| **Accent dim** | `rgba(45,212,191,0.12)` for chips and borders. |
| **Warning / data** | Amber `#fbbf24` sparingly for “disk” or AOF callouts. |
| **Font display** | **"DM Sans"** (Google Fonts)—geometric, readable, slightly technical. |
| **Font mono** | **"JetBrains Mono"**—code and diagram labels feel at home. |
| **Radius** | `12px` cards, `10px` buttons; **shadow** soft `0 8px 32px rgba(0,0,0,0.35)`. |
| **Motion** | Tab fade `180ms`; respect `prefers-reduced-motion: reduce` → opacity only or instant. |

**Diagrams:** Mermaid **dark** theme with tweaked `themeVariables` (primary text, line color, node fill) to match our palette so charts do not look pasted from another product.

## UI components (implemented)

- `SiteHeader` — logo mark (CSS kite shape + wordmark), nav links.
- `Hero` — headline, subcopy, button group.
- `CardGrid` — 4-column responsive grid.
- `ProcessStrip` — flex pipeline with connecting gradient line.
- `FlowTabs` — tablist + panels containing diagram mount nodes + prose.
- `Callout` — config precedence, metrics port.
- `Footer` — muted links.

## Content source of truth

Diagram text is **duplicated** from `docs/architecture/` intentionally kept in sync; when architecture changes, update `web/app.js` (or extract shared `.mmd` files in a follow-up).

## Serving

Static files only: `cd web && python3 -m http.server 8080` or any static host (GitHub Pages path `web/` if desired later).
