# KiteKV visual site

Static **architecture + flows** microsite for KiteKV.

[![Vercel](https://img.shields.io/badge/Deployed%20on-Vercel-000000?style=for-the-badge&logo=vercel&logoColor=white)](https://vercel.com/)
[![HTML](https://img.shields.io/badge/HTML-Static-E34F26?style=for-the-badge&logo=html5&logoColor=white)](https://developer.mozilla.org/en-US/docs/Web/HTML)
[![CSS](https://img.shields.io/badge/CSS-Theme%20tokens-1572B6?style=for-the-badge&logo=css3&logoColor=white)](https://developer.mozilla.org/en-US/docs/Web/CSS)
[![JavaScript](https://img.shields.io/badge/JavaScript-No--build-F7DF1E?style=for-the-badge&logo=javascript&logoColor=000000)](https://developer.mozilla.org/en-US/docs/Web/JavaScript)
[![Mermaid](https://img.shields.io/badge/Diagrams-Mermaid-FF3670?style=for-the-badge&logo=mermaid&logoColor=white)](https://mermaid.js.org/)

Design notes: **[DESIGN.md](./DESIGN.md)**.

## Run locally

From this directory:

```bash
python3 -m http.server 8765
```

Then open **http://localhost:8765** (or use any static file server).

Live deployment: `https://kitekv.vercel.app`

The site defaults to a **light** theme; use the header toggle for dark mode (saved in the browser).

## Contents

| File | Purpose |
|------|---------|
| `index.html` | Visual tour: sections, tabbed flow panels |
| `docs/` | **Product-style docs** (quickstart, configuration, architecture, …) with sidebar + links to repo `docs/` |
| `styles.css` | Layout, typography, light/dark theme tokens |
| `docs.css` | Documentation layout (sidebar, prose, tables) |
| `metrics-charts.css` | Metrics page: KPI cards, bar charts, Mermaid cards |
| `metrics-page.js` | Mermaid init + re-render on theme change (metrics doc) |
| `docs-nav.js` | Injects docs sidebar + top bar on every page under `docs/` |
| `common-theme.js` | Shared theme toggle (used by tour + docs) |
| `app.js` | Mermaid init, diagrams, tabs, tour nav highlight |
| `DESIGN.md` | Design doc (audience, IA, visual system) |

Open **http://localhost:8765/docs/** (or `docs/index.html`) for the documentation hub.

Diagram definitions in `app.js` mirror `docs/architecture/`; update both when you change flows.
