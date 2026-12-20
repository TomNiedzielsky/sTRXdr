// SPDX-License-Identifier: GPL-3.0-only
// Zgłoszenie IK3CHK (19.12, FTDX101D): „nie widać sterowania odbiornikiem SUB”. Przełącznik MAIN|SUB był mały i nic nie mówiło,
// że przyciski sterują SUB. Teraz: body.rxsub (web/radio.js) → znaczek „SUB” w Odbiorniku i ramka IPO/ATT (web/v1.css).
const assert = require("assert"), fs = require("fs");
const web = f => fs.readFileSync(__dirname + "/../web/" + f, "utf8");
const radio = web("radio.js"), css = web("v1.css");

// 1. Klasa body.rxsub ustawiana przy kliknięciu i przy stanie z serwera (tylko FTDX101D)
assert.ok(/function rxSubMark\(v\)\{document\.body\.classList\.toggle\("rxsub",v==="sub"\)\}/.test(radio), "rxSubMark");
assert.ok(/send\(\{cmd:"rxSel",value:b\.dataset\.v\}\)[^\n]*rxSubMark\(b\.dataset\.v\)/.test(radio), "klik MAIN|SUB → znaczek");
assert.ok(/r\.rxSub&&\(id==="ftdx101d"\|\|id==="ic7610"\)\?"sub":"main"[^\n]*rxSubMark\(v\)/.test(radio), "stan z serwera → znaczek (inne radia = MAIN)");

// 2. Działanie rxSubMark na udawanym body
const cls = new Set(), document = { body: { classList: { toggle: (c, on) => on ? cls.add(c) : cls.delete(c) } } };
const fn = new Function("document", radio.match(/function rxSubMark\(v\)\{[^}]*\}/)[0] + ";return rxSubMark")(document);
fn("sub"); assert.ok(cls.has("rxsub"), "SUB → klasa"); fn("main"); assert.ok(!cls.has("rxsub"), "MAIN → bez klasy");

// 3. Wygląd: znaczek w Odbiorniku, ramka IPO/ATT przez outline (bez zmiany układu – zasada Tomka „nic się nie przesuwa”)
assert.ok(/body\.rxsub \.kcol\.rx>\.lbl:first-child::after\{content:" · SUB"/.test(css), "znaczek SUB w Odbiorniku");
assert.ok(/body\.rxsub #paSeg,body\.rxsub #raSeg\{outline:/.test(css), "ramka IPO/ATT");
assert.ok(!/body\.rxsub[^{]*\{[^}]*(margin|border:|width|height)/.test(css), "przy SUB nic się nie przesuwa");

// 4. Podpowiedź mówi, co steruje SUB (PL i EN)
assert.ok(radio.includes("Przy SUB te same przyciski") && radio.includes("With SUB the same controls"), "podpowiedź PL/EN");
console.log("rxsub_test OK");
