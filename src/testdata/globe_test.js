// SPDX-License-Identifier: GPL-3.0-only
// Kula DX (web/globe-core.js): położenie Słońca i Księżyca, ocena pasm z mojej okolicy, zasięg i prognoza; ustawienia i strojenie idą przez główne okno.
const assert = require("assert"), fs = require("fs"), path = require("path"), G = require("../web/globe-core.js");
const near = (a, b, e, m) => assert.ok(Math.abs(a - b) <= e, `${m}: ${a}, ma być ${b}`);
// Słońce: przesilenia i równonoc; w południe UTC stoi blisko południka 0
near(G.gSun(Date.UTC(2026, 5, 21, 12)).la, 23.44, 0.05, "czerwiec");
near(G.gSun(Date.UTC(2026, 11, 21, 12)).la, -23.44, 0.05, "grudzień");
near(G.gSun(Date.UTC(2026, 2, 20, 12)).lo, 2, 1, "południe UTC");
near(G.gSun(Date.UTC(2026, 2, 20, 18)).lo, -88, 1, "18 UTC");
// pełnia 3.01.2026 10:03 UTC: Księżyc naprzeciw Słońca
{ const t = Date.UTC(2026, 0, 3, 10, 3), s = G.gSun(t), m = G.gMoon(t); near(G.gKm(G.gV(s.la, s.lo), G.gV(m.la, m.lo)) / 6371, Math.PI, 0.1, "pełnia"); assert.ok(m.r > 55 && m.r < 64); }
// Księżyc na tle niezależnych efemeryd (PyEphem): prawdziwe miejsce na podany czas
for (const [t, la, lo] of [["2026-12-28T13:30Z", 6.7, -139.5], ["2026-12-29T02:00Z", 3.4, 38.9], ["2027-01-15T06:00Z", 10.9, 169.9], ["2027-06-10T12:00Z", 7.0, 79.4]]) { const m = G.gMoon(Date.parse(t)); near(m.la, la, 0.5, t); near(m.lo, lo, 0.5, t); }
near(G.gKm(G.gV(50.06, 19.94), G.gV(40.7, -74)), 6940, 120, "Kraków–Nowy Jork");
near(G.gAz({ la: 50, lo: 20 }, { la: 50, lo: 21 }) * 180 / Math.PI, 90, 1, "wschód");
// dane
const st = (c, la, lo, k) => ({ c, la, lo, k, n: c }), now = 1e9;
const j = { me: st("SQ9TN", 50, 20, "EU"), st: [st("SQ9TN", 50, 20, "EU"), st("DL1A", 51, 10, "EU"), st("K1A", 43, -71, "NA"), st("VK2A", -34, 151, "OC"), st("JA1A", 36, 140, "AS")],
  reps: [[2, 1, "20m", "CW", 14025000, now - 60], [3, 1, "20m", "DIGI", 14074000, now - 120], [1, 0, "80m", "PHONE", 3700000, now - 60], [4, 3, "15m", "CW", 21020000, now - 60], [2, 1, "20m", "CW", 14025000, now - 3000], [2, 1, "23cm", "CW", 1296e6, now]] };
