// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr — procesory audio (AudioWorklet, 48 kHz):
//  • s710-rx   : odbiór z FT-710: NB → pasmowy → RNNoise (sieć neuronowa) → spektralny NR → auto-notch LMS
//                → notch ręczny → korektor 10 pasm → AGC → głośność; mierniki, widmo audio, 16 kHz dla telefonu.
//  • s710-play : odtwarzacz strumienia 8/16 kHz z buforem (mikrofon telefonu na komputerze, odbiór w telefonie).
//  • s710-cap  : przechwytywanie mikrofonu do 16 kHz (telefon / nagrywanie keyera).
// RNNoise: Xiph/Mozilla (BSD-3), kompilacja WASM @jitsi/rnnoise-wasm 0.2.1 (Apache-2.0) – plik rnnoise-sync.js.
import createRNN from "./rnnoise-sync.js";
import { vadAutoNew, vadAutoStep, vadAutoDepth, vadSens } from "./vadauto.js"; // 3.1.0: bramka VAD AUTO

const SR = 48000;
const GATE_LA_MAX = Math.round(0.03 * SR); // 2.2.4: wyprzedzenie bramki VAD do 30 ms (VAD RNNoise reaguje z opóźnieniem 10–30 ms)

// ---------- biquad (RBJ Audio EQ Cookbook) ----------
class Biquad {
  constructor() { this.b0 = 1; this.b1 = 0; this.b2 = 0; this.a1 = 0; this.a2 = 0; this.z1 = 0; this.z2 = 0; }
  set(type, f, q, gainDb = 0) {
    f = Math.max(10, Math.min(SR * 0.45, f));
    const w = 2 * Math.PI * f / SR, c = Math.cos(w), s = Math.sin(w), al = s / (2 * q), A = Math.pow(10, gainDb / 40);
    let b0, b1, b2, a0, a1, a2;
    switch (type) {
      case "lp": b0 = (1 - c) / 2; b1 = 1 - c; b2 = b0; a0 = 1 + al; a1 = -2 * c; a2 = 1 - al; break;
      case "hp": b0 = (1 + c) / 2; b1 = -(1 + c); b2 = b0; a0 = 1 + al; a1 = -2 * c; a2 = 1 - al; break;
      case "notch": b0 = 1; b1 = -2 * c; b2 = 1; a0 = 1 + al; a1 = -2 * c; a2 = 1 - al; break;
      case "peak": b0 = 1 + al * A; b1 = -2 * c; b2 = 1 - al * A; a0 = 1 + al / A; a1 = -2 * c; a2 = 1 - al / A; break;
      default: b0 = 1; b1 = 0; b2 = 0; a0 = 1; a1 = 0; a2 = 0;
    }
    this.b0 = b0 / a0; this.b1 = b1 / a0; this.b2 = b2 / a0; this.a1 = a1 / a0; this.a2 = a2 / a0;
  }
  run(x) { // transponowana postać II
    const y = this.b0 * x + this.z1;
    this.z1 = this.b1 * x - this.a1 * y + this.z2;
    this.z2 = this.b2 * x - this.a2 * y;
    return y;
  }
}
// Butterworth 8. rzędu = 4 sekcje (stromo: ~48 dB/oktawę)
const BW8Q = [0.5098, 0.6013, 0.9000, 2.5629];

// ---------- FFT radix-2 (w miejscu) ----------
function makeFFT(n) {
  const rev = new Uint32Array(n), cos = new Float32Array(n / 2), sin = new Float32Array(n / 2);
  const bits = Math.log2(n);
  for (let i = 0; i < n; i++) { let r = 0; for (let b = 0; b < bits; b++) r |= ((i >> b) & 1) << (bits - 1 - b); rev[i] = r; }
  for (let i = 0; i < n / 2; i++) { cos[i] = Math.cos(2 * Math.PI * i / n); sin[i] = Math.sin(2 * Math.PI * i / n); }
  return function fft(re, im, inv) {
    for (let i = 0; i < n; i++) { const j = rev[i]; if (j > i) { let t = re[i]; re[i] = re[j]; re[j] = t; t = im[i]; im[i] = im[j]; im[j] = t; } }
    for (let size = 2; size <= n; size <<= 1) {
      const half = size >> 1, step = n / size;
      for (let i = 0; i < n; i += size) {
        for (let j = 0, k = 0; j < half; j++, k += step) {
          const wr = cos[k], wi = inv ? sin[k] : -sin[k];
          const a = i + j, b = a + half;
          const tr = re[b] * wr - im[b] * wi, ti = re[b] * wi + im[b] * wr;
          re[b] = re[a] - tr; im[b] = im[a] - ti; re[a] += tr; im[a] += ti;
        }
      }
    }
    if (inv) for (let i = 0; i < n; i++) { re[i] /= n; im[i] /= n; }
  };
}

