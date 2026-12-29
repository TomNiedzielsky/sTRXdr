// SPDX-License-Identifier: GPL-3.0-only
// 3.6 (pomysł Tomka 29.12): przytrzymanie na widmie – im dalej od miejsca kliknięcia, tym szybciej.
"use strict";
const assert = require("assert"), fs = require("fs"), path = require("path");
const { jogRate, jogClamp, JOG_DEAD } = require("../web/specjog.js");
const r = dx => jogRate(dx, 1000, 100000);
assert.strictEqual(Math.abs(r(0)), 0);
assert.strictEqual(Math.abs(r(JOG_DEAD)), 0, "drgnięcie ręki przy kliknięciu nie stroi");
assert.strictEqual(r(JOG_DEAD + 100), 5000);
assert.strictEqual(r(JOG_DEAD + 200), 10000, "dwa razy dalej = dwa razy szybciej");
assert.strictEqual(r(-JOG_DEAD - 200), -10000, "w lewo = w dół");
assert.strictEqual(jogRate(500, 0, 100000), 0);
assert.strictEqual(jogClamp(80e6, 56e6), 56e6); assert.strictEqual(jogClamp(1000, 75e6), 30000);
const html = fs.readFileSync(path.join(__dirname, "../web/index.html"), "utf8");
assert.ok(html.indexOf('src="vfodigit.js"') > 0 && html.indexOf('src="specjog.js"') > html.indexOf('src="vfodigit.js"'), "po vfodigit.js (vfoTop)");
console.log("specjog OK");
