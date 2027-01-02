// SPDX-License-Identifier: GPL-3.0-only
// FIX przy nadawaniu: zakres widma i kursor VFO stoją w miejscu (web/txfix.js); bez komunikatu o nadawaniu (Tomek 31.12).
const assert = require("assert"), fs = require("fs"), path = require("path");
const { fixHold, fixFree, TXFIX_WAIT } = require("../web/txfix.js");
const app = fs.readFileSync(path.join(__dirname, "../web/app.js"), "utf8");
const rx = { fam: 2, start: 14150000, end: 14250000, vfoA: 14170000 }, txf = { fam: 2, start: 14120000, end: 14220000, vfoA: 14170000 }, txc = { ...txf, fam: 0 };
// run: kolejne ramki co 90 ms; tx = kiedy program wie o nadawaniu; zwraca najdalsze przesunięcie obrazu
function run(tf, on, know, off) {
  const st = {}; let F = null, worst = 0;
  for (let t = 1; t < 9000; t += 90) {
    const f = t >= on && t < off ? tf : rx;
    if (!fixHold(st, F, f, t >= know && t < off + 500, t)) F = f;
    worst = Math.max(worst, Math.abs(F.start - rx.start));
  }
  return worst;
}
for (const tf of [txf, txc]) {
  assert.strictEqual(run(tf, 2000, 2000, 6000), 0); // PTT z programu
  assert.strictEqual(run(tf, 2000, 2900, 6000), 0); // mikrofon radia: CAT dowiaduje się po 0,9 s
}
// odbiór: strojenie i zmiana pasma od razu, przejście na CENTER przy stojącym VFO po chwili, poza FIX bez zmian
assert.ok(!fixHold({}, rx, { ...rx, vfoA: 14171000 }, false, 1));
assert.ok(!fixHold({}, rx, { fam: 2, start: 7000000, end: 7100000, vfoA: 7050000 }, false, 1));
const s = {}; assert.ok(fixHold(s, rx, txc, false, 5000)); assert.ok(!fixHold(s, rx, txc, false, 5000 + TXFIX_WAIT));
assert.ok(!fixHold({}, txc, { ...txc, start: 14121000 }, true, 1));
assert.ok(!fixHold({}, null, rx, true, 1));
// Tomek 2.01.2027: SPAN, spot (radio najpierw zmienia VFO, zakres ramkę później) i CENTER/FIX bez czekania; przy nadawaniu dalej stoi
const wide = { ...rx, start: 14100000, end: 14300000 };
assert.ok(!fixHold({}, rx, wide, false, 5000), "SPAN od razu"); assert.ok(fixHold({}, rx, wide, true, 5000));
const q = {}, spot1 = { ...rx, vfoA: 14240000 }, spot2 = { ...spot1, start: 14200000, end: 14300000 };
assert.ok(!fixHold(q, rx, spot1, false, 5000)); assert.ok(!fixHold(q, spot1, spot2, false, 5090), "spot od razu");
const u = {}; fixFree(u, 5000); assert.ok(!fixHold(u, rx, txc, false, 5090), "CENTER od razu"); fixFree(u, 6000); assert.ok(fixHold(u, rx, txc, true, 6090));
assert.ok(/SS0\[56\][^;]*fixFree\(/.test(fs.readFileSync(path.join(__dirname, "../web/v1.js"), "utf8")), "przycisk CENTER/FIX woła fixFree");
// podpięte w onFrame przed liczeniem poziomów i osi; komunikatu nie ma
assert.ok(app.indexOf("if(fixHold(") > 0 && app.indexOf("if(fixHold(") < app.indexOf("if(!txq)floorEst"));
assert.ok(!app.includes("txNote"));
console.log("txfix OK");