// ---------- spektralny NR (STFT 512, skok 128, okno sqrt-Hann, Wiener + decision-directed) ----------
class SpectralNR {
  constructor() {
    this.n = 512; this.hop = 128; this.fft = makeFFT(this.n);
    this.win = new Float32Array(this.n);
    for (let i = 0; i < this.n; i++) this.win[i] = Math.sqrt(0.5 - 0.5 * Math.cos(2 * Math.PI * i / this.n));
    this.inBuf = new Float32Array(this.n); this.outBuf = new Float32Array(this.n);
    this.re = new Float32Array(this.n); this.im = new Float32Array(this.n);
    const nb = this.n / 2 + 1;
    this.noise = new Float32Array(nb).fill(1e-6); this.psmooth = new Float32Array(nb); this.prevG = new Float32Array(nb).fill(1);
    this.prevS = new Float32Array(nb); this.frames = 0; this.strength = 0.6; this.mag = new Float32Array(nb);
  }
  // przetwarza dokładnie hop próbek (128 = kwant AudioWorklet)
  process(x, y) {
    const n = this.n, h = this.hop, ib = this.inBuf, ob = this.outBuf, re = this.re, im = this.im, nb = n / 2 + 1;
    ib.copyWithin(0, h); ib.set(x, n - h);
    for (let i = 0; i < n; i++) { re[i] = ib[i] * this.win[i]; im[i] = 0; }
    this.fft(re, im, false);
    this.frames++;
    const alpha = 0.98, floor = Math.pow(10, -(6 + 24 * this.strength) / 20), over = 1 + 2 * this.strength;
    for (let k = 0; k < nb; k++) {
      const p = re[k] * re[k] + im[k] * im[k];
      this.mag[k] = p;
      // śledzenie szumu: szybko w dół, powoli w górę (minimum statistics uproszczone)
      this.psmooth[k] = this.psmooth[k] * 0.8 + p * 0.2;
      const ps = this.psmooth[k];
      if (this.frames < 40) this.noise[k] = this.noise[k] * 0.9 + ps * 0.1;
      else if (ps < this.noise[k]) this.noise[k] = this.noise[k] * 0.7 + ps * 0.3;
      else this.noise[k] *= 1.0004; // ~0.6 dB/s w górę
      const nk = this.noise[k] * over + 1e-12;
      const post = p / nk;
      const prio = alpha * (this.prevS[k] / nk) + (1 - alpha) * Math.max(post - 1, 0);
      let g = prio / (1 + prio);
      g = Math.max(floor, g);
      g = 0.6 * g + 0.4 * this.prevG[k]; // wygładzenie (mniej „muzycznego” szumu)
      this.prevG[k] = g; this.prevS[k] = g * g * p;
      re[k] *= g; im[k] *= g;
      if (k > 0 && k < n / 2) { re[n - k] = re[k]; im[n - k] = -im[k]; }
    }
    this.fft(re, im, true);
    ob.copyWithin(0, h); ob.fill(0, n - h);
    for (let i = 0; i < n; i++) ob[i] += re[i] * this.win[i] * (2 / 3); // sqrt-Hann² przy 75% nakładce = 1.5
    for (let i = 0; i < h; i++) y[i] = ob[i];
  }
}

// ---------- NLMS auto-notch (usuwa tony stałe: nośne, „gwizdy”) ----------
class AutoNotch {
  constructor(taps = 48, delay = 24) {
    this.L = taps; this.D = delay; this.w = new Float32Array(taps); this.buf = new Float32Array(4096); this.i = 0; this.mu = 0.004;
  }
  run(x) {
    const b = this.buf, m = 4095, L = this.L; let y = 0, e2 = 1e-6;
    let p = (this.i - this.D) & m;
    for (let k = 0; k < L; k++) { const v = b[(p - k) & m]; y += this.w[k] * v; e2 += v * v; }
    const e = x - y; // błąd predykcji = sygnał bez składowych okresowych
    const g = this.mu * e / e2;
    for (let k = 0; k < L; k++) this.w[k] += g * b[(p - k) & m];
    b[this.i] = x; this.i = (this.i + 1) & m;
    return e;
  }
}

