// SPDX-License-Identifier: GPL-3.0-only
// 29.12 (zgłoszenie KI5VIR, FTDX10 bez widma): lista DX była pusta („0 / 1947”), bo czekała na ramkę widma. Uruchom z src.
"use strict";
const fs = require("fs"), vm = require("vm"), assert = require("assert");
const app = fs.readFileSync("web/app.js", "utf8");
const cut = (a, b) => { const i = app.indexOf(a), k = app.indexOf(b, i); assert.ok(i >= 0 && k > i, "brak: " + a); return app.slice(i, k); };
const code = cut("const BANDS=", "const BSCODE") + cut("function bandOf(", "\n") + "\n" + cut("function spotsInView(", "let loggedCalls") + cut("function spotOK(", "function renderDX") +
  ";this.list=()=>spotsInView().map(s=>s.c).join(' ')";
const run = (P, vfo, F, view) => {
  const c = { P, F, view, spotNow: 0, loggedCalls: new Set(), curVfo: () => vfo,
    spots: [{ c: "A40", f: 7040000, md: "CW", b: "40m", t: 0 }, { c: "B40", f: 7150000, md: "PHONE", b: "40m", t: 0 }, { c: "C20", f: 14200000, md: "PHONE", b: "20m", t: 0 }] };
  vm.runInNewContext(code, c); return c.list();
};
const eq = assert.strictEqual;
eq(run({ dxRange: "band" }, 7047500, null, {}), "A40 B40", "bez widma: pasmo z VFO");
eq(run({ dxRange: "view" }, 7047500, null, {}), "A40 B40", "bez widma „w widoku” = pasmo");
eq(run({ dxRange: "all" }, 7047500, null, {}), "A40 B40 C20", "wszystko");
eq(run({ dxRange: "band", fMode: "CW" }, 7047500, null, {}), "A40", "filtr emisji działa");
eq(run({ dxRange: "band" }, 0, null, {}), "A40 B40 C20", "bez widma i CAT: wszystkie");
const v = { cs: 7000000, span: 100000, cv: 7050000, v1: 7050000 };
eq(run({ dxRange: "view" }, 7047500, {}, v), "A40", "z widmem bez zmian: w widoku");
eq(run({ dxRange: "band" }, 7047500, {}, v), "A40 B40", "z widmem bez zmian: pasmo");
console.log("spotsnospec OK");
