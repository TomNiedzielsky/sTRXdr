// SPDX-License-Identifier: GPL-3.0-only
// 3.1.0: skala S-metra na „podłodze” widma 3D (opcja s3SmS). 19.12 (decyzja Tomka): skala stała S1…S9+60 – nie zależy od
// poziomów widma (wcześniej kalibrowana S-metrem i skakała), a linia w wybranym kolorze pokazuje wskazanie S-metra programu.
// S-metr programu się nie zmienia – tylko z niego czytamy (ta sama przeliczka co smeter.js: S9 = 130, S9+60 = 255).
const S3SM_MARKS=[["S1",-121],["S3",-109],["S5",-97],["S7",-85],["S9",-73],["+20",-53],["+40",-33],["+60",-13]];
function s3SmDbm(raw){return raw<=130?-127+54*raw/130:-73+(raw-130)/125*60}
// 19.12 (prośba Tomka): bieżący odczyt S-metra radia jako tekst znacznika na skali: S0…S9, potem S9+dB
function s3SmText(raw){return raw<=130?"S"+Math.max(0,Math.round(raw/130*9)):"S9+"+Math.round((raw-130)/125*60)}
// 19.12 (decyzja Tomka): stała skala – głębokość 0…1 liniowo w dB od S1 (−121 dBm) do S9+60 (−13 dBm)
function s3SmDepth(dbm){return Math.min(1,Math.max(0,(dbm+121)/108))}
// 19.12 (Tomek: „skacze cały czas”): wskazanie jak wskazówka S-metra – szybko w górę, powoli w dół (raw/s)
function s3SmBall(prev,raw,dt,rel){rel=rel||40;if(prev==null||raw>=prev)return raw;return Math.max(raw,prev-rel*dt)}
if(typeof module!=="undefined")module.exports={S3SM_MARKS,s3SmDbm,s3SmText,s3SmDepth,s3SmBall};