// ---------- NB audio (wygaszanie impulsów z wyprzedzeniem 2 ms) ----------
class Blanker {
  constructor() { this.D = 96; this.buf = new Float32Array(this.D); this.i = 0; this.avg = 1e-3; this.hold = 0; this.thr = 6; this.g = 1; }
  run(x) {
    const a = Math.abs(x);
    if (a > this.avg * this.thr && a > 0.01) this.hold = 144; // 3 ms
    else this.avg = this.avg * 0.9995 + a * 0.0005;
    const out = this.buf[this.i]; this.buf[this.i] = x; this.i = (this.i + 1) % this.D;
    const tg = this.hold > 0 ? 0 : 1; if (this.hold > 0) this.hold--;
    this.g += (tg - this.g) * 0.25;
    return out * this.g;
  }
}

// ---------- decymacja 48k -> 16k (FIR 47 współczynników, fc 7 kHz) ----------
function lpTaps(n, fc) {
  const t = new Float32Array(n); let s = 0;
  for (let i = 0; i < n; i++) { const m = i - (n - 1) / 2; const h = m === 0 ? 2 * fc : Math.sin(2 * Math.PI * fc * m) / (Math.PI * m);
    const w = 0.54 - 0.46 * Math.cos(2 * Math.PI * i / (n - 1)); t[i] = h * w; s += t[i]; }
  for (let i = 0; i < n; i++) t[i] /= s;
  return t;
}
const DEC3 = lpTaps(47, 7000 / SR);
class Dec3 {
  constructor() { this.h = new Float32Array(64); this.i = 0; this.ph = 0; }
  push(x, out) { // zwraca true, gdy powstała próbka wyjściowa
    this.h[this.i] = x; this.i = (this.i + 1) & 63;
    if (++this.ph < 3) return false; this.ph = 0;
    let acc = 0; for (let k = 0; k < 47; k++) acc += DEC3[k] * this.h[(this.i - 1 - k) & 63];
    out.v = acc; return true;
  }
}

// =====================================================================
// Miękki ogranicznik (kolano 0,85, szczyt 1,0): wspólny dla odtwarzacza telefonu (s710-play, głośność do 500%) i podbicia głośności na PC (s710-rx).
function softLim(v) {
  if (v > 0.85) return 0.85 + Math.tanh((v - 0.85) / 0.15) * 0.15;
  if (v < -0.85) return -0.85 + Math.tanh((v + 0.85) / 0.15) * 0.15;
  return v;
}

