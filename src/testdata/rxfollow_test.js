// SPDX-License-Identifier: GPL-3.0-only
// Radio włączone po programie (zgłoszenie Tomka 28.12.2026): odbiór przechodzi sam na kartę radia, bez „Włącz audio”.
"use strict";
const fs = require("fs"), assert = require("assert"), path = require("path"), R = f => fs.readFileSync(path.join(__dirname, "../web", f), "utf8");
const a = R("audio.js"), code = a.slice(a.indexOf("// TX-AUDIO-PLAN-BEGIN"), a.indexOf("// TX-AUDIO-PLAN-END"));
const S710A = new Function(code + "\nreturn {pickDev,rxStale};")();
const st = s => ({ getTracks: () => [{ readyState: s }] }), radio = { deviceId: "r1", label: "Mikrofon (USB Audio Device) (0d8c:0013)" }, mic = { deviceId: "m1", label: "Mikrofon (Realtek)" };
const p = R("panel.js"), i = p.indexOf("async function rxFollow()"), fn = p.slice(i, p.indexOf("async function refreshDevices", i));
async function run(rx, inputs, o = {}) { let n = 0; const host = { rx, _rxq: o.q, state: { rx: o.state || (rx ? "on" : "off") } };
  await new Function("host", "devs", "P", "S710A", "pickDev", "startRx", fn + "\nreturn rxFollow();")(host, { inputs }, { aIn: o.aIn === undefined ? "r1" : o.aIn, aAuto: o.auto !== false }, S710A, S710A.pickDev, async () => { n++; }); return n; }
(async () => {
  assert.strictEqual(await run({ inDev: "", stream: st("live") }, [mic, radio]), 1, "radio doszło: z mikrofonu komputera na kartę radia");
  assert.strictEqual(await run({ inDev: "", stream: st("live") }, [mic, radio], { aIn: "" }), 1, "radio doszło, wybór automatyczny");
  assert.strictEqual(await run({ inDev: "r1", stream: st("ended") }, [mic, radio]), 1, "radio wyłączone i włączone");
  assert.strictEqual(await run({ inDev: "r1", stream: st("live") }, [mic, radio]), 0, "działa – np. podłączone słuchawki nie przerywają odbioru");
  assert.strictEqual(await run({ inDev: "r1", stream: st("ended") }, [mic]), 0, "radia nie ma – nic nie rób");
  assert.strictEqual(await run({ inDev: "", stream: st("live") }, [mic], { aIn: "" }), 0, "karta bez nazwy radia: dalej domyślna");
  assert.strictEqual(await run({ inDev: "", silent: true, stream: null }, [radio]), 0, "odtwarzanie z pliku");
  assert.strictEqual(await run(null, [radio]), 0, "zatrzymany ręcznie zostaje zatrzymany");
  assert.strictEqual(await run(null, [radio], { state: "error" }), 1, "komputer bez mikrofonu: błąd startu, radio doszło");
  assert.strictEqual(await run(null, [radio], { state: "error", auto: false }), 0, "bez automatycznego startu");
  // start w toku wybrał kartę ze starej listy (dziennik 22:44) – czekamy na jego koniec
  { const host = { rx: null, state: { rx: "off" } }; let n = 0; host._rxq = new Promise(r => setTimeout(() => { host.rx = { inDev: "", stream: st("live") }; r(); }, 20));
    await new Function("host", "devs", "P", "S710A", "pickDev", "startRx", fn + "\nreturn rxFollow();")(host, { inputs: [radio] }, { aIn: "r1", aAuto: true }, S710A, S710A.pickDev, async () => { n++; }); assert.strictEqual(n, 1, "start w toku"); }
  assert.ok(/devSig\(\)!==a\)\{await rxFollow\(\);applyTxAudio/.test(p) && /inDev: opts\.inDev/.test(a), "podpięte przy zmianie listy kart");
  console.log("rxfollow OK");
})();
