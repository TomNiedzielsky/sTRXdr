// SPDX-License-Identifier: GPL-3.0-only
// Czarna skrzynka (web/blackbox.js, web/dsp-worklet.js): zaznaczenie na pasku, opis z datą UTC, decyzja „stop/pętla”
// (koniec, PTT, brak odbioru), kształt dźwięku jak w blackbox.go, WAV w obie strony, wyciszenie odbioru na żywo (bbMute).
// Uruchomienie: node testdata/blackbox_test.js
const fs = require("fs"), os = require("os"), path = require("path"), assert = require("assert");
const root = path.join(__dirname, "..");
const { bbSel, bbF2S, bbS2F, bbDescAuto, bbStep, bbEnv, bbWav, bbPcm } = require("../web/blackbox.js");

// zaznaczenie: kolejność przeciągania bez znaczenia; pasek zawsze 60 s, krótsza migawka dosunięta do prawej
assert.deepStrictEqual(bbSel(0.75, 0.25, 60), { a: 15, b: 45 });
assert.deepStrictEqual(bbSel(0.25, 1, 30), { a: 0, b: 30 }, "20 s po starcie: lewa część paska pusta");
assert.strictEqual(bbF2S(0.75, 30), 15);
assert.strictEqual(bbS2F(15, 30), 0.75);
// opis: data i godzina UTC, częstotliwość i emisja
const d = new Date(Date.UTC(2026, 11, 18, 19, 42, 5));
assert.strictEqual(bbDescAuto(d, 14205000, "USB"), "2026-12-18 19:42:05 UTC · 14.205 MHz USB");
assert.strictEqual(bbDescAuto(d, 0, ""), "2026-12-18 19:42:05 UTC", "bez radia: sama data");
// krok odtwarzania
const S = o => Object.assign({ ptt: false, rxOn: true, ended: false, pos: 1, b: 10, loop: false }, o);
assert.strictEqual(bbStep(S({})), "", "gra dalej");
assert.strictEqual(bbStep(S({ pos: 10 })), "stop", "koniec fragmentu → na żywo");
assert.strictEqual(bbStep(S({ ended: true })), "stop", "koniec pliku → na żywo");
assert.strictEqual(bbStep(S({ pos: 10, loop: true })), "loop", "pętla");
assert.strictEqual(bbStep(S({ ptt: true, loop: true })), "stop", "PTT zawsze kończy (także pętlę)");
assert.strictEqual(bbStep(S({ rxOn: false })), "stop", "wyłączony odbiór audio kończy");
// kształt dźwięku = blackbox.go (TestBBEnvelope)
let pcm = new Int16Array(16000).fill(32767);
assert.deepStrictEqual(Array.from(bbEnv(pcm, 32000, 4)), [0, 0, 255, 255]);
const v = bbEnv(new Int16Array(16000).fill(1036), 16000, 1)[0];
assert.ok(v >= 125 && v <= 130, "−30 dBFS → " + v);
// WAV w obie strony
pcm = Int16Array.from({ length: 1600 }, (_, i) => Math.round(8000 * Math.sin(i / 7)));
const w = bbWav(pcm);
assert.strictEqual(String.fromCharCode(...w.slice(0, 4)), "RIFF");
assert.strictEqual(new DataView(w.buffer).getUint32(24, true), 16000);
assert.deepStrictEqual(Array.from(bbPcm(w.buffer)), Array.from(pcm));
assert.strictEqual(bbPcm(new ArrayBuffer(10)).length, 0, "krótki plik");

// wyciszenie odbioru na żywo w torze DSP
(async () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "bb-"));
  fs.copyFileSync(path.join(root, "web/rnnoise-sync.js"), path.join(dir, "rnnoise-sync.mjs"));
  fs.copyFileSync(path.join(root, "web/vadauto.js"), path.join(dir, "vadauto.mjs"));
  fs.writeFileSync(path.join(dir, "w.mjs"), fs.readFileSync(path.join(root, "web/dsp-worklet.js"), "utf8").replace('"./rnnoise-sync.js"', '"./rnnoise-sync.mjs"').replace('"./vadauto.js"', '"./vadauto.mjs"'));
  const reg = {};
  globalThis.AudioWorkletProcessor = class { constructor() { this.port = { postMessage() {}, onmessage: null }; } };
  globalThis.sampleRate = 48000;
  globalThis.registerProcessor = (n, c) => { reg[n] = c; };
  await import("file://" + path.join(dir, "w.mjs"));
  const Rx = reg["s710-rx"];
  const base = o => Object.assign({ rnn: false, bp: false, agc: false, nb: false, snr: false, anf: false, notch: false, eq: false, vol: 1, send16: true }, o);
  // sent = próbki 16 kHz wysłane do serwera (czarna skrzynka nagrywa dalej także w czasie odsłuchu)
  function run(params, x) {
    const p = new Rx(); let sent = 0; p.port.postMessage = m => { if (m.t === "pcm") sent += m.d.length; };
    p.port.onmessage({ data: { t: "set", p: params } });
    const y = new Float32Array(x.length), inp = [[new Float32Array(128)]], out = [[new Float32Array(128)]];
    for (let i = 0; i + 128 <= x.length; i += 128) { inp[0][0].set(x.subarray(i, i + 128)); p.process(inp, out); y.set(out[0][0], i); }
    return { y, sent };
  }
  const x = Float32Array.from({ length: 48000 }, (_, i) => 0.3 * Math.sin(2 * Math.PI * 1000 * i / 48000));
  const a = run(base({}), x), b = run(base({ bbMute: false }), x), m = run(base({ bbMute: true }), x);
  assert.deepStrictEqual(Array.from(b.y), Array.from(a.y), "bbMute wył. = tor bit w bit jak dotąd");
  let pk = 0; for (let i = 4800; i < m.y.length; i++) pk = Math.max(pk, Math.abs(m.y[i]));
  assert.ok(pk < 0.001, "bbMute: odbiór na żywo wyciszony po 100 ms, szczyt " + pk);
  assert.ok(m.sent > 15000 && m.sent === a.sent, "bbMute: nagrywanie 16 kHz trwa dalej (" + m.sent + ")");
  console.log("blackbox OK");
})().catch(e => { console.error("FAIL", e.message); process.exit(1); });
