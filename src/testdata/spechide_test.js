// SPDX-License-Identifier: GPL-3.0-only
// „Ukryj widmo” (web/spechide.js): kiedy i jaki układ zakładek trafia na tablicę.
"use strict";
const assert = require("assert"), fs = require("fs"), path = require("path");
const { boardStart, boardState } = require("../web/spechide.js"), { BOARD_TABS } = require("../web/modboard.js");
const cl = (...c) => ({ contains: x => c.includes(x) });
assert.strictEqual(boardState(cl()), ""); assert.strictEqual(boardState(cl("specHid")), "hid");
assert.strictEqual(boardState(cl("specOut", "specHid")), "out", "odczepione widmo ma pierwszeństwo");
assert.deepStrictEqual(boardStart("hid", ["dx", "log"], BOARD_TABS), ["dx", "log"], "zapamiętany układ wraca");
assert.deepStrictEqual(boardStart("hid", ["dx", "zle", "dx"], BOARD_TABS), ["dx"], "śmieci i powtórki odpadają");
assert.deepStrictEqual(boardStart("hid", undefined, BOARD_TABS), []);
assert.deepStrictEqual(boardStart("out", ["dx"], BOARD_TABS), [], "odczepione widmo: pusta tablica jak dotąd");
assert.deepStrictEqual(boardStart("", ["dx"], BOARD_TABS), [], "widmo widoczne: zakładki w prawym panelu");
const web = f => fs.readFileSync(path.join(__dirname, "../web", f), "utf8");
assert.match(web("modboard.js"), /if\(was==="hid"\)\{P\.board=list;save\(\)\}/, "układ zapisywany tylko przy ukrytym widmie");
assert.ok(!/specHide:true/.test(web("app.js")), "domyślnie wyłączone");
// zgłoszenie SP7LK (30.12): tablica zakładek nie może zasłaniać Ustawień ani innych okien programu
const z = (f, sel) => +web(f).split("\n").find(l => l.startsWith(sel + "{")).match(/z-index:(\d+)/)[1];
assert.ok(z("modwin.css", "#modPh") < z("app.css", ".modal"), "tablica pod oknami programu");
assert.ok(z("modwin.css", "#modPh") > z("app.css", "#help"), "tablica nad widmem");
console.log("spechide OK");