const { q, reps } = G.gParse(j), o = { mode: "all", who: "all", win: 15, r: 1500 }, ix = n => G.G_BANDS.findIndex(b => b[0] === n);
assert.ok(q.me && reps.length === 5, "nieznane pasmo pominięte");
let c = G.gCalc(reps, o, now);
assert.deepStrictEqual([c[ix("20m")].n, c[ix("20m")].far, c[ix("80m")].n, c[ix("80m")].far, c[ix("15m")].n], [2, 2, 1, 0, 0], "liczą się tylko zgłoszenia z mojej okolicy, w oknie czasu");
assert.strictEqual(G.gBest(c, []), ix("20m"));
assert.strictEqual(G.gBest(c, [ix("80m"), ix("15m")]), ix("80m"), "najlepsze z wybranych");
assert.strictEqual(G.gCalc(reps, { ...o, mode: "0" }, now)[ix("20m")].n, 1, "filtr emisji");
assert.strictEqual(reps.filter(s => G.gOk(s, { ...o, who: "me" }, now)).length, 1, "tylko mój znak");
assert.strictEqual(G.gParse({ st: [], reps: [] }).q, null, "bez lokatora działa");
// 80 i 160 m w dzień: słabo, jak na stronie Super Cluster
assert.deepStrictEqual([G.gForecast(3.5, 160, 2, 30), G.gForecast(1.8, 160, 2, 30)], [0, 0]);
// kreski na przyciskach pasm: ta sama ocena co na stronie Super Cluster SQ9TN (zrzut Tomka z 28.12.2026: noc, SFI 105, Kp 2);
// zgłoszenia (tylko fonia) idą do podpowiedzi i nie zmieniają oceny
{ const t = Date.UTC(2026, 11, 28, 23, 0) / 1000, wx = { sfi: 105, kp: 2 }, many = Array.from({ length: 9 }, (_, i) => [2, 1, "20m", i ? "CW" : "PHONE", 14025000 + i, t - 60]);
  const l = G.gLevels({ ...j, reps: many, now: t, wx }, 30), L = b => l[ix(b)].l;
  assert.deepStrictEqual(["80m", "40m", "20m", "17m", "15m", "12m", "10m", "6m"].map(L), [3, 3, 1, 0, 0, 0, 0, null]);
  assert.deepStrictEqual(l[ix("20m")], { l: 1, n: 1, far: 1 });
  assert.strictEqual(G.gLevels({ ...j, reps: many, now: t, wx: { sfi: 0, kp: -1 } }, 30)[ix("20m")].l, null, "bez danych NOAA nie ma kreski");
  assert.strictEqual(G.gLevels({ st: [], reps: [], now, wx: {} }, 30), null, "bez lokatora nie ma kresek"); }
const p = G.gPetal(q, c[ix("20m")].f); assert.ok(Math.max(...p) > 1.5 && Math.min(...p) < 0.3, "zasięg w kierunku stacji");
// karta stacji: najnowsza częstotliwość i emisja stacji
{ const A = {}, B = {}, s = (a, b, m, f, t) => ({ a, z: { c: "Z" + t }, b, m, f, t }), l = [s(A, 1, 0, 14025000, 10), s(A, 2, 1, 21250000, 50), s(A, 1, 0, 14030000, 90), s(B, 3, 2, 7074000, 99)];
  assert.deepStrictEqual(G.gTx(l, A).map(o => [o.f, o.m, o.z.length]), [[14030000, 0, 2], [21250000, 1, 1]]);
  assert.deepStrictEqual(G.gTx([s(A, 1, 0, 14e6, 1)], B), [], "tylko odbiera – nie ma na co stroić"); }
// prognoza: brak danych to nie „zamknięte”
assert.strictEqual(G.gForecast(14, 0, 2, 30), null); assert.strictEqual(G.gForecast(14, 150, -1, 30), null); assert.strictEqual(G.gForecast(50, 150, 2, 30), null);
assert.strictEqual(G.gForecast(28, 160, 2, 30), 3); assert.strictEqual(G.gForecast(28, 160, 2, -30), 0); assert.strictEqual(G.gForecast(3.5, 160, 2, -30), 3); assert.strictEqual(G.gForecast(28, 160, 6, 30), 1);
const R = f => fs.readFileSync(path.join(__dirname, "..", "web", f), "utf8");
// włącznik Słońca (Tomek 28.12.2026) gasi tylko tarczę i blask; dzień, noc i prognoza dalej liczą się z jego położenia
{ const gl = R("globe-gl.js"), g = R("globe.js"); assert.strictEqual((gl.match(/\bsn\b/g) || []).length, 3, "sn tylko: deklaracja, blask Słońca, ustawienie");
  assert.ok(gl.includes("c+=sn*vec3(1.,.93,.8)") && gl.includes('f("sn",+v.o.sun)') && /moon:true,sun:true/.test(g) && g.includes('["sun","glSunO"]') && !/S\.o\.sun/.test(g)); }
assert.ok(!/localStorage\.setItem/.test(R("globe.js")), "okno kuli nie zapisuje ustawień samo – inaczej nadpisałoby główne okno");
assert.ok(/m\.t==="gtune"\)\{if\(!canTune\(\)\)/.test(R("globewin.js")) && !/cmd:/.test(R("globe.js")), "radio stroi tylko główne okno");
console.log("globe OK");
