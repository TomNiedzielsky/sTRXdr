// SPDX-License-Identifier: GPL-3.0-only
// 2.2.4: pomiar bramki VAD (web/dsp-worklet.js, procesor s710-rx) na prawdziwym RNNoise w Node.
// Sygnał: mowa syntetyczna (flite, vad-speech-8k.s16, 3 zdania) + szum, przerwy 1,5 s. Mierzy RMS przerw [dBFS] dla
// bramki 0/50/100 %, mieszania NR AI 85/100 %, AGC wł., oraz kontrole: bramka 0 = dźwięk jak dotąd (bit w bit względem OLD_REF),
// początek mowy nie jest ucinany, podtrzymanie wydłuża ogon, AGC nie podbija przerw.
// Uruchomienie: node testdata/vad_test.js            (testy z progami)
//               OLD_REF=52eb12b node testdata/vad_test.js --report   (tabela przed/po; stare worklet z git)
const fs = require("fs"), os = require("os"), path = require("path"), cp = require("child_process"), assert = require("assert");
const root = path.join(__dirname, "..");
const SR = 48000;

async function loadRx(code, tag) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "vad-" + tag + "-"));
  fs.copyFileSync(path.join(root, "web/rnnoise-sync.js"), path.join(dir, "rnnoise-sync.mjs"));
  fs.copyFileSync(path.join(root, "web/vadauto.js"), path.join(dir, "vadauto.mjs")); // 3.1.0: bramka VAD AUTO
  fs.writeFileSync(path.join(dir, "w.mjs"), code.replace('"./rnnoise-sync.js"', '"./rnnoise-sync.mjs"').replace('"./vadauto.js"', '"./vadauto.mjs"'));
  const reg = {};
  globalThis.AudioWorkletProcessor = class { constructor() { this.port = { postMessage() {}, onmessage: null }; } };
  globalThis.sampleRate = SR;
  globalThis.registerProcessor = (n, c) => { reg[n] = c; };
  await import("file://" + path.join(dir, "w.mjs"));
  return reg["s710-rx"];
}

function rng(seed) { let s = seed >>> 0; return () => ((s = (Math.imul(s, 1664525) + 1013904223) >>> 0) / 4294967296); }
function gauss(r) { return Math.sqrt(-2 * Math.log(r() + 1e-12)) * Math.cos(2 * Math.PI * r()); }

// sygnał testowy: [przerwa 2 s][z1][1,5][z2][1,5][z3][1,5] + szum; zwraca {x, segs:[{a,b}] w próbkach 48 kHz}
function makeSignal(speechRms = 0.1, noiseRms = 0.02) {
  const raw = fs.readFileSync(path.join(__dirname, "vad-speech-8k.s16")), meta = JSON.parse(fs.readFileSync(path.join(__dirname, "vad-speech-8k.json"), "utf8"));
  const s8 = new Int16Array(raw.buffer, raw.byteOffset, raw.length / 2);
  let e = 0; for (const v of s8) e += (v / 32768) ** 2; const k = speechRms / Math.sqrt(e / s8.length) / 32768;
  const up = new Float32Array(s8.length * 6);
  for (let i = 0; i < up.length; i++) { const j = Math.floor(i / 6), f = (i % 6) / 6, a = s8[j], b = s8[Math.min(j + 1, s8.length - 1)]; up[i] = (a + (b - a) * f) * k; }
  const segs = []; let pos = 2 * SR, off = 0; const total = [];
  for (const n of meta.segments) { segs.push({ a: pos, b: pos + n * 6 }); total.push([off, n * 6, pos]); pos += n * 6 + 1.5 * SR; off += n * 6; }
  const x = new Float32Array(pos), r = rng(12345);
  for (let i = 0; i < x.length; i++) x[i] = gauss(r) * noiseRms;
  for (const [o, n, p] of total) for (let i = 0; i < n; i++) x[p + i] += up[o + i];
  return { x, segs };
}

