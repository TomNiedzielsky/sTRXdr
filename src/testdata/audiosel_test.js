// t567–t570: wybór urządzenia audio w Ustawienia → Audio / Nadawanie nie może wracać do „(brak)” po odświeżeniu listy / devicechange,
// gdy Chrome (Windows) zmieni deviceId. Lista urządzeń jak na Windows z kodekiem USB FT-710 (default, communications, kodek, Realtek).
// Uruchom z src: node testdata/audiosel_test.js
"use strict";
const fs = require("fs");
const assert = (c, m) => { if (!c) { console.error("FAIL:", m); process.exit(1); } };
const panel = fs.readFileSync("web/panel.js", "utf8");
const audio = fs.readFileSync("web/audio.js", "utf8");

function grab(src, startMarker) { // wytnij funkcję od znacznika do domykającego nawiasu na początku linii / do końca jednolinijkowej
  const i = src.indexOf(startMarker); assert(i >= 0, "brak " + startMarker);
  let j = src.indexOf("\n}\n", i); const k = src.indexOf("\n", i);
  // jednolinijkowe funkcje
  const line = src.slice(i, k);
  if (/}\s*$/.test(line) && (line.match(/{/g) || []).length === (line.match(/}/g) || []).length) return line;
  return src.slice(i, j + 2);
}
const code = [
  grab(panel, "const DEVLIST="), grab(panel, "function devMeta("), grab(panel, "function rememberDev("), grab(panel, "function normDevLabel("), grab(panel, "function remapDevIds("), grab(panel, "function withSaved("),
  grab(panel, "function fillSel("), grab(panel, "function fillDevSelects("),
  audio.slice(audio.indexOf("  const isRadioCodec"), audio.indexOf("// TX-AUDIO-PLAN-END")),
].join("\n");

// --- minimalny DOM ---
class Sel {
  constructor() { this.options = []; this._sel = -1; this.dataset = {}; }
  set innerHTML(v) { this.options = []; this._sel = -1; }
  appendChild(o) { this.options.push(o); if (this._sel < 0) this._sel = 0; }
  get value() { return this._sel >= 0 ? this.options[this._sel].value : ""; }
  set value(v) { this._sel = this.options.findIndex(o => o.value === v); }
  get selectedOptions() { return this._sel >= 0 ? [this.options[this._sel]] : []; }
  addEventListener() { }
}
const els = {}; for (const id of ["aIn", "aOut", "txMic", "txOut", "micName"]) els[id] = id === "micName" ? { textContent: "" } : new Sel();
const document = { createElement: () => ({ value: "", textContent: "", title: "" }), activeElement: null };
const $ = (id) => els[id];
const lx = (k) => ({ auto: "(auto)", none: "(brak)", sysDef: "Domyślne urządzenie systemu", noMic: "— bez mikrofonu PC —" }[k] || k);
let saves = 0; const save = () => { saves++; };
let P = {}; let devs = { inputs: [], outputs: [] };

const api = new Function("document", "$", "lx", "save", "getP", "getDevs", `
  let P, devs; const sync=()=>{P=getP();devs=getDevs()};
  const txOutWarn=()=>{};
  ${code.replace(/\bP\[/g, "P[").replace(/\bdevs\./g, "devs.")}
  const S710A = { isRadioCodec, pickDev, rxOutSafe, txAudioPlan };
  return { S710A, run(fn){ sync(); fn({ remapDevIds, rememberDev, fillDevSelects }); } };`)(document, $, lx, save, () => P, () => devs);

