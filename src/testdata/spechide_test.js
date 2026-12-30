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
console.log("spechide OK");
