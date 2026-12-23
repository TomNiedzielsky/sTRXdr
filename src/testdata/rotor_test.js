// SPDX-License-Identifier: GPL-3.0-only
// Rotor: wpisany kierunek, długa droga, napis stanu, STOP zawsze w dolnym pasku (poza zakładkami).
"use strict";
const assert = require("assert");
const { rotDeg, rotLong, rotText } = require("../web/rotor.js");
for (const [t, w] of [["87", 87], [" 087° ", 87], ["0", 0], ["360", 0], ["361", null], ["-5", null], ["", null], ["9x", null], ["12.5", null]])
  assert.strictEqual(rotDeg(t), w, JSON.stringify(t));
assert.strictEqual(rotLong(87), 267); assert.strictEqual(rotLong(292), 112);
assert.strictEqual(rotText({ conn: false, az: 5 }, "brak"), "brak");
assert.strictEqual(rotText({ conn: true, az: 5 }, ""), "5°");
assert.strictEqual(rotText({ conn: true, az: 5, moving: true, goal: 90 }, ""), "5° → 90°");
const html = require("fs").readFileSync(__dirname + "/../web/index.html", "utf8");
const bar = html.slice(html.indexOf('id="logbar"'), html.indexOf('id="modal"'));
assert.ok(/id="rotBox" style="display:none"/.test(bar) && /id="rotStop"/.test(bar), "STOP w dolnym pasku, domyślnie schowane");
console.log("rotor OK");
