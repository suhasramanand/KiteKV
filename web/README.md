# KiteKV visual site

Static **architecture + flows** microsite for the project. See **[DESIGN.md](./DESIGN.md)** for UX/UI rationale (information architecture, tokens, accessibility).

## Run locally

From this directory:

```bash
python3 -m http.server 8765
```

Then open **http://localhost:8765** (or use any static file server).

## Contents

| File | Purpose |
|------|---------|
| `index.html` | Page structure, sections, tabbed flow panels |
| `styles.css` | Layout, typography, dark theme tokens |
| `app.js` | Mermaid init, diagram injection, tabs, nav highlight |
| `DESIGN.md` | Design doc (audience, IA, visual system) |

Diagram definitions in `app.js` mirror `docs/architecture/`; update both when you change flows.