// --- listy urządzeń Windows ---
function winList(gen, granted = true) {
  const id = (b) => granted ? b + "-" + gen : "";
  const L = (s) => granted ? s : "";
  return {
    inputs: [
      { deviceId: granted ? "default" : "", groupId: "g-cin", label: L("Domyślne — Mikrofon (USB Audio Device)") },
      { deviceId: granted ? "communications" : "", groupId: "g-cin", label: L("Komunikacja — Mikrofon (USB Audio Device)") },
      { deviceId: id("cin"), groupId: "g-cin", label: L("Mikrofon (USB Audio Device)") },
      { deviceId: id("rin"), groupId: "g-rin", label: L("Zestaw mikrofonów (Realtek(R) Audio)") },
    ],
    outputs: [
      { deviceId: granted ? "default" : "", groupId: "g-rout", label: L("Domyślne — Głośniki (Realtek(R) Audio)") },
      { deviceId: granted ? "communications" : "", groupId: "g-rout", label: L("Komunikacja — Głośniki (Realtek(R) Audio)") },
      { deviceId: id("rout"), groupId: "g-rout", label: L("Głośniki (Realtek(R) Audio)") },
      { deviceId: id("cout"), groupId: "g-cout", label: L("Głośniki (USB Audio Device)") },
    ],
  };
}
const shown = (id) => { const s = els[id]; return s.selectedOptions[0] ? s.selectedOptions[0].textContent.replace(/\s+★ radio$/, "") : "(nic)"; };
const refresh = () => api.run(f => f.remapDevIds()), render = () => api.run(f => f.fillDevSelects());
function userPick(id, devId) { // jak devSelChange
  els[id].value = devId; P[id] = els[id].value; api.run(f => f.rememberDev(id)); saves++;
}

// 1) FT-710 nazwany „USB Audio Device”: wybór wyjścia do radia (modulacja) i wejścia z radia, potem devicechange ze zmianą deviceId
P = {}; devs = winList(1); refresh(); render();
userPick("txOut", "cout-1"); userPick("aIn", "cin-1");
refresh(); render();
assert(shown("txOut") === "Głośniki (USB Audio Device)" && shown("aIn") === "Mikrofon (USB Audio Device)", "zaraz po wyborze: "+shown("txOut")+" / "+shown("aIn"));
devs = winList(2); refresh(); render(); // devicechange: nowe deviceId
assert(P.txOut === "cout-2", "txOut: zapisane id przeniesione na nowe id tego samego urządzenia, jest " + P.txOut);
assert(shown("txOut") === "Głośniki (USB Audio Device)", "txOut: lista pokazuje wybrane urządzenie, a nie " + shown("txOut"));
assert(P.aIn === "cin-2" && shown("aIn") === "Mikrofon (USB Audio Device)", "aIn: wybór zostaje, jest " + shown("aIn"));
devs = winList(3); refresh(); render();
assert(shown("txOut") === "Głośniki (USB Audio Device)" && shown("aIn") === "Mikrofon (USB Audio Device)", "kolejna zmiana id");

// 2) wybór „Domyślne” / „Komunikacja” (deviceId default/communications) – bez zmian
P = {}; devs = winList(1); refresh(); render();
userPick("txOut", "default"); devs = winList(2); refresh(); render();
assert(P.txOut === "default" && /^Domyślne/.test(shown("txOut")), "default zostaje");

// 3) użytkownik wybrał (brak) dla wyjścia do radia – zostaje (brak)
P = {}; devs = winList(1); devs.outputs = devs.outputs.filter(d => !/USB/.test(d.label)); refresh(); render();
userPick("txOut", ""); devs.outputs = winList(2).outputs.filter(d => !/USB/.test(d.label)); refresh(); render();
assert(P.txOut === "" && shown("txOut") === "(brak)", "świadome (brak) zostaje (gdy na liście nie ma kodeka)");

// 4) urządzenie chwilowo znika z listy (np. przełączenie USB) – zapisany wybór nie jest kasowany; po powrocie (nowe id) wraca
P = {}; devs = winList(1); refresh(); render();
userPick("txOut", "cout-1");
devs = { inputs: winList(1).inputs, outputs: winList(1).outputs.filter(d => !/USB/.test(d.label)) }; refresh(); render();
assert(P.txOut === "cout-1", "zniknięcie urządzenia nie kasuje zapisanego wyboru");
devs = winList(5); refresh(); render();
assert(P.txOut === "cout-5" && shown("txOut") === "Głośniki (USB Audio Device)", "powrót urządzenia z nowym id");

