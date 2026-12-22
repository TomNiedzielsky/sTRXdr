// SPDX-License-Identifier: GPL-3.0-only
"use strict";
// 3.2.0: zestawy ustawień widma 3D (okno „Regulacje 3D”): Zapisz / Wczytaj / Usuń, lista zapisanych w P.s3Sets.
// Zestaw zapamiętuje WSZYSTKIE ustawienia 3D (także schowane w oknie), więc wczytanie odtwarza dokładnie ten sam obraz.
// Gotowe zestawy (S3SETS0) są zawsze na liście i nie da się ich usunąć. „Zeruj” = wartości domyślne (S3D0).
// Gotowe zestawy 21.12 (prośba Tomka: 4 przykładowe, żeby przy przełączaniu widać było zasadę działania). Zapisane jako
// różnica względem wartości domyślnych – przy wczytaniu reszta wraca do domyślnych (s3Full), więc obraz zawsze ten sam.
const S3SETS0={
 calm:{s3Scale:"hold",s3Glue:60,s3Ttl:60,s3VfoBw:"slab"},
 tunnel:{s3Scale:"hold",s3Depth:85,s3Persp:0.5,s3Cy:-10,s3CxV:"vfo",s3Grid:35,s3GridR:30,s3GridV:40,s3GridZ:6,s3SmS:"on",s3VfoBw:"rx",s3Fx:"ice"},
 flight:{s3Scale:"hold",s3Depth:60,s3Persp:0.35,s3Cy:-60,s3CxV:"fix",s3Cx:50,s3Mtn:30,s3Far:50,s3Pt:1.6,s3Graph:"off",s3VfoF:"on",s3Fx:"fire"},
 busy:{s3Scale:"fix",s3Rng:40,s3Depth:40,s3Thr:15,s3Ttl:10,s3Glue:0,s3Up:0.2,s3Down:0.1,s3Pt:1,s3VfoBw:"line",s3VfoW:3,s3VfoA:70,s3Lbl:"on",s3Fx:"spark"},
 // zestaw Tomka (SQ9TN) 19.12.2026 – „te ustawienia też fajne”
 "SQ9TN 19.12":{s3Depth:39,s3Persp:0.31,s3Cx:56,s3Cy:55,s3Row:0.5,s3Pt:1.06,s3Bri:1.6,s3Thr:27,s3Sig:2.3,s3Sm:0,s3Gap:3,s3Edge:2,
  s3Ttl:52,s3Rng:60,s3Up:0.01,s3Down:0.005,s3Glue:50,s3Grid:0,s3GridR:52,s3GridV:19,s3GridZ:3,s3GridX:3,s3Far:0,s3Mtn:0,s3Fr:10,
  s3VfoW:12,s3VfoA:35,s3VfoC:"#ff9a3c",s3VfoBw:"rx",s3VfoC2:"#ff4d3d",s3VfoR:"thin",s3Anch:"front",s3Scale:"fix",s3SmS:"off",s3SmC:"#5dff8a",s3SmHide:"on",s3VfoP:"plane",
  s3Lbl:"on",s3CxV:"fix",s3Drag:"on",s3Fx:"off"}};
// nazwy (n/ne) i opisy (o/oe) gotowych zestawów PL/EN; zestaw bez wpisu (SQ9TN 19.12) = nazwa z klucza
const S3SETSN={
 calm:{n:"Spokojna fonia",ne:"Calm phone",o:"SSB: AUTO-HOLD przez 10 s mierzy pasmo i trzyma każdą wstęgę na jej głębokości; sklejanie łata przerwy w mowie. Najsilniejsza stacja z przodu.",oe:"SSB: AUTO-HOLD measures the band for 10 s and holds every signal at its depth; joining bridges speech gaps. Strongest station in front."},
 tunnel:{n:"Tunel DX",ne:"DX tunnel",o:"Mocna perspektywa i siatka w głąb – jak patrzenie w tunel. Skala S z boku: słabe DX daleko w głębi, mocne stacje blisko.",oe:"Strong perspective and a grid in depth – like looking into a tunnel. S scale at the side: weak DX far away, strong stations close."},
 flight:{n:"Lot nad pasmem",ne:"Flight over the band",o:"Widok z góry: siła stacji to też wysokość „gór”, dalsze punkty mniejsze. Bez górnego wykresu – całe okno na 3D, częstotliwość nad VFO.",oe:"View from above: station strength is also the height of the “mountains”, far points smaller. No top graph – the whole window is 3D, frequency above VFO."},
 busy:{n:"Gęste pasmo",ne:"Busy band",o:"Zawody, CW, FT8: skala stała, krótka pamięć, bez sklejania – każda stacja osobno i od razu, cienka kreska VFO, znaki Clustera przy wstęgach.",oe:"Contests, CW, FT8: fixed scale, short memory, no joining – every station separate and instant, thin VFO line, Cluster calls at signals."}};
// s3SetLabel: nazwa zestawu do listy; s3SetDesc: opis (pusty dla zestawów bez opisu)
function s3SetLabel(k,pl){const n=S3SETSN[k];return n?(pl?n.n:n.ne):k}
function s3SetDesc(k,pl){const n=S3SETSN[k];return n?(pl?n.o:n.oe):""}
// s3Full: zestaw gotowy = wartości domyślne + różnica, bez koloru VFO (22.12: kolor wybrany przez użytkownika zostaje – pytanie Tomka
// „czemu te kolory się zmieniają”); zestaw użytkownika bez zmian, z kolorem
function s3Full(k,set,d0){if(!(k in S3SETS0))return set;const o=Object.assign({},d0,set);delete o.s3VfoC;return o}
// s3Snap: bieżące ustawienia 3D (klucze z tabeli domyślnych d0) – brak w P = wartość domyślna
function s3Snap(p,d0){const o={};for(const k in d0)o[k]=p[k]!==undefined?p[k]:d0[k];return o}
// s3Load: kopiuje do p tylko znane klucze (z d0) o tym samym typie; zwraca liczbę przepisanych
function s3Load(p,set,d0){let n=0;for(const k in set)if(k in d0&&typeof set[k]===typeof d0[k]){p[k]=set[k];n++}return n}
// s3SetNames: gotowe zestawy, potem zapisane przez użytkownika (alfabetycznie)
function s3SetNames(mine){return Object.keys(S3SETS0).concat(Object.keys(mine||{}).filter(k=>!(k in S3SETS0)).sort())}
if(typeof module!=="undefined")module.exports={S3SETS0,S3SETSN,s3Snap,s3Load,s3SetNames,s3SetLabel,s3SetDesc,s3Full};
