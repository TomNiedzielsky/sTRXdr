// SPDX-License-Identifier: GPL-3.0-only
// Poziom szumu widma przy nadawaniu (zgłoszenie Tomka 21.12): w czasie TX radio pokazuje w widmie co innego niż szum
// odbioru (odbiornik wyciszony albo własny sygnał). Gdy poziom szumu liczył się dalej, AUTO wodospadu i widma 3D
// rozjeżdżało się: przy PTT 3D robiło się bardzo jasne, a po puszczeniu PTT na wodospadzie zostawała gruba pozioma linia.
// txQuiet mówi „nie licz poziomów i nie dokładaj wierszy”: przez całe nadawanie i krótko po nim (radio wraca do odbioru).
const TXF_TAIL=600; // ms po końcu nadawania
// st = stan {t}, tx = czy teraz nadaje, now = ms. Zwraca true, gdy trwa nadawanie lub ogon po nim.
function txQuiet(st,tx,now){if(tx){st.t=now;return true}return st.t!=null&&now-st.t<TXF_TAIL}
if(typeof module!=="undefined")module.exports={txQuiet,TXF_TAIL};
