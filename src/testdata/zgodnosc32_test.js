// SPDX-License-Identifier: GPL-3.0-only
// Pliki i zestawy zapisane w 3.2.0 wczytują się bez zmian (prośba Tomka 21.12). Wzorzec testdata/zestawy-3.2.0.json = klucze,
// opcje i zakresy z wydanej 3.2.0 – nie zmieniać go razem z programem: nowa nazwa klucza albo usunięta opcja ma tu dać błąd.
const assert = require("assert"), fs = require("fs");
const Z = JSON.parse(fs.readFileSync(__dirname + "/zestawy-3.2.0.json", "utf8"));
const { S3PAR, S3OPT, S3D0 } = require("../web/spec3d.js");
const { s3Load } = require("../web/spec3dsets.js");
const { zsMerge } = require("../web/zestawy.js");
// widmo: każde ustawienie z 3.2.0, także skrajne wartości suwaków i każda opcja listy, wczytuje się dokładnie
const load = w => { const P = {}; assert.strictEqual(s3Load(P, w, S3D0), Object.keys(w).length); assert.deepStrictEqual(P, w) };
load(Z.widmo);
for (const i of [0, 1]) { const w = { ...Z.widmo }; for (const k in Z.zakresy) w[k] = Z.zakresy[k][i]; load(w) }
for (const k in Z.zakresy) { const p = S3PAR.find(x => x.k === k); assert.ok(p && p.min <= Z.zakresy[k][0] && p.max >= Z.zakresy[k][1], "zakres " + k) }
for (const k in Z.opcje) for (const v of Z.opcje[k]) assert.ok(S3OPT.find(x => x.k === k).o.some(o => o[0] === v), "brak opcji " + k + "=" + v);
// nowe domyślne AUTO-HOLD nie nadpisuje zapisanego wyboru
assert.ok(!/P\.s3Scale\s*=/.test(fs.readFileSync(__dirname + "/../web/spec3d.js", "utf8")));
const old = {}; s3Load(old, Z.widmo, S3D0); assert.strictEqual(old.s3Scale, "fix");
// audio: wszystkie filtry z 3.2.0 wczytują się dokładnie
const def = eval("(" + fs.readFileSync(__dirname + "/../web/panel.js", "utf8").match(/dsp:(\{[^}]*\})/)[1] + ")");
const inny = { ...Z.dsp, rnn: false, lo: 450, hi: 1700, agcSpeed: "slow", eq: true, eqG: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10] };
const m = zsMerge(def, def, inny); assert.strictEqual(m.n, Object.keys(inny).length); for (const k in inny) assert.deepStrictEqual(m.dsp[k], inny[k], k);
console.log("zgodnosc32 OK");
