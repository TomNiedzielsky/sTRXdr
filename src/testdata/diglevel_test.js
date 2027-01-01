// SPDX-License-Identifier: GPL-3.0-only
// Suwak „Poziom nadawania” (web/diglevel.js): domyślnie 100% (jak przed suwakiem), jeden wspólny w czterech miejscach,
// zmiana zapisuje się i od razu idzie do toru TX. Sam dźwięk: testdata/txdigi_test.js.
"use strict";
const assert = require("assert"), fs = require("fs"), path = require("path"), vm = require("vm");
const web = f => fs.readFileSync(path.join(__dirname, "../web", f), "utf8");
assert.match(web("panel.js"), /const PD=\{[^\n]*digLvl:100,/, "domyślnie pełny poziom");
assert.match(web("panel.js"), /startTX\(\{outDev,micDev,micGain:P\.micGain,digLvl:P\.digLvl,/, "poziom przy otwieraniu toru");
const html = web("index.html"), rows = {}, sent = [], soft = [], toasts = []; let saved = 0;
const c = { T: { pl: {}, en: {} }, P: { digLvl: 40 }, save: () => saved++, host: { tx: {}, setTxParams: p => { sent.push(p.digLvl); soft.push(!!p.digSoft); } }, setTimeout() { }, window: {}, v1: { active: "ft8" }, lx: k => c.T.pl[k] || { emTab: "EMISJE", halt: "Stop TX" }[k],
  $: id => { if (id === "toast") return { appendChild: d => toasts.push(d.textContent) }; assert.ok(html.includes(`id="${id}"`), "brak przycisku " + id); return { closest: () => ({ after: d => rows[id] = d }) }; },
  document: { createElement: () => { const i = {}, b = {}, m = {}, a = { classList: { toggle: (k, v) => a.on = v } }; return { i, b, a, m, querySelector: q => ({ input: i, b, button: a, "input[type=number]": m })[q] }; } } };
vm.runInNewContext(web("diglevel.js"), c);
const R = Object.values(rows);
assert.strictEqual(R.length, 4, "FT8/FT4, PSK31, RTTY, SSTV");
for (const r of R) assert.ok(r.i.value === 100 && r.b.textContent === "100%", "start programu: 100%, nie poziom z poprzedniego razu");
R[1].i.value = "25"; R[1].i.oninput();
assert.strictEqual(c.P.digLvl, 25); assert.deepStrictEqual(sent, [25]); assert.strictEqual(saved, 1);
for (const r of R) assert.strictEqual(r.b.textContent, "25%", "wszystkie zakładki pokazują to samo");
// pilnowanie ALC: dopiero trzy wysokie odczyty z rzędu, tylko przy nadawaniu emisji cyfrowej; potem cisza
const st = (alc, o = {}) => c.window.onStatus({ rig: { tx: 1, alc, ...o.rig }, ptt: { on: true, kind: "keyer", ...o.ptt } });
const run = (n, ...a) => { for (let i = 0; i < n; i++) st(...a); return toasts.length; };
c.window.onStatus({}); // stan bez radia
c.v1.active = "ft8"; R[0].i.value = "100";
const T0 = Date.now(); let now = T0 + 60000; c.Date = { now: () => now };
assert.strictEqual(run(10, 127), 0, "do połowy cisza");
assert.strictEqual(run(2, 255), 0, "krótki skok na starcie nie alarmuje"); run(1, 0);
assert.strictEqual(run(9, 255, { ptt: { kind: "local" } }), 0, "mikrofon: bez komunikatu");
assert.strictEqual(run(9, 255, { rig: { tx: 0 } }), 0, "odbiór: bez komunikatu");
assert.strictEqual(run(3, 204), 1, "za wysoko");
assert.strictEqual(toasts[0], "ALC za wysokie (80%) – sygnał może być zniekształcony. Zmniejsz suwak „Poziom nadawania”: zakładka EMISJE → FT8, pod przyciskiem Stop TX.");
assert.strictEqual(run(50, 255), 1, "nie powtarza co okres");
R[0].i.value = "60"; R[0].i.oninput(); assert.strictEqual(run(9, 255), 1, "chwila spokoju po ruszeniu suwaka");
now += 11000; assert.strictEqual(run(3, 200), 2, "dalej za wysoko po zmianie");
now += 301000; assert.strictEqual(run(3, 200), 3, "po 5 minutach przypomina");
// AUTO: ścisza sam, bez komunikatu, nigdy nie podgłaśnia
assert.match(web("panel.js"), /digAuto:false/, "AUTO domyślnie wyłączone");
R[0].i.value = "100"; R[0].i.oninput(); R[2].a.onclick();
assert.ok(R.every(r => r.a.on === true), "AUTO świeci wszędzie");
const alcOf = l => Math.min(255, l * 5); // udawane radio: ALC schodzi do połowy przy ok. 25%
let last = 100, steps = 0; soft.length = 0; for (let i = 0; i < 60; i++) { st(alcOf(c.P.digLvl)); assert.ok(c.P.digLvl <= last, "tylko w dół"); assert.ok(c.P.digLvl >= Math.floor(last * .85), "płynnie, bez skoków"); if (c.P.digLvl < last) steps++; last = c.P.digLvl; }
assert.ok(alcOf(last) <= 127 && last >= 18 && steps <= 16, `AUTO: ${last}% po ${steps} krokach`);
assert.ok(soft.length === steps && soft.every(x => x), "AUTO: łagodne przejście dźwięku");
run(40, 0); assert.strictEqual(c.P.digLvl, last, "przy niskim ALC nie podgłaśnia");
run(40, 0, { rig: { tx: 0 }, ptt: { on: false } }); run(9, 100); assert.strictEqual(c.P.digLvl, last, "przerwa w nadawaniu (ALC 0) i następne nadawanie: poziom ten sam");
assert.strictEqual(sent[sent.length - 1], last, "poziom idzie do toru TX"); assert.strictEqual(toasts.length, 3, "bez komunikatu");
run(9, 255, { ptt: { kind: "local" } }); assert.strictEqual(c.P.digLvl, last, "mikrofon nie rusza poziomu");
run(200, 255); assert.ok(c.P.digLvl === 1 && toasts.length === 4, "gdy niżej się nie da: komunikat");
// „max ALC”: granica użytkownika zamiast połowy; złe wartości w granicach 10–95
assert.ok(R.every(r => r.m.value === 50), "domyślnie połowa");
R[1].m.value = "80"; R[1].m.onchange(); assert.ok(c.P.digAlcMax === 80 && R.every(r => r.m.value === 80), "wspólne dla wszystkich zakładek");
R[0].i.value = "90"; R[0].i.oninput(); run(40, 200); assert.strictEqual(c.P.digLvl, 90, "ALC 78% przy granicy 80: bez ściszania");
run(3, 210); assert.ok(c.P.digLvl < 90, "powyżej granicy ścisza");
for (const [a, b] of [["3", 10], ["200", 95], ["", 50]]) { R[0].m.value = a; R[0].m.onchange(); assert.strictEqual(c.P.digAlcMax, b); }
// zamknięcie i zmiana modułu: z powrotem 100%, AUTO zostaje
c.v1.active = ""; c.window.onStatus({}); assert.ok(c.P.digLvl === 100 && sent[sent.length - 1] === 100 && R[3].b.textContent === "100%" && c.P.digAuto, "zamknięty moduł: 100%");
c.v1.active = "ft8"; st(0); R[0].i.value = "30"; R[0].i.oninput(); st(0); assert.strictEqual(c.P.digLvl, 30, "w trakcie modułu poziom zostaje");
c.v1.active = "ft4"; st(0); assert.strictEqual(c.P.digLvl, 100, "FT8 → FT4: 100%");
c.v1.active = "ft8"; st(0); R[0].i.value = "30"; R[0].i.oninput(); c.v1.active = ""; c.window.onStatus({}); assert.strictEqual(c.P.digLvl, 100);
c.v1.active = "ft8"; st(0);
R[0].a.onclick(); assert.ok(R.every(r => r.a.on === false));
c.host.tx = null; now += 301000; assert.strictEqual(run(9, 255), 4, "okno bez dźwięku nadawania milczy");
// Leszek, FT-991A: [suwak, ALC w %] z jego pomiaru; odczyt ALC co 2 s, stan co 0,5 s. AUTO ma stanąć tuż pod granicą, nie przy zerze.
c.host.tx = {}; c.v1.active = ""; c.window.onStatus({}); c.v1.active = "ft8"; st(0); R[0].m.value = "50"; R[0].m.onchange(); R[0].a.onclick();
const L = [[0, 0], [10, 0], [11, 7], [13, 55], [20, 85], [33, 100], [100, 100]], alcL = l => { const i = Math.max(1, L.findIndex(p => l <= p[0])), [a, b] = L[i - 1], [x, y] = L[i]; return 2.55 * (b + (y - b) * (l - a) / (x - a)); };
let rd = 0, sq = 0; for (let i = 0; i < 400; i++) { if (i % 4 === 0) { rd = alcL(c.P.digLvl); sq++; } st(rd, { rig: { alcN: sq } }); }
assert.strictEqual(c.P.digLvl, 12, "AUTO przy wolnych odczytach: " + c.P.digLvl + "%");
console.log("diglevel OK");
