// SPDX-License-Identifier: GPL-3.0-only
// Zakładka DX: kolory źródeł spotów zmieniają się razem ze stanem z serwera, nie tylko po zmianie ustawień
// (zgłoszenie SP9AGB 28.12.2026: tylko DXSummit na zielono). Uruchom z src: node testdata/srcchips_test.js
"use strict";
const fs = require("fs"), vm = require("vm"), assert = require("assert");
const src = fs.readFileSync("web/panel.js", "utf8"), i = src.indexOf("let srcChipsH"), k = src.indexOf('$("srcChips").addEventListener', i);
assert.ok(i > 0 && k > i, "brak renderSrcChips");
assert.ok(/window\.onStatus=s=>\{\s*renderSrcChips\(\);/.test(src), "stan z serwera musi odświeżać przyciski");
let writes = 0, html = "", active = false;
const box = { matches: () => active, get innerHTML() { return html; }, set innerHTML(v) { html = v; writes++; } };
const ctx = { $: () => box, esc: String, serverCfg: { cluster: { telnet: true, dxsummit: true, hamqth: true, spothole: false } }, status: null };
vm.runInNewContext(src.slice(i, k) + ";this.draw=renderSrcChips", ctx);
const set = o => { ctx.status = { cluster: { srcs: o } }; ctx.draw(); }, st = key => new RegExp(`st-(\\w+)" data-k="${key}"`).exec(html)[1];
set({ telnet: { st: "error", err: "x" }, dxsummit: { st: "ok", n: 470 }, hamqth: { st: "connecting" } });
assert.strictEqual(st("hamqth"), "connecting");
set({ telnet: { st: "ok", n: 1 }, dxsummit: { st: "ok", n: 470 }, hamqth: { st: "ok", n: 200 } });
assert.deepStrictEqual([st("telnet"), st("hamqth"), st("spothole")], ["ok", "ok", "off"]);
const w = writes; ctx.draw(); ctx.draw(); assert.strictEqual(writes, w, "bez zmian nie rysuje od nowa");
active = true; set({ telnet: { st: "error" }, dxsummit: {}, hamqth: {} }); assert.strictEqual(writes, w, "w trakcie kliknięcia nie podmienia przycisku");
active = false; ctx.draw(); assert.strictEqual(st("telnet"), "error");
console.log("srcchips OK");
