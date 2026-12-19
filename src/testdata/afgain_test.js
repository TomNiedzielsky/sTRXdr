// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: głośność radia MAIN/SUB (web/afgain.js) – odczyt z radia → suwaki i widoczność.
"use strict";
const assert = require("assert");
const el = {};
const cls = () => { const c = new Set(); return { toggle: (k, on) => on ? c.add(k) : c.delete(k), has: k => c.has(k) } };
global.document = { getElementById: id => (el[id] = el[id] || { style: { display: "none" }, classList: cls(), value: "50" }) };
const rf = require("../web/rfsql.js");
// w przeglądarce rfPct/rfVis są wspólne z rfsql.js (zwykłe skrypty) – tu podajemy je globalnie
global.rfPct = rf.rfPct; global.rfVis = (id, on) => { document.getElementById(id).style.display = on ? "" : "none" };
const { afUpd, afMuteNext, AF_DEF } = require("../web/afgain.js");
const v = {}, setR = (id, x) => { v[id] = x };
afUpd({}, setR);
assert.strictEqual(el.afBox.style.display, "none", "radio bez AF GAIN – suwaków nie ma");
afUpd({ AG0: "AG0128" }, setR); // jeden odbiornik (FT-710, IC-7300…)
assert.strictEqual(el.afBox.style.display, ""); assert.strictEqual(el.afS.style.display, "none", "bez SUB – jeden suwak");
assert.ok(el.afBox.classList.has("one"), "jedno VFO – suwak na szerokość NB+DNR"); assert.strictEqual(el.afMute0.textContent, "AF");
assert.strictEqual(v.xAg0, 50);
afUpd({ AG0: "AG0255", AG1: "AG1000" }, setR); // FTDX101D: MAIN i SUB osobno
assert.strictEqual(el.afS.style.display, ""); assert.ok(!el.afBox.classList.has("one"), "dwa VFO – kolumny NB | DNR"); assert.strictEqual(el.afMute0.textContent, "AF M");
assert.strictEqual(v.xAg0, 100); assert.strictEqual(v.xAg1, 0, "SUB skręcony do zera");
// guzik wyciszenia: wycisza (0) i zapamiętuje, ponownie przywraca; bez pamięci ostrożne AF_DEF
assert.deepStrictEqual(afMuteNext(45, 0), { set: 0, mem: 45 });
assert.deepStrictEqual(afMuteNext(0, 45), { set: 45, mem: 45 });
assert.deepStrictEqual(afMuteNext(0, 0), { set: AF_DEF, mem: 0 });
assert.ok(AF_DEF > 0 && AF_DEF <= 50, "odciszenie bez pamięci nie za głośno");
console.log("afgain OK");
// Układ (prośba Tomka 19.12): Tłumacz w wierszu WIDTH/SHIFT, głośność AF na dawnym miejscu Tłumacza (panel Odbiornik)
{
  const html = require("fs").readFileSync(__dirname + "/../web/index.html", "utf8");
  const ws = html.slice(html.indexOf('<div class="kv ws">')); const wsEnd = ws.indexOf("</div>");
  assert.ok(ws.slice(0, wsEnd).includes('id="trOpen"'), "Tłumacz obok WIDTH/SHIFT");
  const rx = html.slice(html.indexOf('<div class="kcol rx">'));
  assert.ok(!rx.slice(0, rx.indexOf('id="afBox"') + 400).includes('id="trOpen"'), "Tłumacza nie ma przy AF");
  // 19.12: kolejność AGC, NB/DNR, AF, RF, SQL, DNF/NAR (na dole); wszystkie w stałych kolumnach (.rxg)
  const rxEnd = rx.slice(0, rx.indexOf('<div class="kcol txc">'));
  const at = id => rxEnd.indexOf('id="' + id + '"');
  const order = ["gtSeg", "xNB", "afBox", "rxRS", "xBC"]; // RF | SQL w jednym wierszu – panel nie rośnie
  order.forEach((id, i) => { assert.ok(at(id) > 0, id); if (i) assert.ok(at(order[i - 1]) < at(id), "kolejność: " + order[i - 1] + " przed " + id) });
  assert.ok(/id="afMute0"[^>]*>AF</.test(rxEnd) && rxEnd.includes('id="afMute1"'), "guziki wyciszenia AF");
  assert.strictEqual((rxEnd.match(/class="btn sm lbtn c[14]" disabled/g) || []).length, 2, "RF i SQL – nieaktywne podpisy");
  assert.strictEqual((rxEnd.match(/<div class="rxg"/g) || []).length, 4, "4 wiersze w kolumnach (jak dawniej + AF)");
  for (const id of ["xNL", "xRL", "xAg0", "xAg1", "xRfg2", "xSql2"]) assert.ok(new RegExp('id="' + id + '"[^>]*data-slv=').test(rxEnd), "wartość przy " + id);
}
