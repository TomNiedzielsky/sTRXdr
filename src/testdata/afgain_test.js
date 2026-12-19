// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: głośność radia MAIN/SUB (web/afgain.js) – odczyt z radia → suwaki i widoczność.
"use strict";
const assert = require("assert");
const el = {};
global.document = { getElementById: id => (el[id] = el[id] || { style: { display: "none" } }) };
const rf = require("../web/rfsql.js");
// w przeglądarce rfPct/rfVis są wspólne z rfsql.js (zwykłe skrypty) – tu podajemy je globalnie
global.rfPct = rf.rfPct; global.rfVis = (id, on) => { document.getElementById(id).style.display = on ? "" : "none" };
const { afUpd } = require("../web/afgain.js");
const v = {}, setR = (id, x) => { v[id] = x };
afUpd({}, setR);
assert.strictEqual(el.afBox.style.display, "none", "radio bez AF GAIN – suwaków nie ma");
afUpd({ AG0: "AG0128" }, setR); // jeden odbiornik (FT-710, IC-7300…)
assert.strictEqual(el.afBox.style.display, ""); assert.strictEqual(el.afS.style.display, "none", "bez SUB – jeden suwak");
assert.strictEqual(el.afM.style.display, "none", "bez SUB – bez litery M");
assert.strictEqual(v.xAg0, 50);
afUpd({ AG0: "AG0255", AG1: "AG1000" }, setR); // FTDX101D: MAIN i SUB osobno
assert.strictEqual(el.afS.style.display, ""); assert.strictEqual(el.afM.style.display, "");
assert.strictEqual(v.xAg0, 100); assert.strictEqual(v.xAg1, 0, "SUB skręcony do zera");
console.log("afgain OK");
// Układ (prośba Tomka 19.12): Tłumacz w wierszu WIDTH/SHIFT, głośność AF na dawnym miejscu Tłumacza (panel Odbiornik)
{
  const html = require("fs").readFileSync(__dirname + "/../web/index.html", "utf8");
  const ws = html.slice(html.indexOf('<div class="kv ws">')); const wsEnd = ws.indexOf("</div>");
  assert.ok(ws.slice(0, wsEnd).includes('id="trOpen"'), "Tłumacz obok WIDTH/SHIFT");
  const rx = html.slice(html.indexOf('<div class="kcol rx">'));
  assert.ok(!rx.slice(0, rx.indexOf('id="afBox"') + 400).includes('id="trOpen"'), "Tłumacza nie ma przy AF");
  assert.ok(rx.includes('<div class="vrow"><span id="afBox"'), "AF na miejscu Tłumacza");
}
