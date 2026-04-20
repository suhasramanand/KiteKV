/**
 * Shared light/dark theme toggle for KiteKV static pages.
 * Optional callback: window.kitekvOnThemeChange (async) — e.g. re-render Mermaid on the tour page.
 */
(function () {
  "use strict";

  function getTheme() {
    return document.documentElement.getAttribute("data-theme") === "dark" ? "dark" : "light";
  }

  function syncThemeButton(btn) {
    if (!btn) return;
    var dark = getTheme() === "dark";
    btn.textContent = dark ? "Light mode" : "Dark mode";
    btn.setAttribute("aria-label", dark ? "Switch to light theme" : "Switch to dark theme");
  }

  document.addEventListener("DOMContentLoaded", function () {
    var btn = document.getElementById("theme-toggle");
    syncThemeButton(btn);
    if (!btn) return;
    btn.addEventListener("click", function () {
      var next = getTheme() === "dark" ? "light" : "dark";
      document.documentElement.setAttribute("data-theme", next);
      try {
        localStorage.setItem("kitekv-theme", next);
      } catch (e) {}
      syncThemeButton(btn);
      var cb = window.kitekvOnThemeChange;
      if (typeof cb === "function") {
        Promise.resolve(cb()).catch(function () {});
      }
    });
  });
})();
