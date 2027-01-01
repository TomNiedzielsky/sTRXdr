// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr — silnik audio w przeglądarce (okno PC = „host audio”; telefon = klient).
// PC:  wejście = kodek USB FT-710 (odbiór) -> DSP (dsp-worklet.js) -> wybrane wyjście PC (+16 kHz do serwera dla telefonu/nagrania)
//      wyjście TX = kodek USB FT-710 (wejście modulacji); bramka otwierana TYLKO gdy kontroler PTT w programie nadaje.
// Telefon: odbiór strumienia z serwera, mikrofon telefonu -> serwer (tylko gdy ten telefon trzyma PTT).
"use strict";
const S710A = (() => {
  const ULAW = new Float32Array(256);
  for (let i = 0; i < 256; i++) { let u = ~i & 0xff; const sign = u & 0x80, exp = (u >> 4) & 7, mant = u & 15; let v = ((mant << 3) + 0x84) << exp; v -= 0x84; ULAW[i] = (sign ? -v : v) / 32768; }
  function lin2ulaw(s) { // s: int16
    const BIAS = 0x84, CLIP = 32635; let sign = 0, v = s; if (v < 0) { v = -v; sign = 0x80; } if (v > CLIP) v = CLIP; v += BIAS;
    let exp = 7; for (let m = 0x4000; (v & m) === 0 && exp > 0; m >>= 1) exp--; const mant = (v >> (exp + 3)) & 15; return ~(sign | (exp << 4) | mant) & 0xff;
  }
  const IMA_IDX = [-1, -1, -1, -1, 2, 4, 6, 8, -1, -1, -1, -1, 2, 4, 6, 8];
  const IMA_STEP = [7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 19, 21, 23, 25, 28, 31, 34, 37, 41, 45, 50, 55, 60, 66, 73, 80, 88, 97, 107, 118,
    130, 143, 157, 173, 190, 209, 230, 253, 279, 307, 337, 371, 408, 449, 494, 544, 598, 658, 724, 796, 876, 963, 1060, 1166, 1282, 1411,
    1552, 1707, 1878, 2066, 2272, 2499, 2749, 3024, 3327, 3660, 4026, 4428, 4871, 5358, 5894, 6484, 7132, 7845, 8630, 9493, 10442, 11487,
    12635, 13899, 15289, 16818, 18500, 20350, 22385, 24623, 27086, 29794, 32767];
  function adpcmDecode(u8) { // kodek 3: IMA ADPCM 8 kHz (słabe łącze)
    let pred = (u8[4] | (u8[5] << 8)) << 16 >> 16, idx = Math.min(88, u8[6]); const n = (u8.length - 8) * 2, f = new Float32Array(n);
    for (let i = 0; i < n; i++) {
      const nib = (u8[8 + (i >> 1)] >> ((i & 1) * 4)) & 15, step = IMA_STEP[idx];
      let d = step >> 3; if (nib & 4) d += step; if (nib & 2) d += step >> 1; if (nib & 1) d += step >> 2;
      pred += (nib & 8) ? -d : d; if (pred > 32767) pred = 32767; else if (pred < -32768) pred = -32768;
      idx += IMA_IDX[nib]; if (idx < 0) idx = 0; else if (idx > 88) idx = 88; f[i] = pred / 32768;
    }
    return f;
  }
  function decodeFrame(buf) { // ramka 'A'/'M' -> {rate, f32}
    const u8 = new Uint8Array(buf), codec = u8[1];
    if (codec === 3) return { rate: 8000, f: adpcmDecode(u8) };
    if (codec === 2) { const n = u8.length - 4, f = new Float32Array(n); for (let i = 0; i < n; i++) f[i] = ULAW[u8[4 + i]]; return { rate: 8000, f }; }
    const n = (u8.length - 4) >> 1, dv = new DataView(buf, 4), f = new Float32Array(n);
    for (let i = 0; i < n; i++) f[i] = dv.getInt16(i * 2, true) / 32768; return { rate: 16000, f };
  }
  function encodeFrame(type, pcm16, codec, seq) { // pcm16: Int16Array 16 kHz
    if (codec === 2) { const n = pcm16.length >> 1, b = new Uint8Array(4 + n); b[0] = type; b[1] = 2; b[2] = seq & 255; b[3] = seq >> 8 & 255;
      for (let i = 0; i < n; i++) b[4 + i] = lin2ulaw((pcm16[2 * i] + pcm16[2 * i + 1]) >> 1); return b.buffer; }
    const b = new Uint8Array(4 + pcm16.length * 2); b[0] = type; b[1] = 1; b[2] = seq & 255; b[3] = seq >> 8 & 255;
    new Int16Array(b.buffer, 4).set(pcm16); return b.buffer;
  }
  async function listDevices(ask) {
    if (ask) { try { const s = await navigator.mediaDevices.getUserMedia({ audio: true }); s.getTracks().forEach(t => t.stop()); } catch (e) { } }
    const d = await navigator.mediaDevices.enumerateDevices();
    return { inputs: d.filter(x => x.kind === "audioinput"), outputs: d.filter(x => x.kind === "audiooutput") };
  }
  // TX-AUDIO-PLAN-BEGIN
  // t582: FT-710 pod Windows bywa „USB Audio Device” (C-Media 0d8c:0013) z przedrostkiem „N — ” (drugie takie urządzenie) i „Domyślny/Komunikacja - ”; PC „High Definition Audio Device” to nie kodek.
  const isRadioCodec = (label) => /usb audio codec|usb audio device|0d8c:|ft-?710|yaesu|usb.*codec/i.test(label || "");
  // Wybór wyjścia TX i decyzja start/restart (startup i Zastosuj – ta sama ścieżka).
  // Puste etykiety/id (brak zgody na mikrofon) oraz start przed statusem „radio” nie mogą
  // zablokować toru na głośniku PC: wtedy plan = needDevices / wait, potem start z kodekiem.
  function pickDev(list, want) {
    if (want && list.some(d => d.deviceId && d.deviceId === want)) return want;
    const c = (list || []).find(d => d.deviceId && isRadioCodec(d.label));
    return c ? c.deviceId : "";
  }
  // Odbiór do przełączenia na kartę radia (zgłoszenie Tomka 28.12.2026): program włączony przed radiem bierze domyślny mikrofon komputera,
  // a po wyłączeniu i włączeniu radia trzyma zamknięte już wejście. want = karta do odbioru z bieżącej listy ("" = radia nie widać, nic nie rób).
  function rxStale(rx, want) {
    if (!rx || rx.silent || !want) return false;
    return rx.inDev !== want || (!!rx.stream && rx.stream.getTracks().some(t => t.readyState === "ended"));
  }
  // Źródła z prawdziwego radia (FT-710 FT4222, IC-7300 CI-V, SDR, sweep, brak widma) to nie DEMO.
  // Tylko „replay” (zrzut z pliku) nie bierze audio z USB radia; radio/sweep/sdr/none/icscope – tak.
  function isSimSource(source) { return source === "replay"; }
  function txAudioPlan({ enabled, source, outputs, savedOut, runningOut, force }) {
    if (!enabled) return { action: "stop", outDev: "" };
    if (!source) return { action: "wait", outDev: "" };
    const sim = isSimSource(source);
    const outDev = sim ? "" : pickDev(outputs || [], savedOut || "");
    if (!sim && !outDev) return { action: "needDevices", outDev: "" };
    if (force || runningOut === undefined || runningOut !== outDev) return { action: "start", outDev };
    return { action: "keep", outDev };
  }
  // 2.0.0 (t544): bramki toru TX – do radia idzie absolutna cisza (gain 0), dopóki PTT programu/telefonu/keyera/FT8/PSK/CW nie jest aktywne.
  function txGates(ptt, myId) {
    const on = !!(ptt && ptt.on);
    return { gate: on, mic: on && ptt.owner === myId && ptt.kind === "local", rem: on && ptt.kind === "remote", key: on && ptt.kind === "keyer", out: on };
  }
  // Wyjście odbioru nie może być tym samym urządzeniem co wyjście do radia (RX → wejście USB radia = pętla, zniekształcona modulacja).
  function rxOutSafe(outputs, want, txOut) {
    const list = outputs || [], tx = txOut && list.find(d => d.deviceId === txOut);
    const rx = want ? list.find(d => d.deviceId === want) : list.find(d => d.deviceId === "default");
    const same = tx && rx && (rx.deviceId === tx.deviceId || (tx.groupId && rx.groupId === tx.groupId));
    if (!same) return { dev: want || "", warn: "" };
    const alt = list.find(d => d.deviceId && d.deviceId !== "default" && d.deviceId !== "communications" && d.groupId !== tx.groupId && d.deviceId !== tx.deviceId);
    return { dev: alt ? alt.deviceId : (want || ""), warn: alt ? "loopMoved" : "loop" };
  }
  // 2.2.0 (t607): „Wyjście do radia” = ta sama karta co wejście odbioru (groupId albo nazwa w nawiasie, np. „USB Audio CODEC”).
  // U testera IC-7300 wyjście TX wskazywało kartę HDMI – radio nadawało ciszę (0 W).
  const cardName = (l) => { const m = String(l || "").match(/\(([^()]+)\)\s*(\([0-9a-f]{4}:[0-9a-f]{4}\))?\s*$/i); return (m ? m[1] : String(l || "")).toLowerCase().trim(); };
  const realDev = (d) => d && d.deviceId && d.deviceId !== "default" && d.deviceId !== "communications";
  function radioOut(inputs, outputs, aIn) {
    const inp = (inputs || []).find(d => d.deviceId && d.deviceId === pickDev(inputs || [], aIn || ""));
    const outs = (outputs || []).filter(realDev);
    if (!inp) return "";
    const c = (inp.groupId && outs.find(d => d.groupId === inp.groupId)) || outs.find(d => cardName(d.label) && cardName(d.label) === cardName(inp.label)) ||
      (isRadioCodec(inp.label) && outs.find(d => isRadioCodec(d.label)));
    return c ? c.deviceId : "";
  }
  // txOutCheck: ok = wyjście TX to karta radia (gdy karty radia nie da się ustalić – nie blokujemy).
  function txOutCheck({ inputs, outputs, aIn, txOut }) {
    const want = radioOut(inputs, outputs, aIn);
    if (!want) return { ok: true, want: "" };
    const list = outputs || [], t = list.find(d => d.deviceId === txOut), w = list.find(d => d.deviceId === want);
    const ok = !!t && (t.deviceId === want || (!!t.groupId && t.groupId === w.groupId) || cardName(t.label) === cardName(w.label));
    return { ok, want };
  }
  // TX-AUDIO-PLAN-END
  function wavEncode(f32, rate) {
    const n = f32.length, b = new ArrayBuffer(44 + n * 2), v = new DataView(b);
    const w = (o, s) => { for (let i = 0; i < s.length; i++) v.setUint8(o + i, s.charCodeAt(i)); };
    w(0, "RIFF"); v.setUint32(4, 36 + n * 2, true); w(8, "WAVEfmt "); v.setUint32(16, 16, true); v.setUint16(20, 1, true); v.setUint16(22, 1, true);
    v.setUint32(24, rate, true); v.setUint32(28, rate * 2, true); v.setUint16(32, 2, true); v.setUint16(34, 16, true); w(36, "data"); v.setUint32(40, n * 2, true);
    for (let i = 0; i < n; i++) v.setInt16(44 + i * 2, Math.max(-1, Math.min(1, f32[i])) * 32767, true);
    return b;
  }
  return { decodeFrame, encodeFrame, listDevices, isRadioCodec, pickDev, rxStale, isSimSource, txAudioPlan, txGates, rxOutSafe, wavEncode, lin2ulaw, radioOut, txOutCheck };
})();

