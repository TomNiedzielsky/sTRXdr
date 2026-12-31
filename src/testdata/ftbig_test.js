// SPDX-License-Identifier: GPL-3.0-only
// Wodospad FT8/FT4 na miejscu dużego (web/ftbig.js): kiedy się przenosi, dokąd, powrót przed nagłówek listy, pamięć wyboru.
"use strict";
const assert = require("assert"), fs = require("fs"), path = require("path"), vm = require("vm");
const web = f => fs.readFileSync(path.join(__dirname, "../web", f), "utf8"), { ftBigOn } = require("../web/ftbig.js");
assert.ok(!ftBigOn(false, true, true, false), "bez kliknięcia nic się nie zmienia");
assert.ok(ftBigOn(true, true, false, false) && ftBigOn(true, false, true, false), "moduł włączony albo kliknięte przed włączeniem");
assert.ok(!ftBigOn(true, false, false, false), "moduł wyłączony: zwykły wodospad");
assert.ok(!ftBigOn(true, true, true, true), "widmo ukryte albo odczepione: wodospad FT zostaje w zakładce");
function start(P, MODV) {
  const cls = new Set(), S = { place: "tab", x: false, saves: 0, vis: true, cls }, el = o => Object.assign({ style: {}, dataset: {}, classList: { toggle: (k, v) => { S.lit = v; } } }, o), cv = el({});
  const E = { ft8Wf: cv, ftBigB: el({ parentElement: { before: c => { assert.strictEqual(c, cv); S.place = "tab"; } } }), wfWrap: { append: (c, x) => { assert.strictEqual(c, cv); S.place = "big"; S.x = true; } } };
  const c = { MODV: MODV || "", T: { pl: {}, en: {} }, P, $: id => E[id], save: () => S.saves++, wfVis: () => S.vis, isFT: m => m === "ft8" || m === "ft4", v1: { active: "" }, setInterval: f => S.tick = f,
    document: { createElement: () => S.xb = el({ remove: () => S.x = false }), body: { classList: { contains: k => cls.has(k), toggle: (k, v) => v ? cls.add(k) : cls.delete(k) } } } };
  c.window = c; c.S3D = { clear: () => S.clr = (S.clr || 0) + 1, apply: () => S.s3off = cls.has("ftBig") };
  vm.createContext(c); vm.runInContext(web("ftbig.js"), c); S.c = c; S.b = E.ftBigB; S.click = b => b.onclick({ currentTarget: { blur() { } } }); return S;
}
const P = {}; let s = start(P); assert.strictEqual(s.place, "tab");
s.click(s.b); assert.ok(s.place === "big" && s.x && s.lit && P.ftBig && s.saves === 1);
assert.ok(s.s3off && !s.clr, "3D wyłączone, gdy w miejscu wodospadu jest FT8/FT4");
assert.ok(/const active=[^\n]*!ftBig\(\)/.test(web("spec3d.js")), "3D pyta o body.ftBig");
s.vis = false; s.tick(); assert.strictEqual(s.place, "tab", "inna zakładka, moduł wyłączony");
s.vis = true; s.tick(); assert.strictEqual(s.place, "tab"); s.click(s.b); assert.strictEqual(s.place, "big");
s.c.v1.active = "ft4"; s.tick(); s.vis = false; s.tick(); assert.strictEqual(s.place, "big", "moduł włączony: zostaje także przy innej zakładce");
s.vis = true; s.c.v1.active = ""; s.tick(); assert.strictEqual(s.place, "tab", "wyłączenie modułu przywraca wodospad, choć widać FT8");
s.c.v1.active = "ft8"; s.tick(); assert.strictEqual(s.place, "big", "następne włączenie: znów na dużym miejscu");
s.cls.add("specHid"); s.tick(); assert.ok(s.place === "tab" && s.b.style.display === "none"); s.cls.delete("specHid"); s.tick(); assert.strictEqual(s.place, "big");
s.click(s.xb); assert.ok(s.place === "tab" && !s.x && !P.ftBig && !s.s3off && s.clr, "przycisk na dużym wodospadzie przywraca, 3D wraca czyste");
s = start({ ftBig: true }); assert.strictEqual(s.place, "tab", "po starcie moduł wyłączony"); s.c.v1.active = "ft8"; s.tick(); assert.strictEqual(s.place, "big", "pamięta po starcie");
assert.ok(/<canvas id="ft8Wf"[^>]*><\/canvas>\s*<div class="ft8cols/.test(web("index.html")), "miejsce powrotu = tuż nad nagłówkiem listy");
console.log("ftbig OK");
