// SPDX-License-Identifier: GPL-3.0-only
// 19.12: wartości przy suwakach (web/slval.js) – format i to, że każdy suwak w index.html ma wartość.
"use strict";
const assert = require("assert"), fs = require("fs");
global.vfoSizes = require("../web/vfosize.js").vfoSizes;
const { slvText } = require("../web/slval.js");
assert.strictEqual(slvText("pct", 45), "45%");
assert.strictEqual(slvText("num", 7), "7");
assert.strictEqual(slvText("db", 3), "+3 dB"); assert.strictEqual(slvText("db", -5), "-5 dB"); assert.strictEqual(slvText("db", 0), "0 dB");
assert.strictEqual(slvText("vfo", 28), "32/24 px");
assert.strictEqual(slvText("pct", "x"), "");
const html = fs.readFileSync(__dirname + "/../web/index.html", "utf8");
for (const m of html.matchAll(/<input[^>]*type="range"[^>]*>/g)) {
  const after = html.slice(m.index + m[0].length, m.index + m[0].length + 200);
  const ok = /data-slv="/.test(m[0]) || /^\s*(<datalist[\s\S]*?<\/datalist>)?\s*<b[ >]/.test(after);
  assert.ok(ok, "suwak bez wartości: " + m[0].slice(0, 80));
}
assert.ok(html.indexOf('src="slval.js"') > html.indexOf('src="v1.js"'), "slval.js po v1.js");
// suwak motywu na górnym pasku celowo bez wartości – liczba przesuwałaby przyciski paska (prośba Tomka: nic się nie przesuwa)
assert.ok(!/dataset\.slv/.test(fs.readFileSync(__dirname + "/../web/app.js", "utf8")), "górny pasek bez zmian");
const v1 = fs.readFileSync(__dirname + "/../web/v1.js", "utf8");
assert.ok(v1.includes('data-k="1" data-slv="db"') && v1.includes('data-k="2" data-slv="num"'), "EQ TX: dB i Q");
console.log("slval OK");
