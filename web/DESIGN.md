# KiteKV visual site — UX / UI design

## Goal

A **static, no-build** microsite that helps visitors **understand** KiteKV in under five minutes: what runs where, how a request moves, how persistence and metrics fit in, and how to run it. It is **documentation-first**, not a replacement for Redis CLI or Grafana.

## Audience

| Person | Need |
|--------|------|
| **Engineers** | Fast mental model: clear architecture, flows, and observability story. |
| **New contributor** | Mental model before reading `internal/`; links into ADRs and code. |
| **Maintainers** | A single URL (or local `index.html`) to walk someone through the design. |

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

**Tone:** **Light by default** (paper-like slate background, white cards, teal accent)—approachable for mixed audiences. **Dark mode** is optional via header toggle; preference is stored in `localStorage` (`kitekv-theme`). Diagrams use Mermaid **neutral** (light) or **dark** theme variables to sit on the matching diagram panel background.

| Token (light) | Role |
|---------------|------|
| **Background** | Soft cool gray page, white elevated surfaces. |
| **Text** | Near-black body, slate muted secondary. |
| **Accent** | Teal `#0d9488` (links, tabs, callouts). |
| **Diagrams** | Light gray panel; Mermaid `neutral` tuned for readability. |

**Dual audience copy pattern:** each major block leads with **plain language** (what a non-engineer should take away), then optional **“Technical detail”** `<details>` or a second paragraph with jargon, code font, and ADR pointers.

**Diagrams:** Re-rendered when switching light/dark so Mermaid colors stay legible on `--diagram-bg`.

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

## Documentation pages (`web/docs/`)

A **second surface** aimed at “product docs”: hub plus focused HTML pages (Quickstart, Configuration, Architecture, Persistence, Metrics, Troubleshooting, Command reference). Each page shares an injected **sidebar** (`docs-nav.js`) and **top bar** (link back to the visual tour, GitHub, theme toggle). Canonical long-form content remains in the repo `docs/` tree; these pages summarize and deep-link.

## Serving

Static files only: `cd web && python3 -m http.server 8765` or any static host (GitHub Pages path `web/` if desired later). Use `/docs/` or `docs/index.html` for the documentation hub.
