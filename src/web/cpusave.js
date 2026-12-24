// SPDX-License-Identifier: GPL-3.0-only
// „Oszczędzaj procesor” (P.cpuSave, Ustawienia → Wygląd, domyślnie wł.): widmo, wodospad, 3D, S-metr i wykres czarnej
// skrzynki rysują się najwyżej ok. 30 razy na sekundę zamiast przy każdym odświeżeniu monitora (60, 144…).
// Poświata linii widma (P.glow) to osobna opcja, domyślnie wyłączona.
// Dźwięk, CAT, PTT (też pedał w padLoop) i odbiór danych bez zmian. Test: testdata/cpusave_test.js.
"use strict";
const CPU_MS = 30; // odstęp z zapasem na nierówne klatki: monitor 60 Hz → co druga klatka (30/s), 144 Hz → co piąta (29/s)
// cpuGate: czy pominąć klatkę o czasie t; wszystkie pętle dostają w jednej klatce ten sam czas, więc i tę samą odpowiedź.
function cpuGate(on) {
  let last = -1e9;
  return (t) => {
    if (!on() || t === last) return false;
    if (t > last && t - last < CPU_MS) return true;
    last = t; return false;
  };
}
if (typeof module !== "undefined") module.exports = { cpuGate };
if (typeof document !== "undefined") {
  Object.assign(T.pl,{cpuSave:"Oszczędzaj procesor",cpuSaveD:"(obraz ok. 30 razy na sekundę zamiast 60 i więcej, dźwięk i radio bez zmian)"});
  Object.assign(T.en,{cpuSave:"Save CPU",cpuSaveD:"(picture about 30 times per second instead of 60 or more, audio and radio unchanged)"});
  window.cpuSkip = cpuGate(() => !!P.cpuSave);
  const c = $("cpuSave");
  const eco = () => { c.checked = !!P.cpuSave; document.body.classList.toggle("cpusave", !!P.cpuSave) }; // klasa: bez animacji pasków (v1.css)
  eco();
  c.onchange = () => { P.cpuSave = c.checked; save(); eco() };
  { const o = window.applyThemeMix; window.applyThemeMix = function () { o(); eco() } } // ustawienia wczytane z programu
}