function run(Rx, params, x) {
  const p = new Rx(); p.port.onmessage({ data: { t: "set", p: params } });
  const y = new Float32Array(x.length), inp = [[new Float32Array(128)]], out = [[new Float32Array(128)]];
  for (let i = 0; i + 128 <= x.length; i += 128) { inp[0][0].set(x.subarray(i, i + 128)); p.process(inp, out); y.set(out[0][0], i); }
  for (let i = 0; i < y.length; i++) assert.ok(Number.isFinite(y[i]), "próbka nie jest liczbą: " + i);
  return y;
}
const rmsDb = (y, a, b) => { let e = 0; for (let i = a; i < b; i++) e += y[i] * y[i]; return 10 * Math.log10(e / (b - a) + 1e-12); };
const S = (t) => Math.round(t * SR);
// przerwy: od 0,7 s po końcu mowy do 0,2 s przed następną (wyłącznie ustalony stan bramki)
function gapDb(y, segs, total) {
  const g = []; for (let i = 0; i < segs.length; i++) { const a = segs[i].b + S(0.7), b = (i + 1 < segs.length ? segs[i + 1].a : total) - S(0.2); g.push(rmsDb(y, a, b)); }
  return g.reduce((s, v) => s + v, 0) / g.length;
}
const speechDb = (y, segs) => segs.reduce((s, q) => s + rmsDb(y, q.a + S(0.3), q.b - S(0.3)), 0) / segs.length;

const y0g = (Rx, x) => run(Rx, base({ rnnMix: 0.85, rnnVad: 0 }), x);
const base = (o) => Object.assign({ rnn: true, rnnMix: 0.85, rnnPasses: 1, rnnVad: 0, rnnHang: 300, bp: true, lo: 200, hi: 2900, agc: true, agcSpeed: "med", agcTarget: -20, agcMax: 24, vol: 0.8, snr: false }, o);

