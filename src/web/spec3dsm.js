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
// 19.12 (prośba Tomka, opcja s3SmHide, domyślnie wł.): linia S-metra chowa się tylko tam, gdzie przecina wstęgę
// bliższą widzowi (mocniejszą) niż sama linia. kAt(x) = głębokość wstęgi pod x (−1 = brak), k = głębokość linii.
// Wynik: widoczne odcinki [[x0,x1],…] od x0 do x1 co step.
function s3SmVis(x0,x1,step,kAt,k){const seg=[];let a=null,x=x0;
  for(;x<=x1;x+=step){const hid=kAt(x)>k;if(!hid&&a===null)a=x;else if(hid&&a!==null){seg.push([a,x]);a=null}}
  if(a!==null)seg.push([a,x1]);return seg}
// Czy punkt linii (x, y na płaszczyźnie odniesienia, głębokość k) zasłania płaska wstęga bliżej widza? Wstęga na głębokości kr
// zasłania go, gdy w miejscu płaszczyzny, które rzut przenosi w ten sam punkt ekranu (s3Proj), leży wstęga o głębokości ≈ kr.
// Sprawdzamy n warstw od przodu (kmax) do linii. zAt(x,y) = głębokość wstęgi (−1 = brak). Wynik: głębokość zasłaniającej albo −1.
function s3SmOcc(x,y,k,kmax,cx,cy,A,zAt,n){n=n||16;const sk=A/(1-k),dk=(kmax-k)/n;if(dk<=0)return -1;
  for(let i=n;i>=1;i--){const kr=k+dk*i,f=sk*(1-kr)/A,d=zAt(cx+(x-cx)*f,cy+(y-cy)*f);if(d>k&&Math.abs(d-kr)<=dk)return d}
  return -1}
if(typeof module!=="undefined")module.exports={S3SM_MARKS,s3SmDbm,s3SmText,s3SmDepth,s3SmBall,s3SmVis,s3SmOcc};
