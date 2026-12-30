// SPDX-License-Identifier: GPL-3.0-only
// 30.12 (zgłoszenie SP9AQF): setki wierszy listy DX, także w schowanej zakładce, zatrzymywały okno w Edge na 5–10 s
// i nadawanie FT8 się urywało. Uruchom z src.
"use strict";
const fs = require("fs"), vm = require("vm"), eq = require("assert").strictEqual;
const app = fs.readFileSync("web/app.js", "utf8");
const i = app.indexOf("let dxMax="), a = i >= 0 ? i : app.indexOf("function renderDX("), k = app.indexOf('$("dxList").addEventListener("click"', a);
const h = {}, els = { dxList: { scrollTop: 0, clientHeight: 500, scrollHeight: 5000, addEventListener: (e, f) => { h[e] = f; } }, dxFoot: {},
  sideTabs: { addEventListener: (e, f) => { h.tab = f; } } };
const c = { P: { side: "dx" }, window: {}, spotNow: 0, maxAge: 30, F: null, status: null, loggedCalls: new Set(), curVfo: () => 0, fmtHM: () => "", esc: s => s, SRCN: {}, view: {},
  L: () => ({ noSpots: "brak", spotsN: "spotów" }), $: id => els[id], paneVis: m => c.P.side === m, setTimeout: f => f() };
c.spots = Array.from({ length: 780 }, (_, n) => ({ c: "K" + n, f: 7e6 + n * 1000, b: "40m", md: "CW", t: 0 }));
c.spotsInView = () => c.spots;
vm.runInNewContext(app.slice(a, k), c);
const rows = () => (els.dxList.innerHTML.match(/class="dxRow/g) || []).length;
c.renderDX(); eq(rows(), 100, "na początek 100 wierszy");
eq(els.dxFoot.textContent.startsWith("780 / 780"), true, "licznik pokazuje wszystkie");
eq(els.dxList._vis.length, 780, "kliknięcie wiersza zna całą listę");
els.dxList.scrollTop = 4400; h.scroll(); eq(rows(), 200, "przewijanie w dół dokłada następne");
c.renderDX(); eq(rows(), 200, "odświeżenie nie skraca listy, gdy użytkownik czyta");
els.dxList.scrollTop = 0; h.scroll(); c.renderDX(); eq(rows(), 100, "na górze znowu 100");
c.P.side = "ft8"; c.renderDX(); eq(rows(), 0, "schowana zakładka nie rysuje listy");
c.P.side = "dx"; h.tab(); eq(rows(), 100, "po powrocie na DX lista od razu jest");
c.spots = []; c.renderDX(); eq(els.dxList.innerHTML.includes("brak"), true, "pusta lista: napis");
console.log("dxrows OK");
