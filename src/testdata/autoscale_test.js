// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: dopasowanie okna do mniejszych ekranów (web/autoscale.js).
const assert = require("assert");
const { autoFit, uiZoomOf, widthClasses } = require("../web/autoscale.js");
// Full HD i większe: bez zmiany (wygląd jak dotąd)
assert.strictEqual(autoFit(1920, 1040), 1); assert.strictEqual(autoFit(2560, 1400), 1);
assert.strictEqual(uiZoomOf(100, 1920, 1040), 1); assert.strictEqual(uiZoomOf(125, 1920, 1040), 1.25);
// mniejsze ekrany: równe pomniejszenie, decyduje ciaśniejszy wymiar
assert.ok(Math.abs(autoFit(1366, 728) - 728 / 860) < 1e-9);
assert.ok(Math.abs(autoFit(1280, 1000) - 0.8) < 1e-9);
assert.strictEqual(autoFit(300, 200), 0.6); // dolna granica
// okno modułu (?mod=) – bez pomniejszania; złe wymiary – bez pomniejszania
assert.strictEqual(autoFit(800, 500, "spec"), 1); assert.strictEqual(autoFit(0, 0), 1);
// ręczna skala dalej działa (mnoży dopasowanie); zła skala = 100%
assert.strictEqual(uiZoomOf(80, 1920, 1040), 0.8); assert.strictEqual(uiZoomOf(undefined, 1920, 1040), 1);
// po pomniejszeniu wirtualna szerokość ≥ 1600 → brak węższych układów (top w 3 kolumnach itd.)
for (const [w, h] of [[1366, 728], [1280, 680], [1440, 860], [1024, 700]]) {
  const z = uiZoomOf(100, w, h), c = widthClasses(w, z);
  assert.ok(!c.includes("w1500") && !c.includes("w1250"), w + "x" + h + " " + c) }
// klasy jak dawne @media max-width
assert.deepStrictEqual(widthClasses(1920, 1), []); assert.deepStrictEqual(widthClasses(1600, 1), ["w1600"]);
assert.deepStrictEqual(widthClasses(1200, 1), ["w1600", "w1500", "w1250"]);
assert.deepStrictEqual(widthClasses(1920, 1.6), ["w1600", "w1500", "w1250"]); // duża ręczna skala na Full HD
console.log("autoscale OK");
