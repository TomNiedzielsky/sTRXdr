// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: zestawy ustawień 3D (web/spec3dsets.js).
const assert = require("assert");
const { S3SETS0, S3SETSN, s3Snap, s3Load, s3SetNames, s3SetLabel, s3SetDesc, s3Full } = require("../web/spec3dsets.js");
const { S3PAR, S3OPT } = require("../web/spec3d.js");
const { S3D0 } = require("../web/spec3d.js");
// gotowy zestaw Tomka: tylko znane klucze, właściwe typy, wszystkie ustawienia (także schowane)
const t = S3SETS0["SQ9TN 19.12"];
for (const k in t) { assert.ok(k in S3D0, "nieznany klucz " + k); assert.strictEqual(typeof t[k], typeof S3D0[k], k) }
for (const k in S3D0) if (!["s3Graph", "s3VfoF"].includes(k)) assert.ok(k in t, "brak w zestawie: " + k);
assert.strictEqual(t.s3Persp, 0.31); assert.strictEqual(t.s3Anch, "front"); assert.strictEqual(t.s3CxV, "fix");
// zapis → wczytanie odtwarza wszystko; obce klucze i złe typy pomijane
const P = { s3Depth: 77, s3VfoC2: "#123456", inne: 5 };
const snap = s3Snap(P, S3D0);
assert.strictEqual(snap.s3Depth, 77); assert.strictEqual(snap.s3VfoC2, "#123456"); assert.strictEqual(snap.s3Bri, S3D0.s3Bri); assert.ok(!("inne" in snap));
const Q = { inne: 1 }; assert.strictEqual(s3Load(Q, { ...snap, zle: 1, s3Bri: "x" }, S3D0), Object.keys(S3D0).length - 1);
assert.strictEqual(Q.s3Depth, 77); assert.strictEqual(Q.s3Bri, undefined); assert.strictEqual(Q.inne, 1);
// lista: gotowe najpierw, potem własne alfabetycznie, bez dubli
assert.deepStrictEqual(s3SetNames({ "b": {}, "a": {}, "SQ9TN 19.12": {} }), ["calm", "tunnel", "flight", "busy", "SQ9TN 19.12", "a", "b"]);
// 21.12: 4 gotowe zestawy – znane klucze, wartości w zakresie suwaków / z listy opcji, nazwa i opis PL/EN
for (const k of ["calm", "tunnel", "flight", "busy"]) {
  const z = s3Full(k, S3SETS0[k], S3D0);
  for (const p of S3PAR) assert.ok(z[p.k] >= p.min && z[p.k] <= p.max, k + ": " + p.k + "=" + z[p.k]);
  for (const p of S3OPT) assert.ok(p.c || p.o.some(o => o[0] === z[p.k]), k + ": " + p.k + "=" + z[p.k]);
  for (const x in S3SETS0[k]) assert.ok(x in S3D0, k + ": nieznany klucz " + x);
  assert.ok(s3SetLabel(k, true) && s3SetLabel(k, false) && s3SetDesc(k, true).length > 30 && s3SetDesc(k, false).length > 30);
}
assert.strictEqual(s3SetLabel("calm", true), "Spokojna fonia"); assert.strictEqual(s3SetLabel("SQ9TN 19.12", true), "SQ9TN 19.12");
assert.strictEqual(s3SetDesc("SQ9TN 19.12", true), "");
// gotowy zestaw = domyślne + różnica (np. „Gęste pasmo” wraca do domyślnej głębi siatki), własny bez zmian
assert.strictEqual(s3Full("busy", S3SETS0.busy, S3D0).s3Grid, S3D0.s3Grid);
// gotowe zestawy nie zmieniają koloru VFO wybranego przez użytkownika; własny zestaw kolor pamięta
for (const k in S3SETS0) { const u = { s3VfoC: "#123456" }; s3Load(u, s3Full(k, S3SETS0[k], S3D0), S3D0); assert.strictEqual(u.s3VfoC, "#123456", k); assert.ok("s3Depth" in u) }
{ const u = { s3VfoC: "#123456" }; s3Load(u, s3Full("moj", { s3VfoC: "#abcdef" }, S3D0), S3D0); assert.strictEqual(u.s3VfoC, "#abcdef") }
const mine = { s3Depth: 5 }; assert.strictEqual(s3Full("moj", mine, S3D0), mine);
// skala głębi: domyślnie AUTO-HOLD (decyzja Tomka 21.12), krótkie nazwy opcji z dymkiem
const sc = S3OPT.find(p => p.k === "s3Scale"); assert.strictEqual(sc.d, "hold");
for (const p of S3OPT) if (p.o) for (const o of p.o) assert.ok(o[1].length <= 16, "za długa nazwa opcji: " + o[1]);
console.log("spec3dsets OK");
