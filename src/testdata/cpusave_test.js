// SPDX-License-Identifier: GPL-3.0-only
// „Oszczędzaj procesor” (web/cpusave.js): ograniczenie rysowania do ok. 30 klatek na sekundę.
const assert = require("assert"), fs = require("fs"), path = require("path");
const { cpuGate } = require("../web/cpusave.js");
// ile klatek na sekundę zostaje przy monitorze hz (z drobnym drżeniem czasu klatek)
const fps = (hz, on) => { const g = cpuGate(() => on); let n = 0; for (let i = 0; i < hz * 10; i++) if (!g(1000 + i * 1000 / hz + (i % 3 - 1) * 0.4)) n++; return n / 10 };
assert.strictEqual(fps(60, false), 60); assert.strictEqual(fps(144, false), 144); // wyłączone = bez zmian
assert.ok(Math.abs(fps(60, true) - 30) < 0.5, "60 Hz: " + fps(60, true));
for (const hz of [75, 120, 144, 165, 240]) { const f = fps(hz, true); assert.ok(f >= 24 && f <= 33.4, hz + " Hz: " + f) }
assert.ok(Math.abs(fps(30, true) - 30) < 0.5, "monitor 30 Hz bez strat");
// wszystkie pętle w jednej klatce dostają tę samą odpowiedź
{ const g = cpuGate(() => true); assert.deepStrictEqual([g(100), g(100), g(116), g(116), g(133), g(133)], [false, false, true, true, false, false]) }
// włączenie w trakcie i cofnięty zegar nie zatrzymują rysowania
{ let on = false; const g = cpuGate(() => on); g(5000); on = true; assert.strictEqual(g(5016), false); assert.strictEqual(g(10), false) }
// każda pętla rysująca pyta o pominięcie i sama prosi o następną klatkę; pedał PTT nie jest spowalniany
const web = (f) => fs.readFileSync(path.join(__dirname, "../web", f), "utf8");
assert.match(web("app.js"), /function loop\(now\)\{\s*if\(window\.cpuSkip&&cpuSkip\(now\)\)\{requestAnimationFrame\(loop\);return\}/);
assert.match(web("v1.js"), /function smAnim\(t\)\{if\(window\.cpuSkip&&cpuSkip\(t\)\)\{requestAnimationFrame\(smAnim\);return\}/);
assert.match(web("smval.js"), /function frame\(t\)\{if\(window\.cpuSkip&&window\.cpuSkip\(t\)\)\{requestAnimationFrame\(frame\);return\}/);
assert.match(web("bbplayer.js"), /function draw\(t\)\{requestAnimationFrame\(draw\);if\(window\.cpuSkip&&cpuSkip\(t\)\)return;/);
assert.strictEqual(web("app.js").match(/if\(P\.glow\)/g).length, 2); // Poświata działa niezależnie od oszczędzania
// „Oszczędzaj procesor”: domyślnie włączone, raz włączone u obecnych użytkowników, ręczne wyłączenie zostaje
{ const a = web("app.js"), m = a.match(/^if\(!P\.cpuV2\).*$/m)[0], run = (P) => { new Function("P", m)(P); return P };
  assert.match(a, /glow:false,cpuSave:true,/);
  assert.strictEqual(run({}).cpuSave, true); assert.strictEqual(run({ cpuSave: false }).cpuSave, true); assert.strictEqual(run({ cpuSave: false, cpuV2: 1 }).cpuSave, false) }
assert.ok(!/cpuSkip/.test(web("panel.js")), "padLoop (PTT) bez ograniczenia");
// Poświata: domyślnie wyłączona, raz wyłączona u obecnych użytkowników, ponowne włączenie zostaje
{ const a = web("app.js"), m = a.match(/^if\(!P\.glowV2\).*$/m)[0], run = (P) => { new Function("P", m)(P); return P };
  assert.match(a, /center:true,glow:false,/); assert.match(web("look.js"), /glow:false,smStyle/);
  assert.strictEqual(run({ glow: true }).glow, false); assert.strictEqual(run({ glow: true, glowV2: 1 }).glow, true) }
// pasek S: jedna animacja (smval.js), bez drugiej w stylach – inaczej okno maluje się 60×/s także przy oszczędzaniu
{ const css = web("v1.css"); assert.ok(!/transition/.test(css.match(/^\.strack i\{.*$/m)[0])); assert.match(css, /body\.cpusave \.mbar i/) }
console.log("cpusave OK");