class RxProcessor extends AudioWorkletProcessor {
  constructor() {
    super();
    this.p = { inGain: 1, nb: false, nbThr: 6, bp: true, lo: 200, hi: 2900, rnn: true, rnnMix: 1, rnnPasses: 1, rnnVad: 0,
      snr: false, snrStr: 0.6, anf: false, notch: false, notchF: 1000, notchQ: 8, eq: false, eqG: [0, 0, 0, 0, 0, 0, 0, 0, 0, 0],
      agc: true, agcSpeed: "med", agcTarget: -20, agcMax: 30, vol: 0.8, boost: 1, mute: false, send16: false, txMute: false, swMute: false, bbMute: false, dsMix: 1, raw16: false,
      haas: false, haasMs: 12, xo: false, xoHz: 600, phInv: false }; // 2.2.0: dźwięk przestrzenny (mono → stereo), domyślnie wyłączony
    this.sdQ = new Float32Array(4096); this.sdW = 0; this.xoLp = 0; this.xoA = 0.07; this.sdN = 576;
    this.dryQ = new Float32Array(4096); this.dryW = 0;
    this.hp = BW8Q.map(() => new Biquad()); this.lp = BW8Q.map(() => new Biquad());
    this.notchF = new Biquad(); this.eqF = []; this.EQF = [100, 200, 400, 600, 800, 1000, 1500, 2000, 2500, 3000];
    for (let i = 0; i < 10; i++) this.eqF.push(new Biquad());
    this.nb = new Blanker(); this.anfL = new AutoNotch(); this.snr = new SpectralNR(); this.dec = new Dec3();
    this.agcEnv = 0; this.agcGain = 1;
    // 2.2.4: bramka VAD na całości toru (po mikserze), z wyprzedzeniem 30 ms; AGC stoi w miejscu, gdy bramka przymknięta
    this.gT = 1; this.gG = 1; this.gFloor = 1; this.gMid = 1; this.vadHold = 0; this.gSp = true; this.gQ = new Float32Array(4096); this.gW = 0; this.gWas = false; this.agcHoldN = 0; this.gD = GATE_LA_MAX; this.gLA = null;
    this.out16 = new Int16Array(320); this.n16 = 0; this.tmp = { v: 0 };
    this.va = vadAutoNew(); this.vadRaw = 0; this.vaE = 0; this.vaN = 0; this.mIn = 0; this.mOut = 0; this.mPk = 0; this.mN = 0; this.vad = 0; this.nrRed = 0; this.blk = 0;
    this.scope = new Float32Array(4096); this.scI = 0; this.fftS = makeFFT(2048); this.fftH = makeFFT(4096); this.hRe = new Float32Array(4096); this.hIm = new Float32Array(4096); this.sRe = new Float32Array(2048); this.sIm = new Float32Array(2048);
    this.buf128 = new Float32Array(128); this.snrOut = new Float32Array(128);
    this.rnnOk = false;
    try {
      this.rnnM = createRNN();
      this.rnnSt = [this.rnnM._rnnoise_create(), this.rnnM._rnnoise_create()];
      this.rnnPtr = this.rnnM._malloc(480 * 4);
      this.rnnIn = new Float32Array(480); this.rnnFill = 0; this.rnnOutQ = new Float32Array(960); this.rnnOutN = 0; this.rnnDry = new Float32Array(960); this.rnnDryN = 0;
      this.rnnOk = true;
    } catch (e) { this.port.postMessage({ t: "err", m: "RNNoise: " + e }); }
    this.updFilters();
    this.port.onmessage = (e) => { const m = e.data; if (m.t === "set") { Object.assign(this.p, m.p); this.updFilters(); } };
    this.port.postMessage({ t: "ready", rnn: this.rnnOk });
  }
  updFilters() {
    const p = this.p;
    BW8Q.forEach((q, i) => { this.hp[i].set("hp", p.lo, q); this.lp[i].set("lp", p.hi, q); });
    this.notchF.set("notch", p.notchF, p.notchQ);
    for (let i = 0; i < 10; i++) this.eqF[i].set("peak", this.EQF[i], 1.4, p.eqG[i] || 0);
    this.nb.thr = p.nbThr; this.snr.strength = p.snrStr;
    this.xoA = 1 - Math.exp(-2 * Math.PI * Math.max(100, Math.min(3000, +p.xoHz || 600)) / sampleRate);
    this.sdN = Math.max(1, Math.min(4000, Math.round((+p.haasMs || 12) * sampleRate / 1000)));
  }
  rnnFrame() { // 480 próbek -> RNNoise (skala int16), 1 albo 2 przejścia
    const M = this.rnnM, heap = M.HEAPF32, off = this.rnnPtr >> 2, x = this.rnnIn;
    let vad = 0;
    const passes = this.p.rnnPasses >= 2 ? 2 : 1;
    for (let i = 0; i < 480; i++) heap[off + i] = x[i] * 32768;
    for (let k = 0; k < passes; k++) vad = M._rnnoise_process_frame(this.rnnSt[k], this.rnnPtr, this.rnnPtr);
    this.vad = this.vad * 0.7 + vad * 0.3;
    this.vadRaw = vad;
    this.gateTarget(vad);
    const mix = this.p.rnnMix; // bramka VAD działa później, na całym sygnale (mix wet/dry nie zmienia jej siły)
    for (let i = 0; i < 480; i++) {
      this.rnnOutQ[this.rnnOutN + i] = heap[off + i] / 32768 * mix + this.rnnDry[i] * (1 - mix);
    }
    this.rnnOutN += 480;
    this.rnnDry.copyWithin(0, 480, this.rnnDryN); this.rnnDryN -= 480;
  }
  // 2.2.4: docelowe wzmocnienie bramki z VAD jednej ramki (10 ms). Suwak rnnVad 0–1 = próg (VAD 0,35…0,85) i głębokość
  // (0…−40 dB). Mowa (VAD ≥ próg) otwiera od razu i odnawia podtrzymanie rnnHang (ms); po nim bramka zamyka się do dna.
  gateTarget(vad) {
    const s = this.p.rnnVad, auto = !!this.p.rnnVadAuto; // 3.1.0: AUTO – próg i głębokość z vadauto.js zamiast suwaka
    if (!auto && !(s > 0)) { this.gT = 1; this.vadHold = 0; this.gSp = true; return; }
    this.gFloor = Math.pow(10, -(auto ? vadAutoDepth(this.va, this.p.rnnVadLv) : 40 * s) / 20); this.gMid = Math.min(0.99, (1 + this.gFloor) / 2); // AUTO 0 dB: dno = 1 – bez min() AGC stałaby zamrożona (suwak: dno ≤ 0,955, bez zmian)
    this.gSp = vad >= vadSens(auto ? this.va.thr : 0.35 + 0.5 * s, this.p.rnnSens); // czy w tej ramce jest mowa (AGC nie rośnie, gdy jej nie ma – także w podtrzymaniu)
    if (this.gSp) { this.vadHold = Math.round((this.p.rnnHang || 0) / 10); this.gT = 1; }
    else if (this.vadHold > 0) { this.vadHold--; this.gT = 1; }
    else this.gT = this.gFloor;
  }
  // 2.2.0: mono → stereo (słuchawki): crossover L/P (1. rząd, komplementarny – suma = oryginał), efekt Haasa (opóźnienie P), odwrócenie fazy P
  spatial(x, n, L, R) {
    const p = this.p, a = this.xoA, q = this.sdQ;
    for (let i = 0; i < n; i++) {
      const v = x[i]; let l = v, r = v;
      if (p.xo) { this.xoLp += a * (v - this.xoLp); const lo = this.xoLp, hi = v - lo; l = lo + 0.3 * hi; r = hi + 0.3 * lo; }
      if (p.haas) { q[this.sdW] = r; r = q[(this.sdW - this.sdN + 4096) & 4095]; this.sdW = (this.sdW + 1) & 4095; }
      L[i] = l; R[i] = p.phInv ? -r : r;
    }
  }
  process(inputs, outputs) {
    const p = this.p, out = outputs[0], o0 = out[0];
    if (!o0) return true;
    const n = o0.length, inp = inputs[0], ch0 = inp && inp[0], ch1 = inp && inp[1];
    const x = this.buf128;
    for (let i = 0; i < n; i++) {
      let v = ch0 ? (ch1 ? (ch0[i] + ch1[i]) * 0.5 : ch0[i]) : 0;
      v *= p.inGain;
      const a = Math.abs(v); if (a > this.mPk) this.mPk = a; this.mIn += v * v;
      this.dryQ[this.dryW] = v; this.dryW = (this.dryW + 1) & 4095;
      // FT8/CW: dekoder dostaje sygnał bez filtrów programu (NR AI zniekształca sygnały cyfrowe)
      if (p.send16 && p.raw16 && this.dec.push(v, this.tmp)) {
        this.out16[this.n16++] = Math.max(-32768, Math.min(32767, this.tmp.v * 32767));
        if (this.n16 === 320) { this.port.postMessage({ t: "pcm", d: this.out16.slice(0) }); this.n16 = 0; }
      }
      if (p.nb) v = this.nb.run(v);
      if (p.bp) { for (let k = 0; k < 4; k++) v = this.hp[k].run(v); for (let k = 0; k < 4; k++) v = this.lp[k].run(v); }
      x[i] = v;
    }
    // RNNoise (opóźnienie 10 ms)
    if (p.rnn && this.rnnOk) {
      for (let i = 0; i < n; i++) {
        this.rnnIn[this.rnnFill] = x[i]; this.rnnDry[this.rnnDryN++] = x[i]; this.rnnFill++;
        if (this.rnnFill === 480) { this.rnnFill = 0; this.rnnFrame(); }
      }
      if (this.rnnOutN >= n) { for (let i = 0; i < n; i++) x[i] = this.rnnOutQ[i]; this.rnnOutQ.copyWithin(0, n, this.rnnOutN); this.rnnOutN -= n; }
      else x.fill(0);
    } else { this.rnnFill = 0; this.rnnOutN = 0; this.rnnDryN = 0; }
    let eIn = 0; for (let i = 0; i < n; i++) eIn += x[i] * x[i];
    if (p.snr && n === 128) { this.snr.process(x, this.snrOut); x.set(this.snrOut); }
    let eNr = 0;
    const dm = p.dsMix == null ? 1 : p.dsMix, lat = (p.rnn && this.rnnOk ? 480 + 128 : 0) + n;
    const gateOn = (p.rnnVad > 0 || !!p.rnnVadAuto) && p.rnn && this.rnnOk; // bramka wymaga VAD z RNNoise
    const laT = Math.round(Math.max(0, Math.min(30, p.rnnLA == null ? 30 : +p.rnnLA || 0)) * SR / 1000); // wyprzedzenie 0–30 ms (domyślnie 30)
    for (let i = 0; i < n; i++) {
      let v = x[i];
      if (p.anf) v = this.anfL.run(v);
      if (p.notch) v = this.notchF.run(v);
      if (p.eq) for (let k = 0; k < 10; k++) v = this.eqF[k].run(v);
      eNr += v * v;
      // mikser: udział toru filtrów (wet) i sygnału bez filtrów (dry, wyrównany o opóźnienie NR AI)
      if (dm < 1) v = v * dm + this.dryQ[(this.dryW - lat + i + 8192) & 4095] * (1 - dm);
      // 2.2.4: bramka VAD na całości (wet + dry po mikserze – opóźnienie LA dotyczy obu, więc dryQ zostaje wyrównane).
      // Bramka = 0: bez opóźnienia i bez mnożenia (dźwięk jak dotąd). Przy przełączeniu 3 ms narastania zamiast trzasku.
      this.gQ[this.gW] = v;
      // 3.1.0: AUTO mierzy to, co słychać: sygnał na wejściu bramki (po mikserze wet/dry), w blokach 10 ms
      if (p.rnnVadAuto) { this.vaE += v * v; if (++this.vaN >= 480) { vadAutoStep(this.va, this.vadRaw, 10 * Math.log10(this.vaE / 480 + 1e-12)); this.vaE = 0; this.vaN = 0; } }
      // po włączeniu bramki opóźnienie = ustawienie; w locie zmiana wyprzedzenia przesuwa odczyt o 0,5 próbki na próbkę (łagodnie, bez przeskoku)
      if (gateOn && !this.gWas) this.gD = laT;
      else this.gD += Math.max(-0.5, Math.min(0.5, laT - this.gD));
      if (gateOn) { const d0 = Math.floor(this.gD), fr = this.gD - d0, b = this.gW - d0 + 8192;
        v = this.gQ[b & 4095] * (1 - fr) + this.gQ[(b - 1) & 4095] * fr; }
      this.gW = (this.gW + 1) & 4095;
      if (gateOn !== this.gWas) { this.gWas = gateOn; this.gG = 0; this.agcHoldN = 0; }
      if (gateOn || this.gG < 0.9999) {
        const gt = gateOn ? this.gT : 1;
        this.gG += (gt - this.gG) * (gt > this.gG ? 0.02 : 0.0007); // otwarcie ~1 ms (przed pierwszą sylabą), zamknięcie łagodne ~30 ms
        v *= this.gG;
      }
      // AGC: obwiednia szczytowa, atak 2 ms, zanik wg szybkości. Przy przymkniętej bramce stoi w miejscu (nie podbija przerw),
      // a po otwarciu czeka jeszcze tyle próbek, ile wynosi wyprzedzenie, bo szum sprzed mowy przechodzi wcześniej niż mowa.
      let frozen = false;
      if (gateOn) { if (this.gG < this.gMid) this.agcHoldN = Math.round(this.gD); else if (this.agcHoldN > 0) this.agcHoldN--; frozen = this.agcHoldN > 0; }
      const a = Math.abs(v);
      const rel = p.agcSpeed === "fast" ? 0.9995 : p.agcSpeed === "slow" ? 0.99995 : 0.9999;
      if (!frozen) this.agcEnv = a > this.agcEnv ? this.agcEnv + (a - this.agcEnv) * 0.004 : this.agcEnv * rel; // łagodny atak
      if (p.agc) {
        if (!frozen) {
          const target = Math.pow(10, p.agcTarget / 20), gmax = Math.pow(10, p.agcMax / 20);
          const want = Math.min(gmax, target / Math.max(1e-5, this.agcEnv));
          if (want < this.agcGain) this.agcGain += (want - this.agcGain) * 0.008; // łagodna AGC (bez mowy przy bramce tylko spada, nie rośnie)
          else if (!gateOn || this.gSp) this.agcGain += (want - this.agcGain) * 0.00025;
        }
        v *= this.agcGain;
      } else this.agcGain = 1;
      // ogranicznik
      if (v > 0.95) v = 0.95 + Math.tanh(v - 0.95) * 0.05; else if (v < -0.95) v = -0.95 + Math.tanh(v + 0.95) * 0.05;
      this.swG = (this.swG ?? 1) + ((p.swMute ? 0 : 1) - (this.swG ?? 1)) * 0.01; v *= this.swG; // 3.0.3: sweep – wyciszenie łagodne (~2 ms), także do telefonu
      // 16 kHz do telefonu / nagrania (po DSP, przed głośnością)
      if (p.send16 && !p.raw16 && this.dec.push(v, this.tmp)) {
        this.out16[this.n16++] = Math.max(-32768, Math.min(32767, this.tmp.v * 32767));
        if (this.n16 === 320) { this.port.postMessage({ t: "pcm", d: this.out16.slice(0) }); this.n16 = 0; }
      }
      this.scope[this.scI] = p.raw16 ? this.dryQ[(this.dryW - n + i + 8192) & 4095] : v; this.scI = (this.scI + 1) & 4095; // FT8/CW: analizator pokazuje sygnał bez filtrów
      // czarna skrzynka: na czas odtwarzania odbiór na żywo łagodnie wyciszony (~10 ms); nagrywanie (16 kHz wyżej) trwa dalej
      this.bbG = (this.bbG ?? 1) + ((p.bbMute ? 0 : 1) - (this.bbG ?? 1)) * 0.002;
      const g = (p.mute || p.txMute ? 0 : p.vol) * this.bbG;
      v *= g;
      if (p.boost > 1) v = softLim(v * p.boost); // podbicie głośności 0…+12 dB; przy 0 dB tor bez zmian (bit w bit)
      this.mOut += v * v;
      x[i] = v;
    }
    if (out.length >= 2 && (p.haas || p.xo || p.phInv)) this.spatial(x, n, out[0], out[1]);
    else for (let c = 0; c < out.length; c++) out[c].set(x.subarray(0, n));
    this.nrRed = this.nrRed * 0.95 + 0.05 * (eNr > 0 && eIn > 0 ? 10 * Math.log10(eIn / eNr) : 0);
    this.mN += n;
    if (++this.blk % 19 === 0) { // ~20 Hz mierniki
      const db = (e) => 10 * Math.log10(e / this.mN + 1e-12);
      const msg = { t: "m", in: db(this.mIn), pk: 20 * Math.log10(this.mPk + 1e-9), out: db(this.mOut), agc: 20 * Math.log10(this.agcGain), vad: this.vad, nr: this.nrRed, ga: p.rnnVadAuto && gateOn ? Math.round(vadAutoDepth(this.va, p.rnnVadLv)) : null, gs: this.gSp || this.vadHold > 0 }; // gs: bramka otwarta (mowa albo podtrzymanie)
      if (this.blk % 38 === 0) { // widmo audio 0–4 kHz
        for (let i = 0; i < 2048; i++) { const w = 0.5 - 0.5 * Math.cos(2 * Math.PI * i / 2047); this.sRe[i] = this.scope[(this.scI + 2048 + i) & 4095] * w; this.sIm[i] = 0; }
        this.fftS(this.sRe, this.sIm, false);
        const bins = new Uint8Array(171); // 0–4 kHz, 23,4 Hz/bin
        for (let k = 0; k < 171; k++) { const pw = this.sRe[k] ** 2 + this.sIm[k] ** 2; bins[k] = Math.max(0, Math.min(255, (10 * Math.log10(pw + 1e-12) + 100) * 2.2)); }
        msg.sp = bins;
        // 2.2.0: widmo wysokiej rozdzielczości (4096 pkt, ~11,7 Hz/bin) do wodospadów FT8/PSK
        for (let i = 0; i < 4096; i++) { const w = 0.5 - 0.5 * Math.cos(2 * Math.PI * i / 4095); this.hRe[i] = this.scope[(this.scI + i) & 4095] * w; this.hIm[i] = 0; }
        this.fftH(this.hRe, this.hIm, false);
        const hz = sampleRate / 4096, nb = Math.min(2048, Math.ceil(4000 / hz)), b2 = new Uint8Array(nb);
        for (let k = 0; k < nb; k++) { const pw = this.hRe[k] ** 2 + this.hIm[k] ** 2; b2[k] = Math.max(0, Math.min(255, (10 * Math.log10(pw + 1e-12) + 100) * 2.2)); }
        msg.sp2 = b2; msg.sp2hz = hz;
      }
      this.port.postMessage(msg);
      this.mIn = this.mOut = this.mPk = this.mN = 0;
    }
    return true;
  }
}
registerProcessor("s710-rx", RxProcessor);

