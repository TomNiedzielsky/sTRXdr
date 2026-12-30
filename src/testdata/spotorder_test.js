// SPDX-License-Identifier: GPL-3.0-only
// Kliknięcie spotu (okno i telefon): najpierw częstotliwość, potem emisja. Odwrotnie radio zapisywało emisję spotu
// na poprzednim paśmie, np. USB na 40 m. Uruchom z src: node testdata/spotorder_test.js
"use strict";
const fs = require("fs"), vm = require("vm"), assert = require("assert");
const cut = (s, a, b) => { const i = s.indexOf(a), k = s.indexOf(b, i); assert.ok(i >= 0 && k > i, "brak: " + a); return s.slice(i, k); };
const run = (code, md, spots) => {
  const sent = [], timers = new Map(); let n = 0;
  const ctx = { sent, P: {}, catState: { connected: true, md }, rig: { connected: true, md }, send: m => sent.push(m.cmd + ":" + (m.hz || m.value)), window: {},
    performance: { now: () => 0 }, setTimeout: f => { timers.set(++n, f); return n; }, clearTimeout: i => timers.delete(i), $: () => ({}), fmtVFO: String, tuneSrc: () => "", L: () => ({}), showToast() {}, toast() {}, t: String };
  vm.runInNewContext(code, ctx);
  for (const s of spots) ctx.click(s);
  for (const f of timers.values()) f();
  return sent.join(" ");
};
const app = fs.readFileSync("web/app.js", "utf8"), m = fs.readFileSync("web/m/m.js", "utf8");
const pc = "const vfoTop=()=>75e6;let lastTuneHz,lastTuneT,tunePend,tuneSrcLast,tuneTimer=0;" + cut(app, "function spotClick(", "// ---------------- Strojenie") + cut(app, "function canTune(", "const SRCN") + cut(app, "function tuneTo(", "function xToHz(") + ";this.click=spotClick";
const tel = cut(m, "function canTune(", "function curVfo(") + cut(m, "function tuneTo(", "for(const c of [spec,wf])") + cut(m, "function spotTune(", '$("spots")') + ";this.click=spotTune";
for (const [name, code] of [["okno", pc], ["telefon", tel]]) {
  assert.strictEqual(run(code, "1", [{ f: 14250000, md: "PHONE", c: "A" }]), "tune:14250000 mode:2", name + ": z 40 m na 20 m");
  assert.strictEqual(run(code, "2", [{ f: 7100000, md: "PHONE", c: "A" }]), "tune:7100000 mode:1", name + ": z 20 m na 40 m");
  assert.strictEqual(run(code, "2", [{ f: 14250000, md: "PHONE", c: "A" }]), "tune:14250000", name + ": emisja już dobra");
  assert.strictEqual(run(code, "1", [{ f: 7020000, md: "CW", c: "A" }, { f: 14020000, md: "CW", c: "B" }]), "tune:7020000 mode:3 tune:14020000 mode:3", name + ": dwa spoty");
}
console.log("spotorder OK");
