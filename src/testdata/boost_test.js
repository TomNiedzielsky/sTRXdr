// SPDX-License-Identifier: GPL-3.0-only
// Podbicie głośności (PC, zakładka Audio): 0…+12 dB za suwakiem głośności, z miękkim ogranicznikiem (web/dsp-worklet.js, softLim).
// 0 dB = tor bit w bit jak bez podbicia; +6 dB ≈ ×2 na cichym sygnale; +12 dB na głośnym sygnale nie przekracza 1,0 (ogranicznik miękki, kolano 0,85).
// Uruchomienie: node testdata/boost_test.js
const fs = require("fs"), os = require("os"), path = require("path"), assert = require("assert");
const root = path.join(__dirname, "..");
const SR = 48000;
async function loadRx() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "boost-"));
  fs.copyFileSync(path.join(root, "web/rnnoise-sync.js"), path.join(dir, "rnnoise-sync.mjs"));
  fs.copyFileSync(path.join(root, "web/vadauto.js"), path.join(dir, "vadauto.mjs")); // 3.1.0: bramka VAD AUTO
  fs.writeFileSync(path.join(dir, "w.mjs"), fs.readFileSync(path.join(root, "web/dsp-worklet.js"), "utf8").replace('"./rnnoise-sync.js"', '"./rnnoise-sync.mjs"').replace('"./vadauto.js"', '"./vadauto.mjs"'));
  const reg = {};
  globalThis.AudioWorkletProcessor = class { constructor() { this.port = { postMessage() {}, onmessage: null }; } };
  globalThis.sampleRate = SR;
  globalThis.registerProcessor = (n, c) => { reg[n] = c; };
  await import("file://" + path.join(dir, "w.mjs"));
  return reg["s710-rx"];
}
const base = (o) => Object.assign({ rnn: false, bp: false, agc: false, nb: false, snr: false, anf: false, notch: false, eq: false, vol: 1 }, o);
function run(Rx, params, x) {
  const p = new Rx(); p.port.onmessage({ data: { t: "set", p: params } });
  const y = new Float32Array(x.length), inp = [[new Float32Array(128)]], out = [[new Float32Array(128)]];
  for (let i = 0; i + 128 <= x.length; i += 128) { inp[0][0].set(x.subarray(i, i + 128)); p.process(inp, out); y.set(out[0][0], i); }
  for (let i = 0; i < y.length; i++) assert.ok(Number.isFinite(y[i]), "próbka nie jest liczbą: " + i);
  return y;
}
const sine = (amp, n = SR) => Float32Array.from({ length: n }, (_, i) => amp * Math.sin(2 * Math.PI * 1000 * i / SR));
const rms = (y, a = 4800) => { let e = 0; for (let i = a; i < y.length; i++) e += y[i] * y[i]; return Math.sqrt(e / (y.length - a)); };
const db = (a, b) => 20 * Math.log10(a / b);
(async () => {
  const Rx = await loadRx();
  const quiet = sine(0.05), loud = sine(0.9);
  // 0 dB: parametr boost = 1 albo brak parametru – ten sam dźwięk co dotąd, bit w bit
  const y0 = run(Rx, base({}), quiet), y1 = run(Rx, base({ boost: 1 }), quiet);
  assert.deepStrictEqual(Array.from(y1), Array.from(y0), "boost=1 musi dawać tor bit w bit");
  const lo = run(Rx, base({}), loud), lo1 = run(Rx, base({ boost: 1 }), loud);
  assert.deepStrictEqual(Array.from(lo1), Array.from(lo), "boost=1 (głośny sygnał) bit w bit");
  // +6 dB na cichym: ×2 (poniżej kolana ogranicznika)
  const g6 = db(rms(run(Rx, base({ boost: Math.pow(10, 6 / 20) }), quiet)), rms(y0));
  assert.ok(Math.abs(g6 - 6) < 0.05, "+6 dB dało " + g6.toFixed(3) + " dB");
  // +12 dB na cichym (0,05 → ok. 0,2): nadal liniowo
  const g12 = db(rms(run(Rx, base({ boost: Math.pow(10, 12 / 20) }), quiet)), rms(y0));
  assert.ok(Math.abs(g12 - 12) < 0.1, "+12 dB dało " + g12.toFixed(3) + " dB");
  // +12 dB na głośnym: szczyt ≤ 1,0, sygnał nie jest ucięty na płasko (miękkie ograniczenie), poziom rośnie
  const yl = run(Rx, base({ boost: Math.pow(10, 12 / 20) }), loud);
  let pk = 0;
  for (const v of yl) pk = Math.max(pk, Math.abs(v));
  assert.ok(pk <= 1.0 + 1e-6, "szczyt przekracza 1,0: " + pk);
  assert.ok(pk > 0.95, "ogranicznik zbyt miękki: " + pk);
  assert.ok(rms(yl) > rms(lo), "podbicie nie zwiększyło poziomu");
  // cisza zostaje ciszą, wyciszenie (mute) też
  assert.strictEqual(rms(run(Rx, base({ boost: 3.98, mute: true }), loud)), 0, "mute z podbiciem");
  console.log("boost_test OK: 0 dB bit w bit; +6 dB " + g6.toFixed(2) + " dB; +12 dB " + g12.toFixed(2) + " dB; szczyt przy +12 dB na głośnym " + pk.toFixed(3));
})().catch((e) => { console.error("FAIL:", e.message); process.exit(1); });
