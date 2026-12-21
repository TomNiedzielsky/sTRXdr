// SPDX-License-Identifier: GPL-3.0-only
// Poziom szumu widma nie liczy się przy nadawaniu ani tuż po nim (web/txfloor.js).
const assert = require("assert");
const { txQuiet, TXF_TAIL } = require("../web/txfloor.js");
const st = {};
assert.strictEqual(txQuiet(st, false, 1000), false);       // odbiór od początku – liczymy
assert.strictEqual(txQuiet(st, true, 2000), true);         // PTT – stop
assert.strictEqual(txQuiet(st, true, 5000), true);
assert.strictEqual(txQuiet(st, false, 5000 + 100), true);  // tuż po puszczeniu PTT – jeszcze stop
assert.strictEqual(txQuiet(st, false, 5000 + TXF_TAIL - 1), true);
assert.strictEqual(txQuiet(st, false, 5000 + TXF_TAIL), false); // radio wróciło do odbioru
// symulacja jak w app.js: szum odbioru 80, w czasie TX widmo radia spada do 20 – poziom szumu ma zostać ok. 80
let floorEst = 80; const s2 = {};
for (let t = 0; t < 10000; t += 50) {
  const tx = t >= 3000 && t < 6000, p50 = tx ? 20 : 80;
  if (!txQuiet(s2, tx, t)) floorEst = floorEst * 0.9 + p50 * 0.1;
  assert.ok(Math.abs(floorEst - 80) < 0.001, "poziom szumu rozjechał się przy t=" + t);
}
console.log("txfloor_test OK");
