// SPDX-License-Identifier: GPL-3.0-only
// Własne skróty klawiszowe (web/keymap.js): nazwy klawiszy, zmiany względem domyślnych, brak funkcji włączających nadawanie.
"use strict";
const assert = require("assert"), fs = require("fs"), path = require("path"), eq = assert.strictEqual;
const { kmId, kmName, kmGet, kmSet, kmFind, KM_DEF } = require("../web/keymap.js");
const web = f => fs.readFileSync(path.join(__dirname, "../web", f), "utf8");
const k = (key, code, o) => kmId({ key, code, ...o });
eq(k("m", "KeyM"), "M"); eq(k("a", "KeyQ"), "A", "litera wg układu (AZERTY)"); eq(k("ь", "KeyM"), "M", "cyrylica: wg miejsca");
eq(k("!", "Digit1", { shiftKey: true }), "Shift+Digit1"); eq(k("F8", "F8", { altKey: true }), "Alt+F8"); eq(k("5", "Numpad5"), "Numpad5");
for (const [a, b] of [["Escape", "Escape"], ["Enter", "Enter"], [" ", "Space"], ["ArrowUp", "ArrowUp"], ["F1", "F1"], ["F4", "F4"], ["Tab", "Tab"]]) eq(k(a, b), "", "zarezerwowany " + b);
eq(k("F4", "F4", { altKey: true }), "", "Alt+F4"); eq(k("w", "KeyW", { ctrlKey: true }), "", "Ctrl+W"); eq(k("?", "Slash", { shiftKey: true }), "", "pomoc");
eq(k("ą", "KeyA", { getModifierState: m => m === "AltGraph" }), "", "AltGr = polska litera");
eq(kmName("Alt+Shift+Digit2"), "Alt+Shift+2"); eq(kmName("NumpadAdd"), "Num +"); eq(kmName("M"), "M");
const ids = ["mute", "nb", "b20", "b40"];
// bez zmian użytkownika: dokładnie dawne skróty, także z Shift
assert.deepStrictEqual(KM_DEF, { mute: "M", rnn: "N", anf: "A", nb: "B", rec: "R", log: "L", peak: "P" });
eq(kmFind(undefined, ids, "M"), "mute"); eq(kmFind({}, ids, "Shift+M"), "mute"); eq(kmFind({}, ids, "Alt+M"), ""); eq(kmFind({}, ids, ""), "");
let m = kmSet(undefined, "b20", "Digit2"); eq(kmFind(m, ids, "Digit2"), "b20");
m = kmSet(m, "b40", "Shift+Digit2"); eq(kmFind(m, ids, "Shift+Digit2"), "b40"); eq(kmFind(m, ids, "Digit2"), "b20");
m = kmSet(m, "nb", ""); eq(kmFind(m, ids, "B"), "", "usunięty domyślny"); eq(kmGet(m, "nb"), "");
m = kmSet(m, "nb", "B"); assert.ok(!("nb" in m), "powrót do domyślnego nie zostaje w ustawieniach");
// żaden skrót nie uruchamia nadawania
const src = web("keymap.js");
for (const id of ["pttBtn", "ft8CQ", "ft8Auto", "cwSendB", "pskSend", "rttySend", "sstvSend", "swrBtn", "pttPress", "keyerPlay", "wlGo"]) assert.ok(!src.includes(id), "nadawanie ze skrótu: " + id);
// przyciski, które naciska, są w oknie
const html = web("index.html");
for (const [, id] of src.matchAll(/(?:click\(['"`]#|next\("|slide\("|,")(\w+(?:Seg|On|Btn)|x[A-Z]\w+|dMute|afMute0|trOpen|sideTabs)\b/g)) assert.ok(html.includes(`id="${id}"`), "brak " + id);
// kolejność w panel.js: przypisywanie przed PTT, pola tekstowe przed skrótami
const p = web("panel.js"); assert.ok(p.indexOf("kmGrab(e)") < p.indexOf("const k=P.pttKey;\n") && p.indexOf("if(isTyping())return;") < p.indexOf("kmRun(e)"));
console.log("keymap OK");
