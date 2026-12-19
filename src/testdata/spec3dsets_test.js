// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: zestawy ustawień 3D (web/spec3dsets.js).
const assert = require("assert");
const { S3SETS0, s3Snap, s3Load, s3SetNames } = require("../web/spec3dsets.js");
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
assert.deepStrictEqual(s3SetNames({ "b": {}, "a": {}, "SQ9TN 19.12": {} }), ["SQ9TN 19.12", "a", "b"]);
console.log("spec3dsets OK");
