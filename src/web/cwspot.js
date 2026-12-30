// SPDX-License-Identifier: GPL-3.0-only
// Podpowiedź znaku w czacie CW (pomysł Tomka 30.12): gdy odebrany znak jest niepewny („_RT_”, „RTUM7NY”), porównaj go ze znakami
// z klastra na tej częstotliwości i ze stacjami, które już tu słyszeliśmy; znak z podpowiedzi sprawdza QRZ / HamQTH.
// Podpowiedź jest osobną linią, a znak trafia do pola dopiero po kliknięciu. Od tej chwili program uzupełnia w rozmowie jego niepełny odbiór
// i zaznacza to (cwFix); zapisany tekst zostaje taki, jak odebrany.
"use strict";
{const CS=typeof require==="function"?require("./cwturns.js").CW_CODE:CW_CODE;
const code=s=>[...s].map(c=>CS[c]||"").join("");
// najwyżej jedna różnica (zgubiona, dodana albo zmieniona kropka / kreska)
function near1(a,b){if(a===b)return 0;if(Math.abs(a.length-b.length)>1)return 9;let i=0;while(i<a.length&&a[i]===b[i])i++;
  const r=a.length>b.length?[1,0]:a.length<b.length?[0,1]:[1,1];return a.slice(i+r[0])===b.slice(i+r[1])?1:9}
// „_” zastępuje 1–3 znaki; muszą zostać co najmniej 3 pewne
function holes(w,call){if(!w.includes("_")||w.replace(/_/g,"").length<3)return false;
  return new RegExp("^"+w.split("_").map(x=>x.replace(/\//g,"\\/")).join("[A-Z0-9\\/]{1,3}")+"$").test(call)}
// jak dobrze znak call pasuje do tekstu: 0 = te same kropki i kreski (tylko źle podzielone), 1 = jedna różnica, 2 = brak znaków („_”), 9 = nie pasuje
function cwSpotFit(text,call){const ws=text.toUpperCase().split(/\s+/).filter(Boolean).slice(-40);
  if(!/^[A-Z0-9\/]{4,12}$/.test(call)||ws.includes(call))return 9; // odebrany poprawnie – nie ma czego podpowiadać
  const want=code(call);let best=9;
  for(let i=0;i<ws.length;i++)for(let j=i;j<Math.min(ws.length,i+3);j++){const t=ws.slice(i,j+1).join("");if(t.length<3||t.length>24)continue;
    for(let a=0;a<t.length;a++)for(let b=a+2;b<=Math.min(t.length,a+call.length+4);b++){const p=t.slice(a,b);
      if(p.includes("_")){if(holes(p,call))best=Math.min(best,2);continue}
      const d=near1(code(p),want);
      if(d===0||(d===1&&a===0&&b===t.length&&want.length>=14&&!(p.length===call.length&&ws.filter(x=>x===p).length>1)))best=Math.min(best,d)}} // jedna różnica: tylko całe słowa; ten sam inny znak dwa razy = tak nadaje
  return best}
// cands: [{call,f,src}]; zwraca najlepszego (dopasowanie, potem odległość od częstotliwości) albo null
function cwSpotPick(text,cands,freq,my){let r=null;
  for(const c of cands){const df=Math.abs(c.f-freq);if(df>CWSPOT_HZ||c.call===my)continue;const d=cwSpotFit(text,c.call);
    if(d<9&&(!r||d<r.d||(d===r.d&&df<r.df)))r={call:c.call,f:c.f,src:c.src,d,df}}
  return r}
// niepełny znak zatwierdzonego korespondenta: bez jednej litery / cyfry, z „_” zamiast niej, źle podzielony („RTUM7NY”) albo rozbity na słowa
const FIXNOT=/^(CQ|DE|KN|BK|SK|AR|TU|UR|ES|5NN|599|73|88|TEST|QRZ|RST|QTH|NAME)$/;
function broken(w,call){if(w===call||w.length<3||FIXNOT.test(w))return false;
  if(w.includes("_"))return w.split("_").length===2&&w.length>=call.length-1&&new RegExp("^"+w.replace(/\//g,"\\/").replace("_","[A-Z0-9]{1,2}")+"$").test(call);
  if(w.length===call.length-1)for(let i=0;i<call.length;i++)if(call.slice(0,i)+call.slice(i+1)===w)return true;
  return code(w)===code(call)}
// cwFix: uzupełnia te znaki; zwraca {t: tekst ze znakiem \u0001 przed uzupełnionym, got: co naprawdę odebrano}. Słowa jeszcze odbieranego (bez spacji za nim) nie rusza.
function cwFix(t,call,my){const got=[];if(!call||call.length<4||call===my)return {t,got};
  const p=t.split(/(\s+)/),n=p.length;let out="";
  for(let i=0;i<n;i+=2){let k=-1;
    if(p[i]&&p[i]!==my)for(const j of [i,i+2,i+4])if(j+1<n&&p[j]){const w=p.slice(i,j+1).filter((_,x)=>x%2===0);
      if(j===i?broken(w[0],call):w.join("")===call&&!w.some(x=>FIXNOT.test(x))){k=j;got.push(w.join(" "));break}}
    if(k>=0){out+="\u0001"+call+(p[k+1]||"");i=k}else out+=p[i]+(p[i+1]||"")}
  return {t:out,got}}
// HTML dymka: uzupełniony znak zaznaczony, w dymku to, co odebrano
function cwFixHtml(h,got,lab,esc){let i=0;return h.replace(/\u0001(<span class="call)?/g,(_,s)=>{const g=esc(lab+" "+got[i++]);return s?"<span title='"+g.replace(/'/g,"’")+"' class=\"call fix":""})}
const CWSPOT_HZ=400,CWSPOT_MS=30*60e3;
if(typeof module!=="undefined")module.exports={cwSpotFit,cwSpotPick,cwFix,cwFixHtml};
else{
  const known={}; // znak → odpowiedź QRZ / HamQTH; null = zapytane
  const html=r=>{const i=known[r.call],who=i&&[String(i.name||"").split(" ")[0],i.country].filter(Boolean).join(", ");
    return `<div class="cwspot">${esc(lx("cwSpot"))} <span class="call" data-c="${esc(r.call)}">${esc(r.call)}</span>? <small>${esc(r.src==="dx"?lx("cwSpotDx")+" "+(r.f/1000).toFixed(1):lx("cwSpotHeard"))}${i?" · "+esc(String(i.source).toUpperCase())+" ✓"+(who?" "+esc(who):""):""}</small></div>`};
  window.cwFixUpd=(b,my)=>{const r=cwFix(b._t,cwPartner(),my);b._f=r.t.replace(/\u0001/g,"");return cwFixHtml(cwFmt(r.t),r.got,lx("cwFixT"),esc)};
  // linia do okienka odbioru (v1.js cwTurnUpd)
  window.cwSpotHtml=b=>{if(P.cwHintsOn===false)return "";const f=curVfo(),now=spotNow||Date.now();if(!f)return "";
    const c=spots.filter(s=>(s.md==="CW"||!s.md)&&now-s.t<CWSPOT_MS&&Math.abs(s.f-f)<=CWSPOT_HZ).map(s=>({call:s.c,f:s.f,src:"dx"}));
    for(const e of cwEs)if(e!==b._e&&e.k==="rx"&&e.fr&&!e.g&&Date.now()-e.ts<CWSPOT_MS&&Math.abs((e.f||0)-f)<=CWSPOT_HZ)c.push({call:e.fr,f:e.f,src:"rx"});
    const r=cwSpotPick(b._f||b._t,c,f,myCall()||"");b._sp=r;if(!r)return "";
    if(!(r.call in known)){known[r.call]=null;send({cmd:"lookup",value:r.call})} // raz na znak (darmowe QRZ ma 100 zapytań dziennie)
    return html(r)};
  // odpowiedź wyszukiwania: dopisz potwierdzenie do widocznych podpowiedzi
  window.cwSpotLk=i=>{if(!i||!(i.call in known)||!i.source||i.source==="cty")return;known[i.call]=i;
    for(const el of document.querySelectorAll("#cwChat .cwmsg"))if(el._sp&&el._sp.call===i.call){const d=el.querySelector(".cwspot");if(d)d.outerHTML=html(el._sp)}};
  Object.assign(T.pl,{cwSpot:"może:",cwSpotDx:"klaster",cwSpotHeard:"słyszany tu wcześniej",cwFixT:"uzupełniony, odebrano:"});
  Object.assign(T.en,{cwSpot:"maybe:",cwSpotDx:"cluster",cwSpotHeard:"heard here before",cwFixT:"completed, received:"});
}}
