// SPDX-License-Identifier: GPL-3.0-only
// 19.12 (decyzja Tomka): jeden suwak „RF/SQL” na całą szerokość – idzie za tym, co ostatnio zmieniło się w radiu
// (RG0 albo SQ0), bo w wielu radiach to jedna gałka, której funkcję wybiera menu radia.
"use strict";
const assert = require("assert");
const el = {};
global.document = { getElementById: id => (el[id] = el[id] || { style: { display: "none" }, textContent: "", classList: { on: false, toggle(c, v) { this.on = v } } }) };
global.rfPct = rg => Math.round(rg * 100 / 255);
global.rfVis = (id, on) => { document.getElementById(id).style.display = on ? "" : "none" };
const { rsqPick, rfsqlUpd } = require("../web/rfsql.js");
const N = NaN;
assert.strictEqual(rsqPick({ rg: N, sq: N }, { rg: 100, sq: 0 }, "RG"), "RG", "start: RF");
assert.strictEqual(rsqPick({ rg: 100, sq: 0 }, { rg: 100, sq: 20 }, "RG"), "SQ", "kręcisz SQL → suwak SQL");
assert.strictEqual(rsqPick({ rg: 100, sq: 20 }, { rg: 100, sq: 20 }, "SQ"), "SQ", "bez zmian – zostaje");
assert.strictEqual(rsqPick({ rg: 100, sq: 20 }, { rg: 150, sq: 20 }, "SQ"), "RG", "kręcisz RF → suwak RF");
assert.strictEqual(rsqPick({ rg: N, sq: N }, { rg: N, sq: 30 }, "RG"), "SQ", "radio bez RF GAIN");
const v = {}, setR = (id, x) => { v[id] = x };
rfsqlUpd({}, setR); assert.strictEqual(el.rxRS.style.display, "none", "radio bez RF/SQL – bez wiersza");
rfsqlUpd({ RG0: "RG0255", SQ0: "SQ0000" }, setR); assert.strictEqual(el.rxRS.style.display, ""); assert.strictEqual(v.xRsq, 100, "RF 255 = 100%");
rfsqlUpd({ RG0: "RG0255", SQ0: "SQ0040" }, setR); assert.strictEqual(v.xRsq, 40, "zmiana SQL → suwak pokazuje SQL");
rfsqlUpd({ RG0: "RG0128", SQ0: "SQ0040" }, setR); assert.strictEqual(v.xRsq, 50, "zmiana RF → suwak pokazuje RF");
// Auto RF Gain: podpis suwaka = przycisk ze stanem z programu
assert.strictEqual(el.rsqLbl.textContent, "RF/SQL"); assert.ok(!el.rsqLbl.classList.on, "wyłączone – zwykły podpis");
rfsqlUpd({ RG0: "RG0200" }, setR, { busy: true }); assert.strictEqual(el.rsqLbl.textContent, "AUTO…"); assert.ok(el.rsqLbl.classList.on);
rfsqlUpd({ RG0: "RG0200" }, setR, { busy: false }); assert.strictEqual(el.rsqLbl.textContent, "AUTO");
// układ: jeden wiersz RF/SQL na całą szerokość pod AF, w AUDIO bez suwaków RF/SQL
const html = require("fs").readFileSync(__dirname + "/../web/index.html", "utf8");
const row = (html.match(/<div class="rxg" id="rxRS"[^\n]*/) || [""])[0];
assert.ok(/>RF\/SQL</.test(row) && /id="xRsq"[^>]*class="sm c25"/.test(row) && /data-slv="pct"/.test(row), "jeden suwak RF/SQL na całą szerokość z wartością");
assert.ok(/id="rsqLbl" data-ti="arfT"/.test(row) && !/disabled/.test(row), "podpis RF/SQL jest przyciskiem Auto RF");
assert.ok(html.indexOf('id="afBox"') < html.indexOf('id="rxRS"') && html.indexOf('id="rxRS"') < html.indexOf('id="xBC"'), "pod AF, nad DNF/NAR");
for (const id of ["xRfg", "xRfg2", "xSql", "xSql2", "d-rfsql"]) assert.ok(!html.includes('id="' + id + '"'), "bez starych suwaków: " + id);
assert.ok(html.indexOf("afgain.js") < html.indexOf("rfsql.js"), "rfsql.js po afgain.js (wspólne rfPct/rfVis)");
const css = require("fs").readFileSync(__dirname + "/../web/v1.css", "utf8");
assert.ok(/\.rxg \.c25\{grid-column:2\/6\}/.test(css), "suwak od kolumny 2 do 5 (szerokość NB+DNR)");
console.log("rfsql OK");
