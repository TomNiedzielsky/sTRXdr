// SPDX-License-Identifier: GPL-3.0-only
// Profil Hamlib: przyciski, których radio nie ma, są wyszarzone; w pozostałych radiach nic się nie zmienia.
"use strict";
const assert = require("assert"), fs = require("fs"), vm = require("vm");
const js = fs.readFileSync(__dirname + "/../web/radio.js", "utf8"), html = fs.readFileSync(__dirname + "/../web/index.html", "utf8");
const a = js.indexOf("const HL_DIM="), b = js.indexOf("\n// 3.1.2 (zgłoszenie IK3CHK)", a);
assert.ok(a > 0 && b > a);
const el = {}, $ = id => el[id] = el[id] || { disabled: false, children: [{ disabled: false }, { disabled: false }] };
const ctx = vm.createContext({ $ });
vm.runInContext(js.slice(a, b) + ";this.dim=hamlibDim;this.ids=HL_DIM", ctx);
for (const id in ctx.ids) assert.ok(html.includes(`id="${id}"`), "nie ma w oknie: " + id);
ctx.dim({ nb: true, dnr: false }, { pre: ["OFF"], att: ["OFF", "12 dB"] });
assert.ok(!el.xNB.disabled && el.xNR.disabled && el.xDnr.disabled && el.xST.disabled, "tylko NB");
assert.ok(el.paSeg.children[0].disabled && !el.raSeg.children[0].disabled, "AMP brak, ATT jest");
ctx.dim(null, { pre: ["IPO"], att: ["OFF"] }); // powrót do FT-710 i innych
for (const id in ctx.ids) assert.ok(!el[id].disabled, id + " po zmianie radia");
assert.ok(!el.paSeg.children[0].disabled);
console.log("hamlibdim OK");