// =====================================================================
// Host audio (okno PC)
// digGain: suwak „Poziom nadawania” emisji cyfrowych (1–100%) → wzmocnienie; brak lub zła wartość = 100% (jak przed suwakiem)
function digGain(v) { return v >= 1 && v <= 100 ? v / 100 : 1; }
class S710Host {
  constructor(hooks) {
    this.h = hooks; // {send(obj), sendBin(buf), onMeters(m), onTxMeters(m), onState(), toast(msg,err)}
    this.rx = null; this.tx = null; this.state = { rx: "off", tx: "off", err: "" };
    this.dsp = {}; this.seq = 0; this.send16 = false; this.gateOpen = false; this.keyerBuf = {}; this.keyerSrc = null; this.keyerTimer = 0;
    this.remotePlayer = null;
  }
  // Start/stop odbioru są szeregowane – dwa szybkie starty nie tworzą dwóch kontekstów audio (podwójny dźwięk).
  startRX(opts) { const p = (this._rxq || Promise.resolve()).then(() => this._startRX(opts)); this._rxq = p.catch(() => { }); return p; }
  async _startRX(opts) { // opts: {silent, inDev, outDev, dsp}
    await this.stopRX();
    let ctx = null, sink = null;
    try {
      ctx = new AudioContext({ sampleRate: 48000, latencyHint: "interactive" });
      await ctx.audioWorklet.addModule("dsp-worklet.js");
      const node = new AudioWorkletNode(ctx, "s710-rx", { numberOfInputs: 1, numberOfOutputs: 1, outputChannelCount: [2] });
      let stream = null, src = null;
      if (!opts.silent) {
        stream = await navigator.mediaDevices.getUserMedia({ audio: { deviceId: opts.inDev ? { exact: opts.inDev } : undefined, echoCancellation: false, noiseSuppression: false, autoGainControl: false, channelCount: 2, sampleRate: 48000 } });
        src = ctx.createMediaStreamSource(stream); src.connect(node);
      }
      sink = await sinkOut(ctx, opts.outDev, m => this.h.toast(m, true)); // web/sinkout.js (Firefox: zapas przez <audio>)
      node.connect(sink.dest);
      node.port.onmessage = (e) => {
        const m = e.data;
        if (m.t === "m") this.h.onMeters && this.h.onMeters(m);
        else if (m.t === "pcm" && this.send16) this.h.sendBin(S710A.encodeFrame(0x41, m.d, 1, this.seq++));
        else if (m.t === "ready") { this.rnn = m.rnn; this.h.onState && this.h.onState(); }
        else if (m.t === "err") this.h.toast(m.m, true);
      };
      this.rx = { ctx, node, stream, src, sink, inDev: opts.inDev || "", silent: !!opts.silent };
      this.setDSP(Object.assign({}, opts.dsp));
      if (ctx.state === "suspended") { try { await ctx.resume(); } catch (e) { } }
      this.state.rx = ctx.state === "running" ? "on" : "suspended"; this.state.err = "";
    } catch (e) { try { if (ctx && (!this.rx || this.rx.ctx !== ctx)) ctx.close(); if (sink && (!this.rx || this.rx.sink !== sink)) sink.close(); } catch (e2) { } this.state.rx = "error"; this.state.err = String(e.message || e); this.h.toast("RX audio: " + this.state.err, true); }
    this.h.onState && this.h.onState();
  }
  async resume() { for (const c of [this.rx && this.rx.ctx, this.tx && this.tx.ctx]) if (c && c.state === "suspended") { try { await c.resume(); } catch (e) { } }
    for (const o of [this.rx, this.tx]) if (o && o.sink) o.sink.play(); // Firefox: <audio> też może czekać na kliknięcie
    if (this.rx) this.state.rx = this.rx.ctx.state === "running" ? "on" : "suspended"; this.h.onState && this.h.onState(); }
  async stopRX() {
    if (!this.rx) return; const r = this.rx; this.rx = null;
    try { r.node.port.postMessage({ t: "set", p: { mute: true } }); r.node.disconnect(); } catch (e) { }
    try { r.sink && r.sink.close(); r.stream && r.stream.getTracks().forEach(t => t.stop()); await r.ctx.close(); } catch (e) { }
    this.state.rx = "off";
  }
  setDSP(p) { Object.assign(this.dsp, p); if (this.rx) this.rx.node.port.postMessage({ t: "set", p: Object.assign({}, this.dsp, { send16: this.send16 }) }); }
  setSend16(on) { if (this.send16 === on) return; this.send16 = on; this.setDSP({}); }