// =====================================================================
// Odtwarzacz strumienia 8/16 kHz -> 48 kHz z buforem drgań (cel ~100 ms).
class PlayProcessor extends AudioWorkletProcessor {
  constructor() {
    super();
    this.q = new Float32Array(48000 * 2); this.r = 0; this.w = 0; this.started = false; this.target = 4800; this.lp = [new Biquad(), new Biquad()];
    this.lp[0].set("lp", 3600, 0.54); this.lp[1].set("lp", 3600, 1.31); this.gain = 1; this.lvl = 0; this.blk = 0; this.under = 0;
    this.port.onmessage = (e) => {
      const m = e.data;
      if (m.t === "pcm") this.push(m.d, m.rate);
      else if (m.t === "gain") this.gain = m.v;
      else if (m.t === "target") this.target = m.v;
      else if (m.t === "flush") { this.r = this.w = 0; this.started = false; }
    };
  }
  avail() { return (this.w - this.r + this.q.length) % this.q.length; }
  push(d, rate) { // d: Float32Array w częstotliwości rate (8000/16000) – interpolacja liniowa do 48k
    const k = 48000 / rate, L = this.q.length;
    if (this.avail() > 48000) { this.r = (this.w - this.target + L) % L; } // za duże opóźnienie – dogoń
    let prev = this.prev || 0;
    for (let i = 0; i < d.length; i++) {
      const v = d[i];
      for (let j = 0; j < k; j++) { this.q[this.w] = prev + (v - prev) * ((j + 1) / k); this.w = (this.w + 1) % L; }
      prev = v;
    }
    this.prev = prev;
  }
  process(_, outputs) {
    const o = outputs[0], n = o[0].length, L = this.q.length;
    if (!this.started && this.avail() >= this.target) this.started = true;
    let e = 0;
    for (let i = 0; i < n; i++) {
      let v = 0;
      if (this.started && this.avail() > 0) { v = this.q[this.r]; this.r = (this.r + 1) % L; }
      else if (this.started) { this.started = false; this.under++; }
      v = this.lp[1].run(this.lp[0].run(v)) * this.gain;
      // YAE-29: miękki ogranicznik – głośność telefonu do 500% bez twardego przesterowania
      v = softLim(v);
      e += v * v;
      for (let c = 0; c < o.length; c++) o[c][i] = v;
    }
    this.lvl = this.lvl * 0.8 + 0.2 * e / n;
    if (++this.blk % 25 === 0) this.port.postMessage({ t: "m", lvl: 10 * Math.log10(this.lvl + 1e-12), buf: Math.round(this.avail() / 48), under: this.under });
    return true;
  }
}
registerProcessor("s710-play", PlayProcessor);

