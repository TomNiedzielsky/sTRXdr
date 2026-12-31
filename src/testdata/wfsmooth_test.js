// SPDX-License-Identifier: GPL-3.0-only
// Płynny wodospad przy wolnym widmie i komunikaty nad widmem bez przesuwania obrazu (SP7ISV, 31.12).
const assert = require("assert"), fs = require("fs"), path = require("path");
const rd = f => fs.readFileSync(path.join(__dirname, "../web/", f), "utf8");
const { wfSlide, wfSharp } = require("../web/wfsmooth.js");
// 1. IC-7610: ramka co 240 ms, prędkość 3 na ekranie Retina = wiersz 6 px; ma zjechać krokami po 1 px, bez skoku
let last = wfSlide(0, 240, 6); assert.strictEqual(last, 6);
for (let t = 0; t <= 240; t += 16) { const v = wfSlide(t, 240, 6); assert.ok(v <= last && last - v <= 1, t + " ms: " + last + "→" + v); last = v }
assert.strictEqual(last, 0);
assert.strictEqual(wfSlide(5000, 240, 6), 0); // radio nadaje, brak nowych wierszy = wodospad stoi
for (let t = 0; t < 200; t += 20) assert.strictEqual(wfSlide(t, 90, 3), 0); // FT-710 bez zmian
// 2. komunikat leży nad widmem: pudełko nie zajmuje miejsca w układzie
const css = rd("app.css");
assert.ok(/<div id="bannerBox"><div id="banner"><\/div><\/div>/.test(rd("index.html")));
assert.ok(/#bannerBox\{[^}]*height:0;margin-bottom:-5px/.test(css) && /#banner\{[^}]*position:absolute/.test(css));
// 3. „Ostry wodospad”: domyślnie wygładzony jak dotąd; ostry tylko przy powiększaniu (przy zmniejszaniu ginęłyby wąskie sygnały)
assert.ok(!wfSharp(undefined, 1500, 850) && wfSharp(true, 1500, 850) && !wfSharp(true, 600, 850));
const app = rd("app.js"); assert.ok(app.indexOf("imageSmoothingEnabled=!(window.wfSharp") < app.indexOf("drawImage(ring,0,r") && !app.includes("imageSmoothingEnabled=true"));
console.log("wfsmooth OK");