  // ---------- TX ----------
  // 2.0.0 (t544): starty toru TX szeregowane (jak RX) – dwa nakładające się starty zostawiały „osierocony” kontekst audio
  // z otwartym mikrofonem i wyjściem na kodek radia, którego nikt nie wyciszał.
  startTX(opts) { const p = (this._txq || Promise.resolve()).then(() => this._startTX(opts)); this._txq = p.catch(() => { }); return p; }
  async _startTX(opts) { // opts: {outDev (kodek FT-710), micDev, micGain, txHP, txLP, txComp}
    await this.stopTX();
    let ctx = null, sink = null;
    try {
      ctx = new AudioContext({ sampleRate: 48000, latencyHint: "interactive" });
      await ctx.audioWorklet.addModule("dsp-worklet.js");
      sink = await sinkOut(ctx, opts.outDev, m => this.h.toast(m, true)); // modulacja: kodek radia także w Firefoksie
      if (ctx.state === "suspended") { try { await ctx.resume(); } catch (e) { } }
      const gate = ctx.createGain(); gate.gain.value = 0;
      const hp = ctx.createBiquadFilter(); hp.type = "highpass"; hp.frequency.value = opts.txHP || 120; hp.Q.value = 0.7;
      const lp = ctx.createBiquadFilter(); lp.type = "lowpass"; lp.frequency.value = opts.txLP || 2900; lp.Q.value = 0.7;
      const comp = ctx.createDynamicsCompressor(); comp.threshold.value = opts.txComp ? -24 : 0; comp.ratio.value = opts.txComp ? 4 : 1; comp.attack.value = 0.005; comp.release.value = 0.15;
      const out = ctx.createGain(); out.gain.value = 0; // 2.0.0: otwiera się tylko przy aktywnym PTT (applyPTT)
      gate.connect(hp); hp.connect(lp); lp.connect(comp); comp.connect(out); // out → ctx.destination dopiero przy aktywnym PTT (_txOutLink)
      // mikrofon PC
      const micGain = ctx.createGain(); micGain.gain.value = Math.pow(10, (opts.micGain || 0) / 20);
      const micGate = ctx.createGain(); micGate.gain.value = 0;
      let micStream = null, cap = null;
      if (opts.micDev !== "none") {
        try {
          micStream = await navigator.mediaDevices.getUserMedia({ audio: { deviceId: opts.micDev ? { exact: opts.micDev } : undefined, echoCancellation: false, noiseSuppression: false, autoGainControl: false, channelCount: 1 } });
          const ms = ctx.createMediaStreamSource(micStream); ms.connect(micGain); micGain.connect(micGate); micGate.connect(gate);
          cap = new AudioWorkletNode(ctx, "s710-cap"); micGain.connect(cap); cap.port.postMessage({ t: "on", v: false });
          cap.port.onmessage = (e) => { const m = e.data; if (m.t === "m") this.h.onMic && this.h.onMic(m); else if (m.t === "raw48" && this._recDone) { this._recDone(m.d); this._recDone = null; } };
          const mute = ctx.createGain(); mute.gain.value = 0; cap.connect(mute); mute.connect(ctx.destination);
        } catch (me) { this.h.toast("Mic: " + (me.message || me), true); }
      }
      // mikrofon telefonu (strumień z serwera)
      const player = new AudioWorkletNode(ctx, "s710-play", { outputChannelCount: [1] });
      player.port.postMessage({ t: "target", v: 2880 }); // 60 ms
      const remGate = ctx.createGain(); remGate.gain.value = 0; player.connect(remGate); remGate.connect(gate);
      // keyer
      const keyGate = ctx.createGain(); keyGate.gain.value = 0; keyGate.connect(gate);
      // emisje cyfrowe (FT8/PSK31/RTTY/SSTV): prosto do wyjścia, bez filtra pasma TX i kompresora (jak WSJT-X) – ta sama bramka PTT co keyer
      const digGate = ctx.createGain(); digGate.gain.value = 0;
      const digVol = ctx.createGain(); digVol.gain.value = digGain(opts.digLvl); digGate.connect(digVol); digVol.connect(out); // suwak „Poziom nadawania” (web/diglevel.js)
      // monitor (podsłuch nadawania w słuchawkach PC – opcjonalny)
      this.tx = { ctx, sink, gate, micGate, remGate, keyGate, digGate, digVol, player, micStream, cap, out, micGain, comp, hp, lp, outDev: opts.outDev || "", micDev: opts.micDev || "" };
      if (ctx.state === "suspended") { try { await ctx.resume(); } catch (e) { } }
      this.state.tx = ctx.state === "running" ? "on" : (ctx.state === "suspended" ? "suspended" : "on"); this.state.txErr = "";
      if (this._lastPtt) this.applyPTT(this._lastPtt, this._myId); // tor odtworzony w trakcie PTT (np. keyer) – bramki jak trzeba
    } catch (e) { try { if (ctx && (!this.tx || this.tx.ctx !== ctx)) ctx.close(); if (sink && (!this.tx || this.tx.sink !== sink)) sink.close(); } catch (e2) { } this.state.tx = "error"; this.state.txErr = String(e.message || e); this.h.toast("TX audio: " + this.state.txErr, true); }
    this.h.onState && this.h.onState();
  }
  async stopTX() { if (!this.tx) return; const t = this.tx; this.tx = null; try { t.sink && t.sink.close(); t.micStream && t.micStream.getTracks().forEach(x => x.stop()); await t.ctx.close(); } catch (e) { } this.state.tx = "off"; }
  setTxParams(p) { if (!this.tx) return; const t = this.tx, now = t.ctx.currentTime;
    if (p.micGain != null) t.micGain.gain.setTargetAtTime(Math.pow(10, p.micGain / 20), now, 0.02);
    if (p.digLvl != null) t.digVol.gain.setTargetAtTime(digGain(p.digLvl), now, p.digSoft ? 0.25 : 0.02); // digSoft: AUTO ścisza łagodnie
    if (p.txHP) t.hp.frequency.value = p.txHP; if (p.txLP) t.lp.frequency.value = p.txLP;
    if (p.txComp != null) { t.comp.threshold.value = p.txComp ? -24 : 0; t.comp.ratio.value = p.txComp ? 4 : 1; } }
  micMeter(on) { if (this.tx && this.tx.cap) this.tx.cap.port.postMessage({ t: "on", v: false }); this._micMeter = on; }
  // Bramki: otwarte tylko gdy kontroler PTT (serwer) potwierdza nadawanie danego źródła.
  applyPTT(ptt, myId) {
    this._lastPtt = ptt; this._myId = myId;
    const t = this.tx; if (!t) return;
    const now = t.ctx.currentTime, set = (g, on) => g.gain.setTargetAtTime(on ? 1 : 0, now, 0.004);
    const g = S710A.txGates(ptt, myId), on = g.gate, remote = g.rem, keyer = g.key;
    set(t.gate, g.gate); set(t.micGate, g.mic); set(t.remGate, g.rem); set(t.keyGate, g.key); if (t.digGate) set(t.digGate, g.key); set(t.out, g.out && !this.txSilent);
    this._txOutLink(g.out && !this.txSilent);
    if (!remote) t.player.port.postMessage({ t: "flush" });
    if (!keyer) this.stopKeyer(false);
    if (this.rx) this.rx.node.port.postMessage({ t: "set", p: { txMute: on && !!this.dsp.muteOnTx } }); // wyciszenie tylko przy PTT programu (jak w becie i s710dr)
    this.gateOpen = on;
  }
  // 3.0.3 (t989u b): sweep S-metrem – wyciszenie odsłuchu (także telefonu) na czas pomiarów poza częstotliwością użytkownika
  sweepMute(on) { if (this.rx) this.rx.node.port.postMessage({ t: "set", p: { swMute: !!on } }); }
  // Wyjście toru TX jest fizycznie odpięte od urządzenia (kodek radia), gdy żadne PTT nie jest aktywne – do radia nie idzie nawet cyfrowa cisza.
  _txOutLink(open) {
    const t = this.tx; if (!t) return;
    clearTimeout(t._linkT);
    if (open) { if (!t._linked) { try { t.out.connect(t.sink ? t.sink.dest : t.ctx.destination); } catch (e) { } t._linked = true; } }
    else if (t._linked) t._linkT = setTimeout(() => { if (this.tx === t && t._linked) { try { t.out.disconnect(); } catch (e) { } t._linked = false; } }, 60);
  }
  remoteMic(buf) { if (!this.tx) return; const d = S710A.decodeFrame(buf); this.tx.player.port.postMessage({ t: "pcm", d: d.f, rate: d.rate }, [d.f.buffer]); }
  // ---------- keyer ----------
  async keyerPlay(n, send) {
    if (!this.tx) { send({ cmd: "keyerDone" }); this.h.toast(lx("keyerNoTx"), true); return; }
    try {
      const r = await fetch("/api/keyer/" + n, { cache: "no-store" }); if (!r.ok) throw new Error("brak nagrania F" + n);
      const buf = await this.tx.ctx.decodeAudioData(await r.arrayBuffer());
      this.stopKeyer(false);
      const src = this.tx.ctx.createBufferSource(); src.buffer = buf; src.connect(this.tx.keyGate);
      this.keyerSrc = src;
      const beat = setInterval(() => send({ cmd: "keyerBeat" }), 150);
      this.keyerTimer = beat;
      src.onended = () => { clearInterval(beat); if (this.keyerSrc === src) { this.keyerSrc = null; send({ cmd: "keyerDone" }); this.h.onKeyerEnd && this.h.onKeyerEnd(n); } };
      src.start(this.tx.ctx.currentTime + 0.12); // chwila na przełączenie radia na TX
      this.h.onKeyer && this.h.onKeyer(n, buf.duration);
    } catch (e) { send({ cmd: "keyerDone" }); this.h.toast("Keyer: " + e.message, true); }
  }
  stopKeyer(notify) { if (this.keyerSrc) { const s = this.keyerSrc; this.keyerSrc = null; try { s.stop(); } catch (e) { } } clearInterval(this.keyerTimer); }
  // ---------- FT8/PSK31/RTTY/SSTV: sygnał z serwera ('T' + opóźnienie ms + PCM16 16 kHz) – bramka cyfrowa (bez filtra TX i kompresora) ----------
  ft8Play(buf, send) {
    if (!this.tx) { send({ cmd: "keyerDone" }); this.h.toast(lx("ft8NoOut"), true); return; }
    const dv = new DataView(buf), delay = Number(dv.getBigInt64(1, true)), n = (buf.byteLength - 9) >> 1;
    const ab = this.tx.ctx.createBuffer(1, n, 16000), ch = ab.getChannelData(0);
    for (let i = 0; i < n; i++) ch[i] = dv.getInt16(9 + 2 * i, true) / 32768;
    this.stopKeyer(false);
    const src = this.tx.ctx.createBufferSource(); src.buffer = ab; src.connect(this.tx.digGate); this.keyerSrc = src;
    const beat = setInterval(() => send({ cmd: "keyerBeat" }), 150); this.keyerTimer = beat;
    src.onended = () => { clearInterval(beat); if (this.keyerSrc === src) { this.keyerSrc = null; send({ cmd: "keyerDone" }); } };
    src.start(this.tx.ctx.currentTime + Math.max(0.05, delay / 1000));
  }
  // ---------- ton pomiarowy (SWR sweep / strojenie) ----------
  tone(on, hz) {
    if (!this.tx) return; const t = this.tx;
    if (this.toneOsc) { try { this.toneOsc.stop(); } catch (e) { } this.toneOsc = null; }
    if (on) { const o = t.ctx.createOscillator(); o.frequency.value = hz || 1000; const g = t.ctx.createGain(); g.gain.value = 0.5; o.connect(g); g.connect(t.keyGate); o.start(); this.toneOsc = o; }
  }
  // nagrywanie komunikatu keyera z mikrofonu PC (max 30 s) – nie nadaje
  recStart() { if (!this.tx || !this.tx.cap) throw new Error("brak mikrofonu"); this.tx.cap.port.postMessage({ t: "raw48", v: true }); }
  recStop() { return new Promise((res) => { if (!this.tx || !this.tx.cap) return res(null); this._recDone = (chunks) => { let n = 0; for (const c of chunks) n += c.length; const f = new Float32Array(n); let o = 0; for (const c of chunks) { f.set(c, o); o += c.length; } res(f); }; this.tx.cap.port.postMessage({ t: "raw48", v: false }); setTimeout(() => res(null), 3000); }); }
}

