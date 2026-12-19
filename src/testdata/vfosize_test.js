// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: suwak proporcji VFO-A / VFO-B (web/vfosize.js).
const assert = require("assert");
const { vfoSizes, VFO_SZ_DEF } = require("../web/vfosize.js");
// domyślnie = wygląd sprzed zmiany: 32 px / 24 px
assert.deepStrictEqual(vfoSizes(VFO_SZ_DEF), { fA: 32, fB: 24 });
// środek = oba po 32 px (maksimum)
assert.deepStrictEqual([vfoSizes(50).fA, vfoSizes(50).fB], [32, 32]);
// w lewo A zostaje 32, B maleje; w prawo odwrotnie; nigdy ponad 32 ani poniżej 14; symetrycznie
for (let v = 0; v <= 100; v++) { const s = vfoSizes(v), o = vfoSizes(100 - v);
  assert.ok(s.fA <= 32 && s.fB <= 32 && s.fA >= 14 && s.fB >= 14); assert.strictEqual(s.fA, o.fB);
  if (v <= 50) assert.strictEqual(s.fA, 32); else assert.strictEqual(s.fB, 32) }
assert.deepStrictEqual([vfoSizes(0).fA, vfoSizes(0).fB], [32, 14]);
assert.deepStrictEqual([vfoSizes(100).fA, vfoSizes(100).fB], [14, 32]);
assert.ok(vfoSizes(10).fB < vfoSizes(40).fB);
// złe wartości → domyślne / przycięte
assert.strictEqual(vfoSizes(undefined).fB, 24); assert.strictEqual(vfoSizes(null).fB, 24); assert.strictEqual(vfoSizes(-50).fB, 14); assert.strictEqual(vfoSizes(500).fA, 14);
console.log("vfosize OK");
