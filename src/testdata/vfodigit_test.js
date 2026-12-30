// SPDX-License-Identifier: GPL-3.0-only
// 3.6 (pomysł Tomka 29.12): klik w cyfrę VFO, kółko zmienia właśnie ją – w granicach radia.
"use strict";
const assert = require("assert");
const { vfoTop, digStep, digHtml, wheelTicks } = require("../web/vfodigit.js");
const eq = assert.strictEqual;
eq(digStep(3785000, 100000, 1, 75e6), 3885000, "setki kHz");
eq(digStep(3785123, 1000, -1, 75e6), 3784123, "niższe cyfry zostają");
eq(digStep(3985000, 100000, 1, 75e6), 4085000, "przeniesienie na MHz");
eq(digStep(1850000, 1e6, -1, 75e6), 850000);
eq(digStep(850000, 1e6, -1, 75e6), 850000, "poniżej 30 kHz nie schodzi");
eq(digStep(30000, 10, -1, 75e6), 30000);
eq(digStep(50e6, 1e7, 1, vfoTop("ft891")), 50e6, "FT-891 kończy się na 56 MHz");
eq(digStep(50e6, 1e7, 1, vfoTop("ic7610")), 60e6, "IC-7610: równo 60 MHz jeszcze wolno");
eq(digStep(74.7e6, 1e5, 3, vfoTop("ic7300")), 74.8e6, "staje na ostatniej dobrej wartości");
eq(vfoTop("ft710"), 75e6); eq(vfoTop("hamlib"), 470e6, "Hamlib: też 2 m i 70 cm"); eq(vfoTop(undefined), 75e6);
eq(digHtml(3785000, 100000), '3.<b class="vdig">7</b>85.000');
eq(digHtml(14074000, 1), '14.074.00<b class="vdig">0</b>');
eq(digHtml(4074000, 1e7), '<b class="vdig">0</b>4.074.000', "cyfra dziesiątek MHz nie znika");
eq(digHtml(74000, 1000), '0.07<b class="vdig">4</b>.000');
const st = { acc: 0 };
eq(wheelTicks(st, { deltaY: -100, deltaMode: 0 }), 1, "ząbek w górę = +1");
eq(wheelTicks(st, { deltaY: 0, deltaX: 100, deltaMode: 0 }), -1, "Shift: ruch w deltaX");
eq(wheelTicks(st, { deltaY: 3, deltaMode: 1 }), -1, "Firefox: linie");
eq([1, 2, 3, 4, 5].map(() => wheelTicks(st, { deltaY: -10, deltaMode: 0 })).join(), "0,0,0,1,0", "gładzik nie przeskakuje");
// 29.12 (Tomek): łapka nad oboma VFO; strzałka w bok tylko przy wciśniętym przycisku (przeciąganie VFO-A)
const css = require("fs").readFileSync(__dirname + "/../web/v1.css", "utf8");
assert.ok(/\.lcd \.freq\{cursor:pointer/.test(css) && /#vfo:active\{cursor:ew-resize\}/.test(css), "łapka nad cyframi");
eq(digHtml(145500000, 1000), '145.50<b class="vdig">0</b>.000');
console.log("vfodigit OK");
