// SPDX-License-Identifier: GPL-3.0-only
// Nowy, pusty profil okna (web/app.js): ustawienia wyglądu i język biorą się z pliku sTRXdr.json, a wartości domyślne
// zapisane przy starcie przez moduły (np. psk.js) nie nadpisują tego pliku.
const assert = require("assert"), fs = require("fs"), path = require("path"), vm = require("vm");
const app = fs.readFileSync(path.join(__dirname, "../web/app.js"), "utf8");
const cut = (a, b) => { const i = app.indexOf(a), j = app.indexOf(b, i); assert.ok(i >= 0 && j > i, a); return app.slice(i, j) };
const src = cut("const DEF={", "// 2.1.0: format godziny") + cut("function save()", "\n") + "\n" + cut("let serverCfg=null", "function selectPort") + "\nthis.get=()=>P;this.save=save;this.applyConfig=applyConfig";
function okno(zapis) {
  const store = (o) => ({ o, getItem: (k) => (k in o ? o[k] : null), setItem(k, v) { o[k] = String(v) } });
  const c = { localStorage: store(zapis ? { sTRXdr: JSON.stringify(zapis) } : {}), sessionStorage: store({}), sent: [], timers: [], reloads: 0 };
  Object.assign(c, { window: c, $: () => ({}), fillCWPort() {}, clearTimeout() { c.timers = [] }, setTimeout(f) { c.timers.push(f) }, send: (m) => c.sent.push(JSON.parse(JSON.stringify(m))), location: { reload() { c.reloads++ } } });
  c.tik = () => { const t = c.timers; c.timers = []; t.forEach((f) => f()) };
  vm.runInNewContext(src, c); c.ls = () => JSON.parse(c.localStorage.getItem("sTRXdr")); return c }
const ui = { theme: "light", palette: "gray", lang: "en", glowV2: 1, cpuV2: 1 };
// pusty profil + zapis przy starcie: plik nietknięty, po nadejściu ustawień okno je przejmuje i raz się przeładowuje
{ const o = okno(); o.save(); o.tik(); assert.deepStrictEqual(o.sent, []);
  o.applyConfig({ ui }); assert.strictEqual(o.reloads, 1); assert.deepStrictEqual([o.ls().theme, o.ls().palette, o.ls().lang], ["light", "gray", "en"]) }
// okno używane: własne ustawienia zostają, zapis idzie do pliku jak dotąd
{ const o = okno({ theme: "dark", glowV2: 1, cpuV2: 1, aIn: "x" }); o.applyConfig({ ui }); assert.strictEqual(o.reloads, 0); assert.strictEqual(o.ls().theme, "dark");
  o.save(); o.tik(); assert.strictEqual(o.sent.length, 1); assert.strictEqual(o.sent[0].ui.theme, "dark") }
// pierwsza instalacja (plik bez ustawień okna): język z instalatora tylko raz, późniejszy wybór użytkownika zostaje, zapis działa
for (const pusty of [undefined, {}]) { const o = okno(); o.save(); o.applyConfig({ ui: pusty, langHint: "en" }); assert.strictEqual(o.get().lang, "en"); assert.strictEqual(o.reloads, 0);
  o.get().lang = "pl"; o.save(); o.tik(); o.applyConfig({ ui: pusty, langHint: "en" }); assert.strictEqual(o.get().lang, "pl"); assert.strictEqual(o.sent.length, 1) }
