// Zestawy audio (web/zestawy.js): import bierze tylko znane ustawienia filtrów o właściwym typie; reszta bez zmian.
"use strict";
const assert = require("assert");
const { zsMerge, zsAutoOpis, zsPreset, ZS0, ZS_KEEP } = require("../web/zestawy.js");
const def = { rnn: true, lo: 200, hi: 2900, agcSpeed: "med", eqG: [0, 0, 0] };
const cur = { rnn: true, lo: 200, hi: 2900, agcSpeed: "med", eqG: [1, 2, 3] };
let m = zsMerge(cur, def, { rnn: false, lo: 300, agcSpeed: "slow", eqG: [4, 5, 6] });
assert.deepStrictEqual(m.dsp, { rnn: false, lo: 300, hi: 2900, agcSpeed: "slow", eqG: [4, 5, 6] });
assert.strictEqual(m.n, 4);
assert.deepStrictEqual(cur.eqG, [1, 2, 3], "bieżące ustawienia nie mogą się zmienić przed przypisaniem");
// zły typ, zła długość tablicy, NaN, obce klucze (np. ustawienia radia RF/SQL/DNR) – pominięte
m = zsMerge(cur, def, { rnn: "tak", lo: "300", hi: null, eqG: [1, 2], agcSpeed: 5, RG0: "RG0100", xDnr: true, __proto__x: 1 });
assert.deepStrictEqual(m.dsp, cur);
assert.strictEqual(m.n, 0);
m = zsMerge(cur, def, { eqG: [1, NaN, 3], lo: Infinity });
assert.strictEqual(m.n, 0);
for (const bad of [null, [1, 2], "x", 5]) assert.strictEqual(zsMerge(cur, def, bad).n, 0);
assert.strictEqual(zsAutoOpis(new Date(Date.UTC(2026, 11, 18, 21, 15, 30))), "2026-12-18 21:15 UTC – ");
// 21.12: 4 gotowe zestawy – tylko znane klucze właściwego typu, wartości w zakresie suwaków z index.html, opis PL/EN
{
  const html = require("fs").readFileSync(__dirname + "/../web/index.html", "utf8");
  const PDdsp = eval("(" + require("fs").readFileSync(__dirname + "/../web/panel.js", "utf8").match(/dsp:(\{[^}]*\})/)[1] + ")");
  assert.deepStrictEqual(Object.keys(ZS0), ["clean", "dx", "natural", "cw"]);
  for (const id in ZS0) {
    const z = ZS0[id];
    assert.ok(z.n && z.ne && z.o.length > 30 && z.oe.length > 30, id);
    assert.strictEqual(zsMerge(PDdsp, PDdsp, z.dsp).n, Object.keys(z.dsp).length, id + ": nieznany klucz albo zły typ");
    for (const [k, v] of Object.entries(z.dsp)) {
      const m = html.match(new RegExp('data-k="' + k + '" min="(-?\\d+)" max="(-?\\d+)"'));
      if (m) assert.ok(v >= +m[1] && v <= +m[2], id + ": " + k + "=" + v);
    }
    // przełączenie: zestaw nadpisuje filtry, ale zostawia poziomy (wejście, podbicie, miks)
    const cur = { ...PDdsp, inGainDb: 7, boostDb: 3, dsMix: 50, notch: true, haas: true };
    const n = zsPreset(cur, PDdsp, id);
    for (const k of ZS_KEEP) assert.strictEqual(n[k], cur[k], id + ": zmienił " + k);
    assert.strictEqual(n.notch, z.dsp.notch ?? PDdsp.notch, id + ": notch z poprzedniego zestawu");
    assert.strictEqual(n.haas, PDdsp.haas, id);
    for (const [k, v] of Object.entries(z.dsp)) assert.deepStrictEqual(n[k], v, id + ": " + k);
  }
  // „Czysta fonia” po „DX w szumie” = to samo co „Czysta fonia” od zera (wynik nie zależy od kolejności)
  assert.deepStrictEqual(zsPreset(zsPreset(PDdsp, PDdsp, "dx"), PDdsp, "clean"), zsPreset(PDdsp, PDdsp, "clean"));
}
console.log("zestawy OK");
