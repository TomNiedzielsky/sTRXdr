// SPDX-License-Identifier: GPL-3.0-only
// Znacznik VFO na widmie i wodospadzie przy kręceniu gałką (zgłoszenie SP7ISV, IC-7610): web/vfofresh.js i klucz w loop (app.js).
const assert = require("assert"), fs = require("fs"), path = require("path");
const app = fs.readFileSync(path.join(__dirname, "../web/app.js"), "utf8");
// 1. wodospad maluje się od nowa także wtedy, gdy ruszył się sam znacznik (FIX i HOLD: widok stoi, nowego wiersza jeszcze nie ma)
const src = app.match(/const key=(rTop\+.*?);/)[1];
const key = cv => new Function("rTop", "view", "hover", "wf", "P", "return " + src)(5, { cs: 3600000, cv }, null, { clientWidth: 100, clientHeight: 50 }, { wf: "1" });
assert.notStrictEqual(key(3650000), key(3650400));
assert.strictEqual(key(3650000), key(3650000)); // znacznik stoi = bez malowania
// 2. kiedy znacznik idzie za świeżą częstotliwością: tylko widmo z Icoma w FIX, bez powiększenia
const { vfoFreshOn, vfoEase } = require("../web/vfofresh.js");
assert.ok(vfoFreshOn("icscope", 2, 1, true));
for (const a of [["ft4222", 2, 1, true], ["icscope", 0, 1, true], ["icscope", 2, 2, true], ["icscope", 2, 1, false], [undefined, 2, 1, true]]) assert.ok(!vfoFreshOn(...a), a.join());
// 3. ruch: w ok. 0,2 s jest na miejscu, nie przeskakuje celu, przy dużej zmianie (inne pasmo) staje od razu
let v = 3650000; for (let i = 0; i < 6; i++) { const n = vfoEase(v, 3651000, 33, 100000); assert.ok(n > v && n <= 3651000); v = n }
assert.ok(3651000 - v < 50, "po 0,2 s zostało " + (3651000 - v));
assert.strictEqual(vfoEase(3650000, 7100000, 33, 100000), 7100000);
assert.strictEqual(vfoEase(3650999.8, 3651000, 33, 100000), 3651000);
console.log("vfofresh OK");