// =====================================================================
// Przechwytywanie mikrofonu: 48k -> 16k, ramki 20 ms (320 próbek), poziom.
class CapProcessor extends AudioWorkletProcessor {
  constructor() {
    super();
    this.dec = new Dec3(); this.tmp = { v: 0 }; this.buf = new Int16Array(320); this.n = 0; this.on = true; this.pk = 0; this.e = 0; this.cnt = 0; this.blk = 0;
    this.raw48 = false; this.r48 = []; this.gain = 1;
    this.port.onmessage = (e) => { const m = e.data; if (m.t === "on") this.on = m.v; if (m.t === "raw48") { this.raw48 = m.v; if (!m.v && this.r48.length) { this.port.postMessage({ t: "raw48", d: this.r48 }); this.r48 = []; } } if (m.t === "gain") this.gain = m.v; };
  }
  process(inputs) {
    const ch = inputs[0] && inputs[0][0];
    if (!ch) return true;
    if (this.raw48) this.r48.push(Float32Array.from(ch, (v) => v * this.gain));
    for (let i = 0; i < ch.length; i++) {
      const v = ch[i] * this.gain; const a = Math.abs(v); if (a > this.pk) this.pk = a; this.e += v * v; this.cnt++;
      if (this.on && this.dec.push(v, this.tmp)) {
        this.buf[this.n++] = Math.max(-32768, Math.min(32767, this.tmp.v * 32767));
        if (this.n === 320) { this.port.postMessage({ t: "pcm", d: this.buf.slice(0) }); this.n = 0; }
      }
    }
    if (++this.blk % 19 === 0) { this.port.postMessage({ t: "m", pk: 20 * Math.log10(this.pk + 1e-9), rms: 10 * Math.log10(this.e / this.cnt + 1e-12) }); this.pk = this.e = this.cnt = 0; }
    return true;
  }
}
registerProcessor("s710-cap", CapProcessor);
