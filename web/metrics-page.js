/**
 * Mermaid charts on the metrics documentation page (theme-aware).
 */
(function () {
  "use strict";

  function getTheme() {
    return document.documentElement.getAttribute("data-theme") === "dark" ? "dark" : "light";
  }

  function mermaidInitConfig() {
    var dark = getTheme() === "dark";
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
      },
    };
  }

  var defs = {
    "m-chart-store-ns":
      'xychart-beta\n    title "Store micro-benchmarks (ns/op)"\n    x-axis [Ping, Set, GetHit, GetMiss, SetGet]\n    y-axis "ns/op" 0 --> 1500\n    bar [354.4, 396.9, 520.1, 363.1, 1364]',
    "m-chart-store-mops":
      'xychart-beta\n    title "Approx. throughput (Mops per logical iteration)"\n    x-axis [Ping, Set, GetHit, GetMiss, SetGet]\n    y-axis "Mops" 0 --> 3.0\n    bar [2.82, 2.52, 1.92, 2.75, 0.73]',
    "m-chart-protocol-ns":
      'xychart-beta\n    title "RESP codec (ns/op)"\n    x-axis [Encode, Decode, ReadArr]\n    y-axis "ns/op" 0 --> 500\n    bar [86.29, 443.6, 462.1]',
    "m-chart-setget":
      'xychart-beta\n    title "SET + GET pair latency (ns/op)"\n    x-axis [StoreOnly, TCPLoopback]\n    y-axis "ns/op" 0 --> 90000\n    bar [1364, 81113]',
    "m-chart-store-b":
      'xychart-beta\n    title "Store allocation (B/op)"\n    x-axis [Ping, Set, GetHit, GetMiss, SetGet]\n    y-axis "B/op" 0 --> 9000\n    bar [4177, 4177, 4169, 4160, 8347]',
    "m-chart-protocol-b":
      'xychart-beta\n    title "Protocol allocation (B/op)"\n    x-axis [Encode, Decode, ReadArr]\n    y-axis "B/op" 0 --> 5000\n    bar [120, 4360, 4312]',
    "m-chart-coverage-pie":
      'pie title Integration cover of internal packages\n    "Covered" : 65.5\n    "Not covered" : 34.5',
  };

  var renderSeq = 0;

  async function mountDiagram(containerId, definition) {
    var el = document.getElementById(containerId);
    if (!el || !definition || !window.mermaid) return;
    var id = "mermaid-metrics-" + ++renderSeq;
    try {
      var out = await mermaid.render(id, definition);
      el.innerHTML = out.svg;
    } catch (e) {
      el.innerHTML =
        '<p style="color:#dc2626;padding:0.75rem;font-family:var(--mono);font-size:0.8rem;">Chart error: ' +
        String((e && e.message) || e) +
        "</p>";
    }
  }

  async function renderAllDiagrams() {
    if (!window.mermaid) return;
    mermaid.initialize(mermaidInitConfig());
    var ids = Object.keys(defs);
    for (var i = 0; i < ids.length; i++) {
      var el = document.getElementById(ids[i]);
      if (el) el.innerHTML = "";
    }
    for (var j = 0; j < ids.length; j++) {
      var cid = ids[j];
      await mountDiagram(cid, defs[cid]);
    }
  }

  document.addEventListener("DOMContentLoaded", function () {
    window.kitekvOnThemeChange = renderAllDiagrams;
    renderAllDiagrams();
  });
})();
