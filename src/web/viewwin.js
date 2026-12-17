// SPDX-License-Identifier: GPL-3.0-only
// Okno widoku widma (1.0.3). Bez przycięcia – dokładnie ta sama matematyka co 1.0.2 (nominalny span = span·k).
// „300k (z 500k)”: radio ma oficjalny span 500k (SS05 8), program pokazuje 300 kHz z nominalnego okna:
// FIX – od lewej krawędzi (3,5–3,8 MHz na 80 m), CENTER – środek. (CURSOR usunięty w 1.0.4.)
let CROP_HZ=300000;
function setCropHz(hz){const n=+hz||0;CROP_HZ=Math.max(50000,Math.min(500000,n))}
function viewWin(f,kax,crop,st){
  const span=f.end-f.start, nom=span*kax, nst=f.start+span*(1-kax)/2;
  if(!crop||nom<=CROP_HZ)return {s:nst,sp:nom};
  const off=f.fam===2?0:(nom-CROP_HZ)/2; // FIX: od lewej krawędzi; CENTER: środek
  return {s:nst+off,sp:CROP_HZ};
}
// 1.0.4: JEDNO mapowanie częstotliwość ↔ x dla znacznika VFO, krzyżyka i kliknięcia (widmo i wodospad).
// padL – lewy margines (oś poziomów), W – szerokość płótna (te same jednostki co padL).
function hzToX(hz,vs,span,padL,W){return padL+(hz-vs)/span*(W-padL)}
function xToHzV(x,vs,span,padL,W){return vs+(x-padL)/(W-padL)*span}
// Kropki Peak Hold: lista [bin (może być ułamkowy), wartość]. Zwykle co sk binów (jak 2.2.0, ~3 px).
// Sweep (3.0.4): ramka to schodki z ~75 pomiarów – kropka na środku każdego schodka;
// 3.0.5: między sąsiednimi kropkami jeszcze jedna – w połowie odległości, wartość = średnia obu.
function pkDots(v,sk,src){const out=[],n=v.length;
  if(src!=="sweep"){for(let i=0;i<n;i+=sk)out.push([i,v[i]]);return out}
  let p=null;
  for(let i=0;i<n;){let j=i;while(j+1<n&&v[j+1]===v[i])j++;const c=[(i+j)>>1,v[i]];
    if(p)out.push([(p[0]+c[0])/2,(p[1]+c[1])/2]);out.push(c);p=c;i=j+1}
  return out}
if(typeof module!=="undefined")module.exports={viewWin,CROP_HZ,setCropHz,hzToX,xToHzV,pkDots};
