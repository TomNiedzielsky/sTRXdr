// SPDX-License-Identifier: GPL-3.0-only
// 3.1.0: skala S-metra na „podłodze” widma 3D (opcja s3SmS). Widmo radia nie ma jednostek S (każde źródło ma własną
// skalę), więc skalę kalibrujemy prawdziwym S-metrem: gdy słuchamy stacji na VFO, porównujemy poziom widma w paśmie
// odbiornika z odczytem S-metra i dopasowujemy prostą dBm = a·poziom + b (z powolnym zapominaniem starych próbek).
// S-metr programu się nie zmienia – tylko z niego czytamy (ta sama przeliczka co smeter.js: S9 = 130, S9+60 = 255).
const S3SM_MARKS=[["S1",-121],["S3",-109],["S5",-97],["S7",-85],["S9",-73],["+20",-53],["+40",-33]];
function s3SmDbm(raw){return raw<=130?-127+54*raw/130:-73+(raw-130)/125*60}
// nowy stan kalibracji; lam = zapominanie (na próbkę), ~0,998 ≈ pamięć kilku minut przy kilku próbkach na sekundę
function s3SmNew(){return {n:0,w:0,sx:0,sy:0,sxx:0,sxy:0,lo:1e9,hi:-1e9}}
// próbka: lv = poziom widma w paśmie odbiornika (jednostki źródła), raw = S-metr 0…255
function s3SmAdd(c,lv,raw,lam){lam=lam||0.998;const y=s3SmDbm(raw);
  for(const k of ["w","sx","sy","sxx","sxy"])c[k]*=lam;
  c.w+=1;c.sx+=lv;c.sy+=y;c.sxx+=lv*lv;c.sxy+=lv*y;c.n++;c.lo=Math.min(c.lo,lv);c.hi=Math.max(c.hi,lv)}
// wynik {a,b} albo null, dopóki próbek za mało lub za mały rozrzut poziomów (np. tylko jedna stała stacja)
function s3SmFit(c){if(c.n<40||c.hi-c.lo<8)return null;const mx=c.sx/c.w,my=c.sy/c.w,vx=c.sxx/c.w-mx*mx;
  if(vx<4)return null;const a=(c.sxy/c.w-mx*my)/vx;if(!(a>0.05&&a<20))return null;return {a,b:my-a*mx}}
// poziom widma odpowiadający dBm (do położenia znaku S na głębi)
function s3SmLevel(fit,dbm){return (dbm-fit.b)/fit.a}
if(typeof module!=="undefined")module.exports={S3SM_MARKS,s3SmDbm,s3SmNew,s3SmAdd,s3SmFit,s3SmLevel};
