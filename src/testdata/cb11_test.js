// SPDX-License-Identifier: GPL-3.0-only
// Kanały CB: norma (kanały 23–25 nie po kolei), zera w Polsce, zakresy co 450 kHz, rozpoznanie kanału po częstotliwości.
"use strict";
const assert = require("assert");
const { CB40, CB_BANDS, cbHz, cbList, cbFind } = require("../web/cb11.js");
assert.strictEqual(CB40.length, 40); assert.strictEqual(new Set(CB40).size, 40);
for (const [c, f] of [[1, 26965], [3, 26985], [4, 27005], [9, 27065], [19, 27185], [22, 27225], [23, 27255], [24, 27235], [25, 27245], [26, 27265], [40, 27405]])
  assert.strictEqual(cbHz(c, 0, false), f * 1000, "kanał " + c);
assert.strictEqual(cbHz(19, 0, true), 27180000); assert.strictEqual(cbHz(1, 0, true), 26960000);
assert.deepStrictEqual(CB_BANDS.map(b => cbHz(1, b, false) / 1000), [25615, 26065, 26515, 26965, 27415, 27865]);
for (const z of [true, false]) for (const b of CB_BANDS) for (const c of cbList(b, z)) assert.deepStrictEqual(cbFind(cbHz(c, b, z), z), { ch: c, band: b });
assert.strictEqual(cbFind(27185000, true), null); assert.strictEqual(cbFind(27555000, false).band, 1); // 27,555 = kanał 11 m DX
// lista nie zahacza o pasmo 10 m (od 28,000 MHz)
for (const z of [true, false]) { for (const b of CB_BANDS) for (const c of cbList(b, z)) assert.ok(cbHz(c, b, z) < 28e6);
  assert.strictEqual(cbList(2, z).length, 11); for (const b of [-3, -2, -1, 0, 1]) assert.strictEqual(cbList(b, z).length, 40);
  assert.strictEqual(cbFind(28100000, z), null); }
// lista logu: miasto i kraj
const m = require("fs").readFileSync(__dirname + "/../web/panel.js", "utf8").match(/^const logWhere=.*$/m); assert.ok(m, "logWhere w panel.js");
const logWhere = eval(m[0].replace("const logWhere=", "(").replace(/;\s*(\/\/.*)?$/, ")"));
assert.strictEqual(logWhere({ qth: "Cagliari", country: "Sardinia", note: "test" }), "Cagliari · Sardinia — test");
assert.strictEqual(logWhere({ country: "Italy" }), "Italy"); assert.strictEqual(logWhere({ note: "x" }), "x"); assert.strictEqual(logWhere({}), "");
console.log("cb11 OK");
