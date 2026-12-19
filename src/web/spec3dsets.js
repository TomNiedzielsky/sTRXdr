// SPDX-License-Identifier: GPL-3.0-only
"use strict";
// 3.2.0: zestawy ustawień widma 3D (okno „Regulacje 3D”): Zapisz / Wczytaj / Usuń, lista zapisanych w P.s3Sets.
// Zestaw zapamiętuje WSZYSTKIE ustawienia 3D (także schowane w oknie), więc wczytanie odtwarza dokładnie ten sam obraz.
// Gotowe zestawy (S3SETS0) są zawsze na liście i nie da się ich usunąć. „Zeruj” = wartości domyślne (S3D0).
const S3SETS0={
 // zestaw Tomka (SQ9TN) 19.12.2026 – „te ustawienia też fajne”
 "SQ9TN 19.12":{s3Depth:39,s3Persp:0.31,s3Cx:56,s3Cy:55,s3Row:0.5,s3Pt:1.06,s3Bri:1.6,s3Thr:27,s3Sig:2.3,s3Sm:0,s3Gap:3,s3Edge:2,
  s3Ttl:52,s3Rng:60,s3Up:0.01,s3Down:0.005,s3Glue:50,s3Grid:0,s3GridR:52,s3GridV:19,s3GridZ:3,s3GridX:3,s3Far:0,s3Mtn:0,s3Fr:10,
  s3VfoW:12,s3VfoA:35,s3VfoC:"#ff9a3c",s3VfoBw:"rx",s3VfoC2:"#ff4d3d",s3VfoR:"thin",s3Anch:"front",s3Scale:"fix",s3SmS:"off",s3SmC:"#5dff8a",s3SmHide:"on",s3VfoP:"plane",
  s3Lbl:"on",s3CxV:"fix",s3Drag:"on",s3Fx:"off"}};
// s3Snap: bieżące ustawienia 3D (klucze z tabeli domyślnych d0) – brak w P = wartość domyślna
function s3Snap(p,d0){const o={};for(const k in d0)o[k]=p[k]!==undefined?p[k]:d0[k];return o}
// s3Load: kopiuje do p tylko znane klucze (z d0) o tym samym typie; zwraca liczbę przepisanych
function s3Load(p,set,d0){let n=0;for(const k in set)if(k in d0&&typeof set[k]===typeof d0[k]){p[k]=set[k];n++}return n}
// s3SetNames: gotowe zestawy, potem zapisane przez użytkownika (alfabetycznie)
function s3SetNames(mine){return Object.keys(S3SETS0).concat(Object.keys(mine||{}).filter(k=>!(k in S3SETS0)).sort())}
if(typeof module!=="undefined")module.exports={S3SETS0,s3Snap,s3Load,s3SetNames};
