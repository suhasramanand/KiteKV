/**
 * KiteKV visual site — Mermaid diagrams, tabs, nav highlight, light/dark theme.
 */
(function () {
  "use strict";

  const diagrams = {
    overview: `flowchart TB
      subgraph External["External"]
        Cli["TCP clients"]
      end
      subgraph Process["kitekvd single process"]
        E["cmd + config"]
        SV["listener + handlers"]
        PR["RESP2 codec"]
        ST["store map TTL eviction"]
        PS["AOF writer optional"]
        MT["Prometheus /metrics"]
        E --> SV
        SV --> PR
        PR --> ST
        ST --> PS
        SV --> MT
      end
      Cli <-->|RESP2| SV
      PS <-->|append| Disk["Local AOF file"]`,

    get: `sequenceDiagram
      participant C as Client
      participant TCP as ConnHandler
      participant RESP as RESPDecoder
      participant S as Store
      C->>TCP: TCP bytes
      TCP->>RESP: ReadArrayOfBulkStrings
      RESP->>S: Handle GET
      Note over S: RLock lazy expiry
      S->>TCP: WriteBulk or NullBulk
      TCP->>C: RESP reply`,

    set: `sequenceDiagram
      participant C as Client
      participant TCP as ConnHandler
      participant S as Store
      participant AOF as AOFFile
      C->>TCP: SET key val
      TCP->>S: Handle SET
      Note over S: Lock evict-if-needed mutate
      S->>AOF: Append framed SET
      Note over AOF: fsync per policy
      S->>TCP: plus OK
      TCP->>C: plus OK`,

    startup: `sequenceDiagram
      participant M as main
      participant FS as AOF file
      participant ST as Store
      participant L as TCP listener
      M->>FS: replay from offset 0
      loop framed records
        M->>FS: KTA1 len payload
        M->>ST: decode apply SET DEL EXPIRE
        Note over ST: replay no append
      end
      M->>FS: truncate partial tail
      M->>L: bind accept clients`,

    ttl: `flowchart TB
      subgraph Lazy["Lazy on read"]
        R[Read path hits key] --> Q{Expired?}
        Q -->|yes| X[Delete under lock]
        Q -->|no| Y[Return value or TTL]
      end
      subgraph Active["Background sweeper"]
        T[Ticker] --> S[Scan map]
        S --> Z[Drop past ExpiresAt]
      end`,

    metrics: `flowchart LR
      subgraph KV["kitekvd"]
        R["TCP Redis port"]
        H["HTTP /metrics"]
      end
      Apps["redis-cli apps"] --> R
      Prom["Prometheus curl"] --> H`,
  };

  const diagramIds = [
    ["diagram-overview", diagrams.overview],
    ["diagram-get", diagrams.get],
    ["diagram-set", diagrams.set],
    ["diagram-startup", diagrams.startup],
    ["diagram-ttl", diagrams.ttl],
    ["diagram-metrics", diagrams.metrics],
  ];

  let renderSeq = 0;

  function getTheme() {
    return document.documentElement.getAttribute("data-theme") === "dark" ? "dark" : "light";
  }

  function mermaidInitConfig() {
    const dark = getTheme() === "dark";
    if (dark) {
      return {
        startOnLoad: false,
        theme: "dark",
        securityLevel: "loose",
        fontFamily: "JetBrains Mono, ui-monospace, monospace",
        themeVariables: {
          darkMode: true,
          background: "#0f1318",
          primaryColor: "#1e293b",
          primaryTextColor: "#e8eaed",
          primaryBorderColor: "#334155",
          lineColor: "#64748b",
          secondaryColor: "#13232a",
          tertiaryColor: "#0f172a",
          noteBkgColor: "#1a222d",
          noteTextColor: "#94a3b8",
          actorBkg: "#1a222d",
          actorBorder: "#2dd4bf",
          actorTextColor: "#e8eaed",
          signalColor: "#94a3b8",
        },
      };
    }
    return {
      startOnLoad: false,
      theme: "neutral",
      securityLevel: "loose",
      fontFamily: "DM Sans, system-ui, sans-serif",
      themeVariables: {
        primaryColor: "#e0f2fe",
        primaryTextColor: "#0f172a",
        primaryBorderColor: "#7dd3fc",
        lineColor: "#64748b",
        secondaryColor: "#f1f5f9",
        tertiaryColor: "#f8fafc",
        noteBkgColor: "#fef9c3",
        noteTextColor: "#713f12",
        actorBkg: "#f8fafc",
        actorBorder: "#0d9488",
        actorTextColor: "#0f172a",
        signalColor: "#475569",
      },
    };
  }

  async function mountDiagram(containerId, definition) {
    const el = document.getElementById(containerId);
    if (!el || !definition || !window.mermaid) return;
    const id = "mermaid-render-" + ++renderSeq;
    try {
      const { svg } = await mermaid.render(id, definition);
      el.innerHTML = svg;
    } catch (e) {
      el.innerHTML =
        '<p style="color:#dc2626;padding:1rem;font-family:var(--mono);font-size:0.85rem;">Diagram error: ' +
        String(e.message || e) +
        "</p>";
    }
  }

  async function renderAllDiagrams() {
    mermaid.initialize(mermaidInitConfig());
    for (const [id, def] of diagramIds) {
      const el = document.getElementById(id);
      if (el) el.innerHTML = "";
    }
    for (const [id, def] of diagramIds) {
      await mountDiagram(id, def);
    }
  }

  function setupTabs() {
    const tabs = Array.from(document.querySelectorAll(".flow-tab"));
    const panels = Array.from(document.querySelectorAll(".flow-panel"));
    if (!tabs.length || !panels.length) return;

    function selectTab(tabId) {
      const panelId = tabId.replace(/^tab-/, "panel-");
      tabs.forEach((t) => {
        const on = t.id === tabId;
        t.setAttribute("aria-selected", on ? "true" : "false");
        t.tabIndex = on ? 0 : -1;
      });
      panels.forEach((p) => {
        const on = p.id === panelId;
        p.classList.toggle("is-active", on);
        p.setAttribute("aria-hidden", on ? "false" : "true");
      });
    }

    tabs.forEach((tab) => {
      tab.addEventListener("click", () => selectTab(tab.id));
      tab.addEventListener("keydown", (e) => {
        if (e.key !== "ArrowRight" && e.key !== "ArrowLeft") return;
        e.preventDefault();
        const i = tabs.indexOf(tab);
        const next = e.key === "ArrowRight" ? tabs[i + 1] || tabs[0] : tabs[i - 1] || tabs[tabs.length - 1];
        next.focus();
        selectTab(next.id);
      });
    });
  }

  function setupNavHighlight() {
    const links = document.querySelectorAll(".nav-links a[href^='#']");
    const sections = [...links]
      .map((a) => document.querySelector(a.getAttribute("href")))
      .filter(Boolean);
    if (!sections.length) return;

    const obs = new IntersectionObserver(
      (entries) => {
        const visible = entries.filter((e) => e.isIntersecting).sort((a, b) => b.intersectionRatio - a.intersectionRatio)[0];
        if (!visible) return;
        const id = visible.target.getAttribute("id");
        links.forEach((a) => {
          if (a.getAttribute("href") === "#" + id) {
            a.setAttribute("aria-current", "page");
          } else {
            a.removeAttribute("aria-current");
          }
        });
      },
      { rootMargin: "-38% 0px -42% 0px", threshold: [0, 0.1, 0.25] }
    );
    sections.forEach((s) => obs.observe(s));
  }

  document.addEventListener("DOMContentLoaded", async () => {
    window.kitekvOnThemeChange = renderAllDiagrams;
    setupTabs();
    setupNavHighlight();
    await renderAllDiagrams();
  });
})();
