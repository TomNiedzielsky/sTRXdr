// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: obrazek punktu zbiegu w Regulacjach 3D (web/spec3dvp.js) – przeliczenia obrazek ↔ ustawienia.
const assert = require("assert");
const { vpRect, vpToPct, vpFromPct, vpDepth } = require("../web/spec3dvp.js");
const W = 340, H = 150, r = vpRect(W, H);
// środek wodospadu w poziomie, górna krawędź = 0 %, dolna = 100 %
assert.deepStrictEqual(vpToPct(r.x + r.w / 2, r.y, W, H), { cx: 50, cy: 0 });
assert.deepStrictEqual(vpToPct(r.x + r.w, r.y + r.h, W, H), { cx: 100, cy: 100 });
// tam i z powrotem
for (const [cx, cy] of [[0, -100], [29, -45], [56, 55], [100, 100]]) { const p = vpFromPct(cx, cy, W, H); assert.deepStrictEqual(vpToPct(p.x, p.y, W, H), { cx, cy }) }
// poza zakresem → przycięte
assert.deepStrictEqual(vpToPct(-50, -500, W, H), { cx: 0, cy: -100 });
// głębia: skala przodu 1 = 0, odwrotność s = 1/(1 − głębia/100 · persp)
assert.strictEqual(vpDepth(1, 0.23), 0);
assert.strictEqual(vpDepth(1 / (1 - 0.53 * 0.23), 0.23), 53);
assert.strictEqual(vpDepth(5, 0.23), 100);
console.log("spec3dvp OK");