// 5) stare ustawienia bez zapamiętanej etykiety: gdy id nadal jest na liście, etykieta zostaje zapamiętana
P = { txOut: "cout-1" }; devs = winList(1); refresh();
assert(P.txOutDev && P.txOutDev.label === "Głośniki (USB Audio Device)", "etykieta zapamiętana dla starych ustawień");
devs = winList(2); refresh(); render();
assert(shown("txOut") === "Głośniki (USB Audio Device)", "stare ustawienia po zmianie id");

// 6) wyjście odbioru (aOut) i mikrofon PC (txMic)
P = {}; devs = winList(1); refresh(); render();
userPick("aOut", "rout-1"); userPick("txMic", "rin-1");
devs = winList(2); refresh(); render();
assert(P.aOut === "rout-2" && shown("aOut") === "Głośniki (Realtek(R) Audio)", "aOut zostaje");
assert(P.txMic === "rin-2" && shown("txMic") === "Zestaw mikrofonów (Realtek(R) Audio)", "txMic zostaje");
// 7) t575: deviceId ORAZ etykieta się zmieniają (dopisek „ (0d8c:0012)”) – dopasowanie po znormalizowanej etykiecie
P = {}; devs = winList(1); refresh(); render();
userPick("txOut", "cout-1"); userPick("aIn", "cin-1");
const relabel = (L) => ({ inputs: L.inputs.map(d => ({ ...d, label: /USB/.test(d.label) ? d.label + " (0d8c:0012)" : d.label })), outputs: L.outputs.map(d => ({ ...d, label: /USB/.test(d.label) ? d.label + " (0d8c:0012)" : d.label })) });
devs = relabel(winList(2)); refresh(); render();
assert(P.txOut === "cout-2" && /USB Audio Device/.test(shown("txOut")) && shown("txOut") !== "(brak)", "txOut po zmianie id i etykiety: " + shown("txOut"));
assert(P.aIn === "cin-2" && shown("aIn") !== "(auto)", "aIn po zmianie id i etykiety: " + shown("aIn"));

// 8) urządzenie wybrane, ale nie ma go na liście i nie da się dopasować – lista pokazuje zapamiętaną etykietę, nie „(brak)”
P = { txOut: "gone-1", txOutDev: { label: "Głośniki (USB Audio Device)", groupId: "zz" } };
devs = { inputs: winList(1).inputs, outputs: winList(1).outputs.filter(d => !/USB/.test(d.label)) }; refresh(); render();
assert(shown("txOut") === "Głośniki (USB Audio Device)", "brak urządzenia: pokazana zapamiętana etykieta, jest " + shown("txOut"));
assert(P.txOut === "gone-1", "zapisany wybór nie jest kasowany");
console.log("audiosel OK");

