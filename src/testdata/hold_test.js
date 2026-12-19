// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: HOLD – stały wycinek widma na radiu w CENTER (web/hold.js).
const assert = require("assert");
const { holdWin } = require("../web/hold.js");
const cw = vfo => ({ s: vfo - 50000, sp: 100000 }); // radio CENTER, span 100 kHz
const st = { s: null, sp: 0 };
// włączenie: wycinek = połowa spanu, VFO na środku
assert.deepStrictEqual(holdWin(cw(7100000), 7100000, st), { s: 7075000, sp: 50000 });
// strojenie w środku: wycinek stoi, mimo że dane radia jadą za VFO
for (const v of [7080000, 7090000, 7110000, 7121000]) assert.strictEqual(holdWin(cw(v), v, st).s, 7075000);
// przy brzegu (5% = 2,5 kHz) przeskok – VFO znowu na środku
assert.strictEqual(holdWin(cw(7123000), 7123000, st).s, 7098000);
assert.strictEqual(holdWin(cw(7105000), 7105000, st).s, 7098000);
assert.strictEqual(holdWin(cw(7099000), 7099000, st).s, 7074000);
// wycinek zawsze w danych radia (oś dokładna)
for (let v = 7000000; v < 7200000; v += 777) { const w = holdWin(cw(v), v, st), c = cw(v);
  assert.ok(w.s >= c.s && w.s + w.sp <= c.s + c.sp && v >= w.s && v <= w.s + w.sp) }
// zmiana spanu → nowy wycinek wokół VFO
assert.deepStrictEqual(holdWin({ s: 7090000, sp: 20000 }, 7100000, st), { s: 7095000, sp: 10000 });
// skok pasma → wycinek wokół nowego VFO
assert.strictEqual(holdWin({ s: 14190000, sp: 20000 }, 14200000, st).s, 14195000);
console.log("hold OK");
// span: przycisk → radio o stopień szerzej (najwyżej 1M = 9), radio → podświetlony przycisk o stopień niżej
const { holdSpanUp, holdSpanShown } = require("../web/hold.js");
assert.deepStrictEqual(["3", "5", "8", "9"].map(holdSpanUp), ["4", "6", "9", "9"]);
assert.deepStrictEqual(["4", "6", "9", "0"].map(holdSpanShown), ["3", "5", "8", "0"]);
console.log("hold span OK");
