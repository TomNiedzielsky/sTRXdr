// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: suwak proporcji VFO-A / VFO-B (web/vfosize.js).
const assert = require("assert");
const { vfoSizes, VFO_SZ_DEF } = require("../web/vfosize.js");
// domyślnie = wygląd sprzed zmiany: 32 px / 24 px, kolumny 1.25fr / 1.1fr, min 210 / 190 px
assert.deepStrictEqual(vfoSizes(VFO_SZ_DEF), { fA: 32, fB: 24, cA: 1.25, cB: 1.1, mA: 210, mB: 190 });
// środek = równe
const m = vfoSizes(50); assert.strictEqual(m.fA, m.fB);
// lewo = A większy, prawo = B większy, suma stała, symetrycznie
for (const v of [0, 10, 36, 50, 64, 90, 100]) { const s = vfoSizes(v), o = vfoSizes(100 - v); assert.strictEqual(s.fA + s.fB, 56); assert.strictEqual(s.fA, o.fB) }
assert.ok(vfoSizes(0).fA > vfoSizes(36).fA && vfoSizes(100).fB > vfoSizes(64).fB);
assert.deepStrictEqual([vfoSizes(0).fA, vfoSizes(0).fB], [42, 14]);
// złe wartości → domyślne / przycięte
assert.strictEqual(vfoSizes(undefined).fA, 32); assert.strictEqual(vfoSizes(null).fA, 32); assert.strictEqual(vfoSizes(-50).fA, 42); assert.strictEqual(vfoSizes(500).fB, 42);
console.log("vfosize OK");