// 9) t582: prawdziwe nazwy od kolegi (FT-710, Windows PL, Chrome): kodek „USB Audio Device” z przedrostkiem „2 — ” i (0d8c:0013),
// pozycje „Domyślny - ” / „Komunikacja - ”, karta PC „High Definition Audio Device”; domyślne urządzenie Windows = kodek radia
const T = api.S710A;
const friend = (gen) => ({
  inputs: [
    { deviceId: "default", groupId: "gA" + gen, label: "Domyślny - Mikrofon (2 — USB Audio Device) (0d8c:0013)" },
    { deviceId: "communications", groupId: "gA" + gen, label: "Komunikacja - Mikrofon (2 — USB Audio Device) (0d8c:0013)" },
    { deviceId: "cin-" + gen, groupId: "gA" + gen, label: "Mikrofon (2 — USB Audio Device) (0d8c:0013)" },
    { deviceId: "hin-" + gen, groupId: "gB" + gen, label: "Microphone (High Definition Audio Device)" },
  ],
  outputs: [
    { deviceId: "default", groupId: "gC" + gen, label: "Domyślny - Głośniki (2 — USB Audio Device) (0d8c:0013)" },
    { deviceId: "communications", groupId: "gC" + gen, label: "Komunikacja - Głośniki (2 — USB Audio Device) (0d8c:0013)" },
    { deviceId: "cout-" + gen, groupId: "gC" + gen, label: "Głośniki (2 — USB Audio Device) (0d8c:0013)" },
    { deviceId: "hout-" + gen, groupId: "gD" + gen, label: "Głośniki (High Definition Audio Device)" },
  ],
});
for (const d of [...friend(1).inputs, ...friend(1).outputs]) {
  const codec = /USB Audio Device/.test(d.label);
  assert(T.isRadioCodec(d.label) === codec, "rozpoznanie kodeka: " + d.label + " -> " + T.isRadioCodec(d.label));
}
assert(T.isRadioCodec("Mikrofon (USB Audio CODEC)") && T.isRadioCodec("Głośniki (2- USB Audio CODEC)") && !T.isRadioCodec("Głośniki (Realtek(R) Audio)"), "stare nazwy (USB Audio CODEC) bez zmian");
// auto-wybór wejścia/wyjścia do radia znajduje kodek (bez toasta „nie znaleziono”), nie kartę PC
P = {}; devs = friend(1);
assert(T.pickDev(devs.inputs, "").startsWith("cin") || T.pickDev(devs.inputs, "") === "default" , "auto wejście = kodek: " + T.pickDev(devs.inputs, ""));
assert(["default", "communications", "cin-1"].includes(T.pickDev(devs.inputs, "")), "auto wejście nie jest kartą PC");
assert(["default", "communications", "cout-1"].includes(T.pickDev(devs.outputs, "")), "auto wyjście nie jest kartą PC");
// mikrofon PC = karta PC, nie kodek radia (wcześniej wpadał „Domyślny - Mikrofon … USB Audio Device”)
refresh(); render();
assert(els.txMic.value === "hin-1" && shown("txMic") === "Microphone (High Definition Audio Device)", "Mikrofon PC domyślnie = karta PC, jest " + shown("txMic"));
// ręczny wybór nigdy nie jest nadpisywany przez automat: wybór karty PC dla aIn i „Domyślny - Głośniki” dla txOut
userPick("aIn", "hin-1"); userPick("aOut", "hout-1"); userPick("txOut", "default"); userPick("txMic", "hin-1");
for (let g = 1; g <= 4; g++) { devs = friend(g); refresh(); render(); }
assert(P.aIn === "hin-4" && shown("aIn") === "Microphone (High Definition Audio Device)", "aIn po devicechange: " + shown("aIn") + " " + P.aIn);
assert(P.txOut === "default" && /^Domyślny - Głośniki/.test(shown("txOut")), "txOut=default zostaje: " + P.txOut);
assert(P.aOut === "hout-4" && P.txMic === "hin-4", "aOut/txMic zostają: " + P.aOut + " " + P.txMic);
// tor TX: zapisane wyjście = „Domyślny - Głośniki” (kodek radia) -> start TX na nim; brak wyboru -> auto kodek
const plan = (savedOut) => T.txAudioPlan({ enabled: true, source: "radio", outputs: friend(1).outputs, savedOut, runningOut: undefined, force: false });
assert(plan("default").action === "start" && plan("default").outDev === "default", "plan TX z wyborem default");
assert(plan("").action === "start" && plan("").outDev !== "" && plan("").outDev !== "hout-1", "plan TX bez wyboru = kodek, nie karta PC: " + JSON.stringify(plan("")));
// pętla RX->TX: wyjście odbioru „systemowe” = kodek radia (domyślne urządzenie Windows) przy TX na kodek -> przeniesione na kartę PC
const rs = T.rxOutSafe(friend(1).outputs, "", "cout-1");
assert(rs.warn === "loopMoved" && rs.dev === "hout-1", "RX nie na głośniki radia: " + JSON.stringify(rs));
const rs2 = T.rxOutSafe(friend(1).outputs, "hout-1", "cout-1");
assert(rs2.warn === "" && rs2.dev === "hout-1", "RX na kartę PC bez ostrzeżenia");
console.log("audiosel t582 OK");
