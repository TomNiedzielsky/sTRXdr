// Zestawy audio (3.2.0): przyciski w zakładce AUDIO – Eksport (plik *.sTRXdr z datą UTC i opisem), Import (lista
// zestawów z folderu) i Folder (otwiera folder zestawów w systemie). Zestaw = tylko filtry programu (P.dsp),
// bez ustawień radia (RF, SQL, DNR) – decyzja Tomka 18.12: ludzie wymieniają się zestawami między różnymi radiami.
// Serwer: zestawy.go (/api/zestawy/…). Test: testdata/zestawy_test.js.
"use strict";

// zsMerge: ustawienia z pliku → nowe P.dsp. Bierze tylko klucze znane programowi (def = PD.dsp) o tym samym typie
// (tablica tej samej długości); reszta zostaje jak była. Zwraca {dsp, n} – n = liczba wczytanych pozycji.
function zsMerge(cur, def, inc) {
  const dsp = JSON.parse(JSON.stringify(cur)); let n = 0;
  if (!inc || typeof inc !== "object" || Array.isArray(inc)) return { dsp, n };
  for (const k of Object.keys(def)) {
    if (!(k in inc)) continue;
    const d = def[k], v = inc[k];
    const ok = Array.isArray(d) ? Array.isArray(v) && v.length === d.length && v.every(x => typeof x === typeof d[0] && (typeof x !== "number" || isFinite(x)))
      : typeof v === typeof d && (typeof v !== "number" || isFinite(v));
    if (ok) { dsp[k] = JSON.parse(JSON.stringify(v)); n++ }
  }
  return { dsp, n };
}
// zsAutoOpis: początek opisu podpowiadany przy eksporcie – data i godzina UTC.
const zsAutoOpis = (d = new Date()) => d.toISOString().slice(0, 16).replace("T", " ") + " UTC – ";

