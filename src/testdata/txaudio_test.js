// 1.1.1: tor audio TX startuje bez klikania „Zastosuj”.
// Uruchom z src/sTRXdr-src: node testdata/txaudio_test.js
"use strict";
const fs = require("fs");
const assert = (c, m) => { if (!c) { console.error("FAIL:", m); process.exit(1); } };

const src = fs.readFileSync("web/audio.js", "utf8");
const i = src.indexOf("// TX-AUDIO-PLAN-BEGIN"), j = src.indexOf("// TX-AUDIO-PLAN-END");
assert(i >= 0 && j > i, "brak bloku TX-AUDIO-PLAN w audio.js");
const planSrc = src.slice(i, j);
const fn = new Function(planSrc + "\nreturn {isRadioCodec,pickDev,isSimSource,txAudioPlan};");
const { isRadioCodec, pickDev, isSimSource, txAudioPlan } = fn();

assert(isRadioCodec("USB Audio CODEC"), "kodek USB");
assert(isRadioCodec("Yaesu FT-710"), "FT-710");
assert(!isRadioCodec(""), "pusta etykieta to nie kodek");
assert(!isRadioCodec("Mikrofon zintegrowany"), "zwykły mikrofon");

const hidden = [
  { deviceId: "", kind: "audiooutput", label: "" },
  { deviceId: "", kind: "audioinput", label: "" },
];
const labeled = [
  { deviceId: "out-710", kind: "audiooutput", label: "USB Audio CODEC" },
  { deviceId: "in-710", kind: "audioinput", label: "USB Audio CODEC" },
  { deviceId: "mic1", kind: "audioinput", label: "Mic" },
  { deviceId: "spk", kind: "audiooutput", label: "Głośniki" },
];

assert(pickDev(hidden, "out-710") === "", "bez etykiet/id nie wybieramy zapisanego id");
assert(pickDev(labeled, "out-710") === "out-710", "zapisane wyjście");
assert(pickDev(labeled, "") === "out-710", "auto: kodek po etykiecie");
assert(pickDev(labeled, "missing") === "out-710", "nieaktualne id → kodek");
assert(pickDev(labeled.filter(d => d.kind === "audiooutput" && d.deviceId === "spk"), "") === "", "brak kodeka");

// --- plan: przypadek błędu 1.1.0 ---
// 1) nadawanie wyłączone → stop (także po Zastosuj bez zmiany, gdy odznaczone)
assert(txAudioPlan({ enabled: false, source: "radio", outputs: labeled }).action === "stop", "wyłączone → stop");

// 2) jeszcze nie ma statusu (tuż po starcie) → czekaj, NIE startuj na głośnik PC
const pWait = txAudioPlan({ enabled: true, source: "", outputs: hidden, runningOut: undefined });
assert(pWait.action === "wait", "brak statusu → wait, nie start z outDev pustym");

// 3) radio, urządzenia bez etykiet (brak zgody) → needDevices, nie start
const pNeed = txAudioPlan({ enabled: true, source: "radio", outputs: hidden, savedOut: "out-710" });
assert(pNeed.action === "needDevices", "radio + puste etykiety → needDevices");

// 4) po odświeżeniu listy (jak po getUserMedia, bez Zastosuj) → start na kodek
const pStart = txAudioPlan({ enabled: true, source: "radio", outputs: labeled, savedOut: "", runningOut: undefined });
assert(pStart.action === "start" && pStart.outDev === "out-710", "po etykietach start na kodek USB, bez Zastosuj");

// 5) błąd 1.1.0: tor już wystartował z outDev "" (demo/za wcześnie), potem source=radio → restart na kodek
const pFix = txAudioPlan({ enabled: true, source: "radio", outputs: labeled, savedOut: "", runningOut: "" });
assert(pFix.action === "start" && pFix.outDev === "out-710", "restart, gdy wcześniej wystartowano bez kodeka");

// 6) już na właściwym kodeku, bez force → keep (kolejny status nie przebudowuje)
const pKeep = txAudioPlan({ enabled: true, source: "radio", outputs: labeled, savedOut: "out-710", runningOut: "out-710" });
assert(pKeep.action === "keep" && pKeep.outDev === "out-710", "keep gdy już jest kodek");

// 7) Zastosuj (force) przebudowuje nawet gdy to samo
const pForce = txAudioPlan({ enabled: true, source: "radio", outputs: labeled, savedOut: "out-710", runningOut: "out-710", force: true });
assert(pForce.action === "start" && pForce.outDev === "out-710", "Zastosuj = force start");

// 8) DEMO: start z pustym outDev (nie głośnik radia)
const pDemo = txAudioPlan({ enabled: true, source: "replay", outputs: labeled, runningOut: undefined });
assert(pDemo.action === "start" && pDemo.outDev === "", "replay start bez kodeka");

// 9) FTDX101D / IC-7300: żywe źródła to nie DEMO — tor TX na kodek USB
assert(!isSimSource("demo") && isSimSource("replay") && !isSimSource("sweep") && !isSimSource("sdr") && !isSimSource("none") && !isSimSource("icscope") && !isSimSource("radio"), "isSimSource tylko replay");
for (const src of ["sweep", "sdr", "none", "icscope", "radio"]) {
  const p = txAudioPlan({ enabled: true, source: src, outputs: labeled, savedOut: "", runningOut: undefined });
  assert(p.action === "start" && p.outDev === "out-710", src + " start na kodek USB (nie DEMO)");
}
const pReplay = txAudioPlan({ enabled: true, source: "replay", outputs: labeled, runningOut: undefined });
assert(pReplay.action === "start" && pReplay.outDev === "", "replay jak DEMO: bez kodeka USB");

// panel.js i app.js: ta sama definicja źródła symulowanego
// panel.js: ta sama funkcja przy starcie i przy Zastosuj, bez opóźnienia gubiącego gest
const panel = fs.readFileSync("web/panel.js", "utf8");
assert(panel.includes("async function applyTxAudio"), "applyTxAudio w panel.js");
assert(panel.includes("await applyTxAudio({force:true})"), "Zastosuj woła applyTxAudio (force)");
assert(!/stopTX\(\); setTimeout\(\(\)=>\{ensureTx/.test(panel), "nie ma już setTimeout 400 ms po Zastosuj");
assert(panel.includes("refreshDevices(false).then(async()=>{if(P.aAuto&&status)await startRx();await applyTxAudio()})"),
  "start programu woła applyTxAudio po RX (bez Zastosuj)");
assert(panel.includes("window.onConfig=c=>{fillServerCfg(c);applyTxAudio()}"), "config po starcie też uruchamia tor TX");
assert(panel.includes("S710A.isSimSource"), "panel.js używa isSimSource");
const app = fs.readFileSync("web/app.js", "utf8");
assert(app.includes("S710A.isSimSource"), "app.js używa isSimSource");
assert(!/source!=="radio"/.test(panel) && !/source !== "radio"/.test(src), "nie ma już source!==radio jako DEMO");

console.log("txaudio OK: start bez Zastosuj, restart z pustego wyjścia, stop gdy TX wyłączone, żywe źródła na kodek USB");
