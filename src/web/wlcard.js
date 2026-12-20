// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr — Winlink: lista kart dźwiękowych dla ardopcf (pole „Karta dźwiękowa radia”, EMISJE → WINLINK).
// Zgłoszenie Tomka 20.12: pole było tekstem z domyślnym „USB Audio CODEC”, a FT-710 pod Windows to „USB Audio Device” →
// ardopcf nie znajdował karty i stawał. Teraz lista kart z systemu; karta wybrana jako „Wyjście do radia” ma ★ i jest
// wybierana sama, gdy zapisane jest domyślne „USB Audio CODEC”, którego w systemie nie ma.
"use strict";
if (typeof T !== "undefined") {
  Object.assign(T.pl, { wlAudioRadio: "radio", wlAudioOther: "✎ Inna…", wlAudioAsk: "Nazwa karty dźwiękowej radia (Windows: fragment nazwy, np. USB Audio Device; Linux: także plughw:1,0)" });
  Object.assign(T.en, { wlAudioRadio: "radio", wlAudioOther: "✎ Other…", wlAudioAsk: "Radio sound card name (Windows: part of the name, e.g. USB Audio Device; Linux: also plughw:1,0)" });
}
const WL_DEF_CARD = "USB Audio CODEC";
// wlCardName: nazwa karty z etykiety przeglądarki – taka, jaką ardopcf znajduje (Windows: fragment nazwy urządzenia,
// Linux: opis karty w /proc/asound/cards). „Głośniki (2- USB Audio Device) (0d8c:0013)” → „USB Audio Device”,
// „USB Audio Device Analog Stereo” (PipeWire) → „USB Audio Device”.
function wlCardName(label) {
  let s = String(label || "").trim();
  s = s.replace(/\s*\([0-9a-f]{4}:[0-9a-f]{4}\)\s*$/i, "");
  s = s.replace(/^(domyślny|domyślne|default|komunikacja|communications)\s*[-–—]\s*/i, "");
  const m = s.match(/^[^(]*?\s\((.+)\)\s*$/); if (m) s = m[1];
  s = s.replace(/^\d+\s*[-–—]\s*/, "");
  s = s.replace(/\s+(analog|digital|mono|stereo|multichannel|pro audio|hifi)\b.*$/i, "");
  return s.trim();
}
// wlCards: karty bez powtórzeń; karta radia (etykieta „Wyjścia do radia”) pierwsza.
function wlCards(d, radioLabel) {
  const out = [], seen = new Set(), add = (n, radio) => { const k = n.toLowerCase(); if (!n || seen.has(k)) return; seen.add(k); out.push({ name: n, radio }); };
  add(wlCardName(radioLabel), true);
  for (const x of [...(d.outputs || []), ...(d.inputs || [])]) {
    if (x.deviceId === "default" || x.deviceId === "communications" || /^monitor of/i.test(x.label || "")) continue;
    add(wlCardName(x.label), false);
  }
  return out;
}
// wlCardPick: co zaznaczyć. Zapisana karta zostaje; domyślne/puste, którego nie ma w systemie → karta radia.
function wlCardPick(saved, cards) {
  saved = String(saved || "").trim();
  const has = n => cards.some(c => c.name.toLowerCase().includes(n.toLowerCase()));
  const radio = cards.find(c => c.radio);
  if ((!saved || saved === WL_DEF_CARD) && radio && !has(WL_DEF_CARD)) return radio.name;
  return saved || WL_DEF_CARD;
}
// wlAudioFill: wypełnia listę (wywoływane po odczycie ustawień Winlink i po odświeżeniu listy urządzeń audio).
function wlAudioFill(saved) {
  const sel = document.getElementById("wlAudio"); if (!sel || typeof devs === "undefined") return;
  if (saved == null) saved = sel.value;
  const id = S710A.pickDev(devs.outputs || [], P.txOut), out = (devs.outputs || []).find(x => x.deviceId === id), cards = wlCards(devs, out && out.label), val = wlCardPick(saved, cards);
  if (!cards.some(c => c.name === val)) cards.push({ name: val, radio: false });
  sel.innerHTML = "";
  for (const c of cards) { const o = document.createElement("option"); o.value = c.name; o.textContent = (c.radio ? "★ " : "") + c.name + (c.radio ? " — " + lx("wlAudioRadio") : ""); sel.appendChild(o); }
  const o = document.createElement("option"); o.value = "__other__"; o.textContent = lx("wlAudioOther"); sel.appendChild(o);
  sel.value = val; sel.dataset.last = val;
}
function wlAudioChange() {
  const sel = document.getElementById("wlAudio");
  if (sel.value !== "__other__") { sel.dataset.last = sel.value; return; }
  const last = sel.dataset.last || WL_DEF_CARD; sel.value = last;
  askText(lx("wlAudioAsk"), last, t => { t = (t || "").trim(); if (t) wlAudioFill(t); });
}
if (typeof module !== "undefined") module.exports = { wlCardName, wlCards, wlCardPick, WL_DEF_CARD };
