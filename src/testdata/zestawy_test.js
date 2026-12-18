// Zestawy audio (web/zestawy.js): import bierze tylko znane ustawienia filtrów o właściwym typie; reszta bez zmian.
"use strict";
const assert = require("assert");
const { zsMerge, zsAutoOpis } = require("../web/zestawy.js");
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
console.log("zestawy OK");
