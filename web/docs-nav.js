/**
 * Injects the documentation sidebar + top bar for all pages under web/docs/.
 */
(function () {
  "use strict";

  var GH = "https://github.com/suhasramanand/KiteKV";

  var LINKS = [
    { href: "index.html", label: "Documentation home" },
    { href: "quickstart.html", label: "Quickstart" },
    { href: "configuration.html", label: "Configuration" },
    { href: "architecture.html", label: "Architecture" },
    { href: "protocol.html", label: "Protocol" },
    { href: "persistence.html", label: "Persistence (AOF)" },
    { href: "reliability.html", label: "Reliability" },
    { href: "metrics.html", label: "Metrics & charts" },
    { href: "performance.html", label: "Performance" },
    { href: "roadmap.html", label: "Roadmap" },
    { href: "decisions.html", label: "Design decisions" },
    { href: "limitations.html", label: "Limitations" },
    { href: "troubleshooting.html", label: "Troubleshooting" },
    { href: "reference.html", label: "Command reference" },
  ];

  function currentPage() {
    var path = location.pathname || "";
    if (path.endsWith("/")) path = path.slice(0, -1);
    var m = path.match(/([^/]+\.html)$/);
    if (m) return m[1];
    if (path.endsWith("docs")) return "index.html";
    return "index.html";
  }

  document.addEventListener("DOMContentLoaded", function () {
    var topHost = document.getElementById("docs-topbar-host");
    var sideHost = document.getElementById("docs-sidebar-host");
    var page = currentPage();

    if (topHost) {
      topHost.innerHTML =
        '<header class="docs-topbar">' +
        '<a class="docs-topbar-brand" href="../index.html"><span class="docs-topbar-kite" aria-hidden="true">◇</span> KiteKV</a>' +
        '<span class="docs-topbar-sep">/</span>' +
        '<span class="docs-topbar-title">Documentation</span>' +
        '<span class="docs-topbar-spacer"></span>' +
        '<a class="docs-topbar-link" href="../index.html">Visual tour</a>' +
        '<a class="docs-topbar-link" href="' +
        GH +
        '" rel="noopener noreferrer" target="_blank">GitHub</a>' +
        '<button type="button" class="theme-toggle" id="theme-toggle" aria-label="Switch color theme">Dark mode</button>' +
        "</header>";
    }

    if (sideHost) {
      var nav = document.createElement("nav");
      nav.className = "docs-sidebar-nav";
      nav.setAttribute("aria-label", "Documentation sections");
      LINKS.forEach(function (item) {
        var a = document.createElement("a");
        a.href = item.href;
        a.textContent = item.label;
        if (item.href === page) a.classList.add("is-active");
        nav.appendChild(a);
      });
      var gh = document.createElement("div");
      gh.className = "docs-sidebar-footer";
      gh.innerHTML =
        '<p class="docs-sidebar-note">Canonical deep-dives live in the repo under <code>docs/</code>.</p>' +
        '<a class="docs-external" href="' +
        GH +
        '/tree/main/docs" rel="noopener noreferrer" target="_blank">Browse docs on GitHub →</a>';
      sideHost.appendChild(nav);
      sideHost.appendChild(gh);
    }
  });
})();