// =====================================================================
// Klient audio (telefon albo drugie okno): odtwarzanie odbioru i mikrofon do PTT.
class S710Client {
  constructor(hooks) { this.h = hooks; this.ctx = null; this.player = null; this.sp = null; this.mic = null; this.seq = 0; this.micOn = false; this.vol = 1; this.lvl = -100; this.q = []; }
  async start() {
    if (this.ctx) { if (this.ctx.state === "suspended") await this.ctx.resume(); return; }
    const ctx = new (window.AudioContext || window.webkitAudioContext)({ sampleRate: 48000, latencyHint: "interactive" });
    this.ctx = ctx;
    if (ctx.audioWorklet && window.isSecureContext) {
      await ctx.audioWorklet.addModule("/dsp-worklet.js");
      this.player = new AudioWorkletNode(ctx, "s710-play", { outputChannelCount: [1] });
      this.player.port.postMessage({ t: "target", v: 6240 }); // 130 ms bufora (sieć komórkowa)
      this.player.port.onmessage = (e) => { if (e.data.t === "m") { this.lvl = e.data.lvl; this.buf = e.data.buf; this.h.onMeters && this.h.onMeters(e.data); } };
      this.player.connect(ctx.destination);
    } else { // HTTP w LAN: brak AudioWorklet – zapasowy ScriptProcessor
      const sp = ctx.createScriptProcessor(2048, 0, 1); this.sp = sp; this.fifo = new Float32Array(48000 * 2); this.fr = 0; this.fw = 0; this.started = false; this.prev = 0;
      sp.onaudioprocess = (e) => { const o = e.outputBuffer.getChannelData(0), L = this.fifo.length; const av = (this.fw - this.fr + L) % L;
        if (!this.started && av > 7200) this.started = true; for (let i = 0; i < o.length; i++) { if (this.started && this.fr !== this.fw) { let v = this.fifo[this.fr] * this.vol; this.fr = (this.fr + 1) % L; // YAE-29: miękki ogranicznik jak w s710-play
          if (v > 0.85) v = 0.85 + Math.tanh((v - 0.85) / 0.15) * 0.15; else if (v < -0.85) v = -0.85 + Math.tanh((v + 0.85) / 0.15) * 0.15; o[i] = v; } else { o[i] = 0; this.started = false; } } };
      sp.connect(ctx.destination);
    }
    if (ctx.state === "suspended") await ctx.resume();
  }
  push(buf) {
    if (!this.ctx) return; const d = S710A.decodeFrame(buf);
    if (this.player) { this.player.port.postMessage({ t: "pcm", d: d.f, rate: d.rate }, [d.f.buffer]); return; }
    const k = 48000 / d.rate, L = this.fifo.length; let prev = this.prev;
    for (const v of d.f) { for (let j = 0; j < k; j++) { this.fifo[this.fw] = prev + (v - prev) * ((j + 1) / k); this.fw = (this.fw + 1) % L; } prev = v; } this.prev = prev;
  }
  setVol(v) { this.vol = v; if (this.player) this.player.port.postMessage({ t: "gain", v }); }
  async stop() { if (this.ctx) { try { await this.ctx.close(); } catch (e) { } } this.ctx = null; this.player = null; this.sp = null; await this.micStop(); }
  // mikrofon telefonu – wymaga HTTPS (tailscale serve)
  async micStart(codec) {
    if (this.mic) return true;
    if (!window.isSecureContext || !navigator.mediaDevices) throw new Error("mikrofon wymaga HTTPS (tailscale serve)");
    await this.start();
    const stream = await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true, channelCount: 1 } });
    const src = this.ctx.createMediaStreamSource(stream);
    const cap = new AudioWorkletNode(this.ctx, "s710-cap");
    src.connect(cap); const mute = this.ctx.createGain(); mute.gain.value = 0; cap.connect(mute); mute.connect(this.ctx.destination);
    cap.port.onmessage = (e) => { const m = e.data; if (m.t === "pcm" && this.micOn) this.h.sendBin(S710A.encodeFrame(0x4d, m.d, codec || 1, this.seq++)); else if (m.t === "m") this.h.onMic && this.h.onMic(m); };
    this.mic = { stream, cap };
    return true;
  }
  async micStop() { if (this.mic) { this.mic.stream.getTracks().forEach(t => t.stop()); this.mic = null; } this.micOn = false; }
}
