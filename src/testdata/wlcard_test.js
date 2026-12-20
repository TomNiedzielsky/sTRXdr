// SPDX-License-Identifier: GPL-3.0-only
// Zgłoszenie Tomka 20.12: Winlink – pole „Karta dźwiękowa radia” było tekstem z domyślnym „USB Audio CODEC”,
// a FT-710 pod Windows to „USB Audio Device” → ardopcf stawał. web/wlcard.js: lista kart, ★ karta radia.
// Uruchom z src: node testdata/wlcard_test.js
"use strict";
const assert = require("assert"), fs = require("fs");
const web = f => fs.readFileSync(__dirname + "/../web/" + f, "utf8");
const { wlCardName, wlCards, wlCardPick } = require("../web/wlcard.js");

// 1. Nazwy kart z etykiet przeglądarki (Windows, Linux/PipeWire, macOS)
const N = {
  "Głośniki (USB Audio Device) (0d8c:0013)": "USB Audio Device",
  "Speakers (2- USB Audio CODEC ) (08bb:2902)": "USB Audio CODEC",
  "Domyślny - Mikrofon (USB Audio Device) (0d8c:0013)": "USB Audio Device",
  "Komunikacja - Głośniki (Realtek(R) Audio)": "Realtek(R) Audio",
  "USB Audio Device Analog Stereo": "USB Audio Device",
  "USB Audio Device Mono": "USB Audio Device",
  "USB Audio CODEC": "USB Audio CODEC",
};
for (const [l, w] of Object.entries(N)) assert.strictEqual(wlCardName(l), w, l);

// 2. FT-710 pod Windows (zgłoszenie): karta radia z ★ na początku, bez powtórzeń i bez „Domyślny/Komunikacja”
const win = {
  outputs: [{ deviceId: "default", label: "Domyślny - Głośniki (USB Audio Device) (0d8c:0013)" },
    { deviceId: "communications", label: "Komunikacja - Głośniki (Realtek(R) Audio)" },
    { deviceId: "spk", label: "Głośniki (Realtek(R) Audio)" }, { deviceId: "ft", label: "Głośniki (USB Audio Device) (0d8c:0013)" }],
  inputs: [{ deviceId: "ftin", label: "Mikrofon (USB Audio Device) (0d8c:0013)" }, { deviceId: "mic", label: "Mikrofon (Realtek(R) Audio)" }],
};
const cw = wlCards(win, "Głośniki (USB Audio Device) (0d8c:0013)");
assert.deepStrictEqual(cw, [{ name: "USB Audio Device", radio: true }, { name: "Realtek(R) Audio", radio: false }]);
// BEZ poprawki zostawało „USB Audio CODEC” (ardopcf stawał); teraz sama wybiera się karta radia
assert.strictEqual(wlCardPick("USB Audio CODEC", cw), "USB Audio Device", "domyślne CODEC, którego nie ma → karta radia");
assert.strictEqual(wlCardPick("", cw), "USB Audio Device");
assert.strictEqual(wlCardPick("Realtek(R) Audio", cw), "Realtek(R) Audio", "świadomy wybór użytkownika zostaje");
assert.strictEqual(wlCardPick("plughw:1,0", cw), "plughw:1,0", "wpisane ręcznie zostaje");

// 3. Radio z prawdziwym „USB Audio CODEC” – zapis bez zmian (nic się nie psuje)
const codec = [{ name: "USB Audio CODEC", radio: true }];
assert.strictEqual(wlCardPick("USB Audio CODEC", codec), "USB Audio CODEC");
// Brak zgody na urządzenia (pusta lista) – zapis bez zmian
assert.strictEqual(wlCardPick("USB Audio CODEC", []), "USB Audio CODEC");

// 4. Linux (PipeWire): „Monitor of …” pominięte
const lin = { outputs: [{ deviceId: "a", label: "USB Audio Device Analog Stereo" }, { deviceId: "b", label: "Built-in Audio Analog Stereo" }],
  inputs: [{ deviceId: "c", label: "Monitor of USB Audio Device Analog Stereo" }, { deviceId: "d", label: "USB Audio Device Mono" }] };
assert.deepStrictEqual(wlCards(lin, "USB Audio Device Analog Stereo").map(c => c.name), ["USB Audio Device", "Built-in Audio"]);

// 5. Wpięcie w program
const h = web("index.html");
assert.ok(/<select id="wlAudio"><\/select>/.test(h), "pole karty = lista");
assert.ok(h.indexOf('src="wlcard.js"') > 0 && h.indexOf('src="wlcard.js"') < h.indexOf('src="winlink.js"'));
assert.ok(/wlAudioFill\(c\.audio/.test(web("winlink.js")) && /wlAudioFill\(\)/.test(web("panel.js")));
assert.ok(/await wlSaveConf\(\); \/\/ karta z listy/.test(web("winlink.js")), "wybrana karta zapisana przed startem");
console.log("ok wlcard");