if (typeof module !== "undefined") module.exports = { zsMerge, zsAutoOpis };
else window.addEventListener("DOMContentLoaded", () => {
  if (typeof MODV !== "undefined" && MODV) return; // okno odczepionego modułu: zestawy tylko w głównym oknie
  Object.assign(T.pl,{ zsL: "Zestaw audio", zsExp: "⤒ Eksport", zsExpT: "Zapisz bieżące ustawienia filtrów do pliku .sTRXdr (data UTC + opis)",
    zsImp: "⤓ Import", zsImpT: "Wczytaj zestaw z folderu zestawów", zsDir: "📁", zsDirT: "Otwórz folder zestawów (tu wrzuć plik .sTRXdr od kolegi)",
    zsOpisQ: "Opis zestawu (np. pasmo, emisja, znak):", zsSaved: "Zestaw zapisany: ", zsNone: "Brak zestawów – najpierw Eksport albo wrzuć plik .sTRXdr do folderu (📁).",
    zsLoaded: "Wczytano zestaw: ", zsBad: "To nie jest zestaw audio sTRXdr", zsList: "Wybierz zestaw", zsRemote: "Zestawy zapisuje się na komputerze z programem" });
  Object.assign(T.en,{ zsL: "Audio preset", zsExp: "⤒ Export", zsExpT: "Save the current filter settings to a .sTRXdr file (UTC date + description)",
    zsImp: "⤓ Import", zsImpT: "Load a preset from the presets folder", zsDir: "📁", zsDirT: "Open the presets folder (put a .sTRXdr file from a friend here)",
    zsOpisQ: "Preset description (e.g. band, mode, callsign):", zsSaved: "Preset saved: ", zsNone: "No presets – use Export first or put a .sTRXdr file into the folder (📁).",
    zsLoaded: "Preset loaded: ", zsBad: "This is not an sTRXdr audio preset", zsList: "Choose a preset", zsRemote: "Presets are saved on the computer running the program" });
  const row = document.getElementById("zsRow"); if (!row) return;
  row.innerHTML = `<span class="lbl">${esc(lx("zsL"))}</span><button class="btn sm" id="zsExp" title="${esc(lx("zsExpT"))}">${esc(lx("zsExp"))}</button>` +
    `<button class="btn sm" id="zsImp" title="${esc(lx("zsImpT"))}">${esc(lx("zsImp"))}</button>` +
    `<button class="btn sm" id="zsDir" title="${esc(lx("zsDirT"))}">${esc(lx("zsDir"))}</button><div id="zsPick" style="display:none"></div>`;
  const st = document.createElement("style");
  st.textContent = "#zsRow{flex-wrap:wrap}#zsPick{flex-basis:100%;max-height:240px;overflow-y:auto;border:1px solid var(--line);border-radius:4px;margin-top:4px}" +
    "#zsPick button{display:block;width:100%;text-align:left;background:none;border:0;border-bottom:1px solid var(--line);color:inherit;padding:5px 8px;cursor:pointer}" +
    "#zsPick button:hover{background:var(--line)}#zsPick .t{color:var(--dim);font-size:11px;font-family:Consolas,'DejaVu Sans Mono',monospace;display:block}";
  document.head.appendChild(st);
  const pick = document.getElementById("zsPick");
  const err = async r => { if (!r.ok) throw new Error((await r.text()).trim() || r.status) };

  // po imporcie: suwaki, przełączniki, przyciski segmentów i korektor pokazują nowe P.dsp; dźwięk dostaje nowe ustawienia
  function refresh() {
    document.querySelectorAll("[data-k]").forEach(el => { const k = el.dataset.k; if (P.dsp[k] === undefined) return; if (el.type === "checkbox") el.checked = !!P.dsp[k]; else el.value = P.dsp[k] });
    document.querySelectorAll("[data-seg]").forEach(el => el.querySelectorAll("button").forEach(b => b.classList.toggle("on", String(P.dsp[el.dataset.seg]) === b.dataset.v)));
    document.querySelectorAll("#eq input[data-eq]").forEach(x => { x.value = P.dsp.eqG[+x.dataset.eq] });
    save(); host.setDSP(dspParams()); dspLabels(); syncDock();
  }
  document.getElementById("zsExp").onclick = async () => {
    const opis = await new Promise(ok => askText(lx("zsOpisQ"), zsAutoOpis(), ok)); if (opis === null) return;
    try {
      const r = await fetch("/api/zestawy/zapisz?opis=" + encodeURIComponent(opis), { method: "POST", body: JSON.stringify(P.dsp) });
      if (r.status === 403) throw new Error(lx("zsRemote"));
      await err(r); const j = await r.json(); showToast(lx("zsSaved") + j.plik);
    } catch (e) { showToast(e.message) }
  };
  document.getElementById("zsImp").onclick = async () => {
    if (pick.style.display !== "none") { pick.style.display = "none"; return }
    try {
      const r = await fetch("/api/zestawy/lista"); await err(r); const l = await r.json();
      pick.innerHTML = l.length ? l.map(z => `<button data-f="${esc(z.plik)}">${esc(z.opis || z.plik)}<span class="t">${esc(z.utc || "")} · ${esc(z.plik)}</span></button>`).join("")
        : `<div class="mini" style="padding:6px">${esc(lx("zsNone"))}</div>`;
      pick.style.display = "";
    } catch (e) { showToast(e.message) }
  };
  pick.onclick = async e => {
    const b = e.target.closest("button[data-f]"); if (!b) return;
    try {
      const r = await fetch("/api/zestawy/plik/" + encodeURIComponent(b.dataset.f)); await err(r); const z = await r.json();
      if (z.typ !== "zestaw-audio") throw new Error(lx("zsBad")); // plik widma (zestaw-widma) nie trafi do audio
      const m = zsMerge(P.dsp, PD.dsp, z.dsp); if (!m.n) throw new Error(lx("zsBad"));
      P.dsp = m.dsp; refresh(); pick.style.display = "none"; showToast(lx("zsLoaded") + (z.opis || b.dataset.f));
    } catch (e) { showToast(e.message) }
  };
  document.getElementById("zsDir").onclick = async () => {
    try { const r = await fetch("/api/zestawy/folder", { method: "POST" }); if (r.status === 403) throw new Error(lx("zsRemote")); await err(r) } catch (e) { showToast(e.message) }
  };
});