(async () => {
  const code = fs.readFileSync(path.join(root, "web/dsp-worklet.js"), "utf8");
  const Rx = await loadRx(code, "new");
  const report = process.argv.includes("--report"), ref = process.env.OLD_REF;
  let RxOld = null;
  if (ref) { try { RxOld = await loadRx(cp.execSync("git show " + ref + ":web/dsp-worklet.js", { cwd: root, encoding: "utf8" }), "old"); } catch (e) { console.log("brak OLD_REF:", e.message); } }
  for (const noise of [0.02, 0.05]) {
  console.log('--- szum ' + (20 * Math.log10(noise)).toFixed(0) + ' dBFS (mowa −20 dBFS) ---');
  const { x, segs } = makeSignal(0.1, noise);
  assert.ok(x.every(Number.isFinite), "sygnał wejściowy ma NaN");
  const T = x.length, res = {};
  const cases = [];
  for (const mix of [0.85, 1]) for (const g of [0, 0.5, 1]) for (const agc of [true, false]) cases.push({ mix, g, agc });
  const lines = ["mix%  bramka%  AGC  | przerwy NOWE dBFS | przerwy STARE dBFS | mowa NOWA | mowa STARA"];
  for (const c of cases) {
    const prm = base({ rnnMix: c.mix, rnnVad: c.g, agc: c.agc });
    const yn = run(Rx, prm, x), yo = RxOld ? run(RxOld, prm, x) : null;
    res[JSON.stringify(c)] = { n: gapDb(yn, segs, T), o: yo && gapDb(yo, segs, T), sn: speechDb(yn, segs), so: yo && speechDb(yo, segs), yn, yo };
    const r = res[JSON.stringify(c)];
    lines.push([c.mix * 100, c.g * 100, c.agc ? "wł." : "wył.", "| " + r.n.toFixed(1), "| " + (r.o == null ? "-" : r.o.toFixed(1)), "| " + r.sn.toFixed(1), "| " + (r.so == null ? "-" : r.so.toFixed(1))].join("\t"));
  }
  if (report) console.log(lines.join("\n"));
  const R = (mix, g, agc) => res[JSON.stringify({ mix, g, agc })];
  // 1) bramka 0 = jak dotąd (bit w bit względem starego worklet, jeśli podano OLD_REF)
  if (RxOld) for (const mix of [0.85, 1]) for (const agc of [true, false]) {
    const r = R(mix, 0, agc); let d = 0; for (let i = 0; i < r.yn.length; i++) if (r.yn[i] !== r.yo[i]) d++;
    if (report) console.log("bramka 0, mix", mix, "AGC", agc, ": różnych próbek =", d);
    assert.strictEqual(d, 0, "bramka 0 musi dawać identyczny dźwięk");
  }
  // 2) bramka wyraźnie ścisza przerwy, przy obu mieszaniach i z AGC; stopniowo wg suwaka
  for (const mix of [0.85, 1]) {
    const a0 = R(mix, 0, true).n, a50 = R(mix, 0.5, true).n, a100 = R(mix, 1, true).n;
    assert.ok(a50 <= a0 - 10 || a50 <= -100, "mix " + mix + ": bramka 50% ścisza przerwy < 10 dB (" + (a0 - a50).toFixed(1) + ")");
    assert.ok(a100 <= Math.max(a50, -100) - 6 || a100 <= -100, "mix " + mix + ": bramka 100% nie cichsza od 50% o 6 dB");
    assert.ok(R(mix, 0.5, true).n <= R(mix, 0.5, false).n + 6, "AGC podbija przerwy przy bramce (" + (R(mix, 0.5, true).n - R(mix, 0.5, false).n).toFixed(1) + " dB)");
    assert.ok(Math.abs(R(mix, 0.5, false).sn - R(mix, 0, false).sn) < 2, "mowa nie może cichnąć (AGC wył.)");
    assert.ok(Math.abs(R(mix, 1, true).sn - R(mix, 0, true).sn) < 3, "mowa nie może cichnąć (AGC wł.)");
  }
  // 3) bramka 100% działa też przy mieszaniu 85% (część dry idzie przez bramkę): przerwy ≥ 30 dB ciszej niż bez bramki
  assert.ok(R(0.85, 1, true).n <= R(0.85, 0, true).n - 30, "bramka nie obejmuje części dry");
  // 4) początek mowy nie ucięty (AGC wył., mix 100%): energia pierwszych 150 ms mowy, z wyrównaniem opóźnienia 30 ms
  const y0 = R(1, 0, false).yn, y1 = R(1, 0.5, false).yn, y2 = R(1, 1, false).yn;
  for (const q of segs) {
    const ref0 = rmsDb(y0, q.a, q.a + S(0.15));
    for (const [nm, y] of [["50%", y1], ["100%", y2]]) {
      const d = rmsDb(y, q.a + S(0.03), q.a + S(0.18)) - ref0;
      if (report) console.log("początek zdania (" + nm + "): " + d.toFixed(1) + " dB względem bramki 0");
      assert.ok(d > -3, "początek mowy ucięty o " + d.toFixed(1) + " dB (" + nm + ")");
    }
  }
  // 4b) 2.2.5: suwak Wyprzedzenie VAD 0–30 ms (rnnLA), bramka 70 %, AGC wył., mix 100 %. Pierwsze 40 ms mowy (po wyrównaniu
  // opóźnienia wyprzedzenia) względem bramki 0: przy 30 ms początek nie jest ucięty, przy 0 ms dopuszczalne lekkie ucięcie.
  if (noise === 0.02) {
    const on = (y, la) => segs.reduce((s, q) => s + rmsDb(y, q.a + S(la / 1000), q.a + S(la / 1000 + 0.04)) - rmsDb(y0, q.a, q.a + S(0.04)), 0) / segs.length;
    const res = {};
    for (const la of [0, 30]) res[la] = on(run(Rx, base({ rnnMix: 1, rnnVad: 0.7, agc: false, rnnLA: la }), x), la);
    const def = on(run(Rx, base({ rnnMix: 1, rnnVad: 0.7, agc: false }), x), 30);
    console.log("wyprzedzenie 0 ms: pierwsze 40 ms mowy " + res[0].toFixed(1) + " dB; 30 ms: " + res[30].toFixed(1) + " dB; domyślnie (brak rnnLA): " + def.toFixed(1) + " dB względem bramki 0");
    assert.ok(res[30] > -3, "wyprzedzenie 30 ms: początek mowy ucięty o " + res[30].toFixed(1) + " dB");
    assert.ok(Math.abs(def - res[30]) < 0.1, "domyślne wyprzedzenie ≠ 30 ms");
    assert.ok(res[0] <= res[30] + 0.5, "wyprzedzenie 0 ms nie powinno być lepsze od 30 ms");
    // bramka 0: wyprzedzenie nie zmienia dźwięku
    const g0 = run(Rx, base({ rnnMix: 0.85, rnnVad: 0, rnnLA: 0 }), x), g0r = y0g(Rx, x); let dd = 0; for (let i = 0; i < g0.length; i++) if (g0[i] !== g0r[i]) dd++;
    assert.strictEqual(dd, 0, 'bramka 0 z wyprzedzeniem 0 musi być jak bez wyprzedzenia');
    assert.strictEqual(dd, 0, 'bramka 0');
  }
  // 5) podtrzymanie: 0 vs 600 ms – ogon (0,15–0,45 s po końcu mowy) głośniejszy przy dłuższym podtrzymaniu
  const h0 = run(Rx, base({ rnnMix: 1, rnnVad: 0.7, rnnHang: 0, agc: false }), x), h6 = run(Rx, base({ rnnMix: 1, rnnVad: 0.7, rnnHang: 600, agc: false }), x);
  const tail = (y) => segs.reduce((s, q) => s + rmsDb(y, q.b + S(0.15), q.b + S(0.45)), 0) / segs.length;
  if (report) console.log("ogon po zdaniu, bramka 70%: podtrzymanie 0 ms " + tail(h0).toFixed(1) + " dBFS, 600 ms " + tail(h6).toFixed(1) + " dBFS");
  assert.ok(tail(h6) > tail(h0) + 3, "podtrzymanie 600 ms nie wydłuża ogona");
  // 6) AGC nie podbija przerw: wzmocnienie AGC w przerwie przy bramce nie rośnie ponad to z mowy
  // 7) 3.1.0: bramka AUTO – sama dobiera najmniejsze ustawienie: przerwy wyraźnie ciszej, nie głębiej niż suwak 100 %,
  // mowa nie cichnie, początek zdań nie ucięty (AGC wył., mix 100 %)
  for (const mix of [0.85, 1]) {
    const ya = run(Rx, base({ rnnMix: mix, rnnVadAuto: true }), x), g = gapDb(ya, segs, T), d = speechDb(ya, segs) - R(mix, 0, true).sn;
    console.log("AUTO mix " + mix * 100 + "%: przerwy " + g.toFixed(1) + " dBFS (bramka 0: " + R(mix, 0, true).n.toFixed(1) + ", 100%: " + R(mix, 1, true).n.toFixed(1) + "), mowa " + d.toFixed(1) + " dB");
    assert.ok(g <= R(mix, 0, true).n - 10, "AUTO: przerwy nie ściszone o 10 dB (" + (R(mix, 0, true).n - g).toFixed(1) + ")");
    assert.ok(g >= R(mix, 1, true).n - 3, "AUTO: głębiej niż bramka 100 %");
    assert.ok(Math.abs(d) < 3, "AUTO: mowa zmieniona o " + d.toFixed(1) + " dB");
  }
  const ya0 = run(Rx, base({ rnnMix: 1, rnnVadAuto: true, agc: false }), x);
  for (const q of segs.slice(1)) { // pierwsze zdanie: AUTO dopiero się uczy (2 s szumu)
    const d = rmsDb(ya0, q.a + S(0.03), q.a + S(0.18)) - rmsDb(y0, q.a, q.a + S(0.15));
    assert.ok(d > -3, "AUTO: początek mowy ucięty o " + d.toFixed(1) + " dB");
  }
  }
  // 10) suwak „Czułość mowy” (Tomek 28.12.2026): 50 % = dźwięk bit w bit jak bez suwaka; w prawo bramka uznaje za mowę więcej ramek, w lewo mniej
  {
    const { vadSens } = await import(path.join(root, "web/vadauto.js"));
    for (const t of [0.35, 0.6, 0.85]) { assert.strictEqual(vadSens(t, 0.5), t); assert.strictEqual(vadSens(t), t); let o = 1; for (let s = 0; s <= 1.001; s += 0.05) { const v = vadSens(t, s); assert.ok(v < o && v > 0.05, "czułość: próg ma stale spadać"); o = v; } }
    const { x } = makeSignal(0.1, 0.14), cnt = {}, ys = {};
    for (const auto of [true, false]) { for (const s of [undefined, 0, 0.5, 1]) { const p = new Rx(); let n = 0; const g = p.gateTarget.bind(p); p.gateTarget = (v) => { g(v); if (p.gSp) n++; };
      p.port.onmessage({ data: { t: "set", p: base({ rnnVadAuto: auto, rnnVad: 0.5, rnnSens: s }) } }); const inp = [[new Float32Array(128)]], out = [[new Float32Array(128)]], y = new Float32Array(x.length);
      for (let i = 0; i + 128 <= x.length; i += 128) { inp[0][0].set(x.subarray(i, i + 128)); p.process(inp, out); y.set(out[0][0], i); } cnt[s] = n; ys[s] = y; }
      console.log("czułość mowy (" + (auto ? "AUTO" : "ręcznie") + "): ramek uznanych za mowę 0 % " + cnt[0] + ", 50 % " + cnt[0.5] + ", 100 % " + cnt[1]);
      assert.ok(ys[0.5].every((v, i) => v === ys[undefined][i]), "czułość 50 % musi dawać identyczny dźwięk jak dotąd");
      assert.ok(cnt[0] < cnt[0.5] && cnt[0.5] < cnt[1], "czułość nie zmienia rozpoznawania mowy"); }
  }
  // 9) napis przy suwaku (pytanie Tomka 28.12.2026: „AUTO −12 dB” stało także w czasie mowy): w mowie bramka zgłasza „otwarta” (gs), w przerwie nie
  {
    const { x, segs } = makeSignal(0.1, 0.05), p = new Rx(), inp = [[new Float32Array(128)]], out = [[new Float32Array(128)]], ms = [];
    p.port.onmessage({ data: { t: "set", p: base({ rnnVadAuto: true }) } }); let now = 0; p.port.postMessage = (m) => { if (m.t === "m") ms.push([now, m]); };
    for (let i = 0; i + 128 <= x.length; i += 128) { now = i; inp[0][0].set(x.subarray(i, i + 128)); p.process(inp, out); }
    const talk = ms.filter(([t]) => segs.some((q) => t > q.a + S(0.3) && t < q.b - S(0.3))), gap = ms.filter(([t]) => segs.some((q, k) => t > q.b + S(0.7) && t < (segs[k + 1] ? segs[k + 1].a : x.length)));
    assert.ok(talk.length > 10 && talk.every(([, m]) => m.gs === true), "napis: w czasie mowy bramka ma być zgłoszona jako otwarta");
    assert.ok(gap.length > 10 && gap.every(([, m]) => m.gs === false && m.ga > 0), "napis: w przerwie bramka ma być zgłoszona jako wyciszająca");
    const src = fs.readFileSync(path.join(root, "web/panel.js"), "utf8").match(/function vadAutoTxt[^\n]*/)[0], txt = new Function("lx", src + ";return vadAutoTxt")(() => "mowa");
    assert.deepStrictEqual([txt(12, true), txt(12, false), txt(null, false), txt(0, false)], ["mowa 0 dB", "AUTO −12 dB", "AUTO …", "AUTO 0 dB"], "napis przy suwaku");
  }
  // 8) zgłoszenie Tomka 18.12.2026: „AUTO walczy cały czas” – w czasie mowy (głośne słowa + ciche sylaby) AUTO nie uczy się
  // szumu: próg i poziom szumu stoją, głębokość nie rośnie; uczy się dopiero w przerwie
  {
    const { vadAutoNew, vadAutoStep } = await import(path.join(root, "web/vadauto.js"));
    const a = vadAutoNew(), r = rng(7);
    for (let i = 0; i < 1500; i++) vadAutoStep(a, 0.05 + 0.1 * r(), -70 + 3 * r()); // 15 s szumu
    const thr0 = a.thr, en0 = a.en, d0 = a.depth;
    for (let i = 0; i < 2000; i++) { const loud = (i % 20) < 12; vadAutoStep(a, loud ? 0.95 : 0.2 + 0.2 * r(), loud ? -25 : -45); } // 20 s mowy
    assert.ok(a.thr <= thr0 + 0.02, "AUTO: próg urósł w czasie mowy " + thr0.toFixed(2) + " → " + a.thr.toFixed(2));
    assert.ok(a.en <= en0 + 1, "AUTO: poziom szumu urósł od mowy " + en0.toFixed(1) + " → " + a.en.toFixed(1));
    assert.ok(a.depth <= d0 + 1, "AUTO: głębokość urosła w czasie mowy " + d0.toFixed(1) + " → " + a.depth.toFixed(1));
    for (let i = 0; i < 1500; i++) vadAutoStep(a, 0.05 + 0.1 * r(), -60); // przerwa: głośniejszy szum – nauka działa
    assert.ok(a.en > en0 + 5, "AUTO: nie uczy się szumu w przerwie");
    const { vadAutoDepth } = await import(path.join(root, "web/vadauto.js")); // poziomy 10/15/20/30/40 dB (decyzja Tomka)
    const q = { depth: 35 };
    assert.deepStrictEqual([1, 2, 3, 4, 5].map((lv) => vadAutoDepth(q, lv)), [10, 15, 20, 30, 35], "AUTO: poziomy nie ograniczają głębokości");
    assert.strictEqual(vadAutoDepth({ depth: 5 }, 1), 5, "AUTO: poziom nie może pogłębiać");
    assert.strictEqual(vadAutoDepth(q, undefined), 20, "AUTO: brak poziomu = 20 dB"); assert.strictEqual(vadAutoDepth({ depth: 40 }, 4), 30, "AUTO: poziom 30 dB"); assert.strictEqual(vadAutoDepth({ depth: 50 }, 9), 40, "AUTO: maksimum 40 dB");
  }
  console.log("vad_test OK");
})().catch((e) => { console.error(e); process.exit(1); });
