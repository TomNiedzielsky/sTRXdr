// SPDX-License-Identifier: GPL-3.0-only
// „Ustaw radio” w FM 10 m: Icom i Hamlib dostają odstęp przed kierunkiem, Yaesu – kolejność bez zmian.
"use strict";
const assert = require("assert");
const src = require("fs").readFileSync(__dirname + "/../web/v1.js", "utf8");
const m = src.match(/const seq=\["MD04;"[\s\S]*?(?=\n\s*if\(!catSet\(seq\[0\]\)\))/);
assert.ok(m, "fmApply w v1.js");
const run = new Function("document", "f", "dir", "k", "t", "enc", m[0] + "\nreturn seq");
const seq = (cls, dir) => run({ body: { className: cls } }, 29620000, dir, 200, 12, true).join("");
const tail = "CN00012;CT02;";
for (const id of ["r-ic7300", "r-ic7300mk2", "dark r-ic7610 x", "r-hamlib"])
  assert.strictEqual(seq(id, 2), "MD04;FA029620000;EX0103180200;OS02;" + tail);
for (const id of ["r-ft710", "r-ftdx101d", "r-ftdx10"])
  assert.strictEqual(seq(id, 2), "MD04;FA029620000;OS02;EX0103180200;" + tail);
assert.strictEqual(seq("r-ic7300", 0), "MD04;FA029620000;OS00;" + tail);
console.log("fmicom OK");
