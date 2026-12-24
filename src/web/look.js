// SPDX-License-Identifier: GPL-3.0-only
// 2.2.0: Ustawienia → Wygląd – jasność ciemny↔jasny z kolorem bazowym, kolor akcentu, tło widma i wodospadu,
// „Zeruj wygląd”; w pasku widma (przy Wodospadzie) kolor Peak Hold i rysowanie linią albo kropkami.
Object.assign(T.pl,{tLook:"Wygląd",lkMix:"Jasność (ciemny ↔ jasny)",lkBase:"Kolor bazowy tła",lkAcc:"Kolor akcentu",lkBg:"Tło widma i wodospadu",lkTxt:"Kolor czcionki",langT:"Język interfejsu",lkReset:"Zeruj wygląd",
 lkHint:"Kolor bazowy delikatnie barwi tła paneli (tekst zawsze czytelny – program sam dobiera jasny albo ciemny napis). Akcent: cyfry LCD, napisy i wskaźniki. Własny kolor: kwadrat z paletą na końcu rzędu.",
 lkDef:"domyślny",pkLine:"linia",pkDots:"kropki",lkResetOk:"Przywrócono domyślny wygląd"});
Object.assign(T.en,{tLook:"Appearance",lkMix:"Brightness (dark ↔ light)",lkBase:"Base background colour",lkAcc:"Accent colour",lkBg:"Spectrum and waterfall background",lkTxt:"Font colour",langT:"Interface language",lkReset:"Reset appearance",
 lkHint:"The base colour gently tints the panel backgrounds (text always stays readable – the program picks light or dark lettering). Accent: LCD digits, labels and indicators. Custom colour: the palette square at the end of the row.",
 lkDef:"default",pkLine:"line",pkDots:"dots",lkResetOk:"Default appearance restored"});
const LOOK={
 base:["","#3a2a18","#1e2a38","#1c2e22","#3a1a1e","#2a2140","#2e2e2e"],
 acc:["","#e8c35a","#7dff5a","#38e8ff","#6aa8ff","#ff6b5a","#c39bff","#f2eee6"],
 bg:["","#000000","#14161a","#061226","#04140c","#1a0608","#120a1e"],
 txt:["","#ffffff","#f2eee6","#ffd9a0","#c8f7c0","#bfeaff","#ffc6c0","#e0d0ff","#c8c8c8"], // 2.2.2: kolor czcionki (--txt)
 pk:["#38e8ff","#ff4fd8","#ffffff","#7dff5a","#ffe34d","#ff9a3c","#ff4d4d","#4d9dff","#b48cff"]};
const LOOKDEF={themeMix:0,lookBase:"",lookAcc:"",lookBg:"",lookTxt:"",pkCol:"#38e8ff",pkStyle:"line",palette:"sdr",glow:false,smStyle:1,vfoSz:28}; // vfoSz: vfosize.js (VFO_SZ_DEF)
for(const k of ["lookBase","lookAcc","lookBg","lookTxt","pkStyle"])if(P[k]==null)P[k]=LOOKDEF[k];
function lookApply(){const st=document.documentElement.style,t=window.themeMix||0,light=document.documentElement.dataset.theme==="light";
  if(P.lookBase)for(const k of ["bg","panel","panel2","line","btn","lcd"])st.setProperty("--"+k,thMix(thMix(THV[k][0],THV[k][1],t),P.lookBase,light?.10:.18));
  if(P.lookAcc){const a=light?thMix(P.lookAcc,"#000000",.45):P.lookAcc;st.setProperty("--amber",a);st.setProperty("--lcdtxt",a)}
  if(P.lookTxt)st.setProperty("--txt",light?thMix(P.lookTxt,"#000000",.6):P.lookTxt); // jasny motyw: przyciemniony, żeby był czytelny
  if(P.lookBg){st.setProperty("--specbg1",P.lookBg);st.setProperty("--specbg2",thMix(P.lookBg,light?"#000000":"#ffffff",.04))}
  readCss();const m=$("lookMix");if(m)m.value=Math.round(t*100);lookSw()}
{const orig=applyThemeMix;window.applyThemeMix=function(){orig();lookApply()}}
function lookSet(k,v){P[k]=v;save();applyThemeMix();if(k==="lookBg"){buildLUT();recolorRing()}}
function swRow(id,list,key,custom){const el=$(id);if(!el)return;el.innerHTML="";
  for(const c of list){const b=document.createElement("button");b.className="sw"+(c?"":" def");b.dataset.v=c;b.style.background=c||"transparent";b.title=c||lx("lkDef");b.onclick=()=>lookSet(key,c);el.appendChild(b)}
  if(custom){const i=document.createElement("input");i.type="color";i.className="swc";i.value=P[key]||"#808080";i.oninput=()=>lookSet(key,i.value);el.appendChild(i)}}
function lookSw(){for(const [id,key] of [["lookBaseSw","lookBase"],["lookAccSw","lookAcc"],["lookBgSw","lookBg"],["lookTxtSw","lookTxt"],["pkSw","pkCol"]]){const el=$(id);if(el)el.querySelectorAll(".sw").forEach(b=>b.classList.toggle("on",b.dataset.v===(P[key]||"")))}
  document.querySelectorAll("#pkStyleSeg button").forEach(b=>b.classList.toggle("on",b.dataset.v===(P.pkStyle||"line")))}
swRow("lookBaseSw",LOOK.base,"lookBase",true);swRow("lookAccSw",LOOK.acc,"lookAcc",true);swRow("lookBgSw",LOOK.bg,"lookBg",true);swRow("lookTxtSw",LOOK.txt,"lookTxt",true);
// Peak Hold: kolory + linia/kropki w pasku widma przy Wodospadzie (3.0.5, index.html #pkSw/#pkStyleSeg)
swRow("pkSw",LOOK.pk,"pkCol",false);
if($("pkSw"))$("pkSw").addEventListener("click",()=>lookSw());
if($("pkStyleSeg"))$("pkStyleSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(b){P.pkStyle=b.dataset.v;save();lookSw()}});
if($("lookMix")){$("lookMix").addEventListener("input",e=>{P.themeMix=+e.target.value;applyThemeMix()});$("lookMix").addEventListener("change",()=>save())}
if($("lookReset"))$("lookReset").onclick=()=>{Object.assign(P,JSON.parse(JSON.stringify(LOOKDEF)));save();applyThemeMix();buildLUT();recolorRing();
  if($("palSel"))$("palSel").value=P.palette;if(typeof fillDisp==="function")fillDisp();showToast(lx("lkResetOk"))};
applyThemeMix();if(P.lookBg){buildLUT()}

// 2.2.0: okno Ustawień – zapamiętany rozmiar po rozciągnięciu za narożnik (P.setWH)
{const mb=document.querySelector("#modal>.mbox");if(mb){if(Array.isArray(P.setWH)){mb.style.width=P.setWH[0]+"px";mb.style.height=P.setWH[1]+"px"}
  // rozmiar z samego stylu (jednostki CSS): zapisuje się też po szybkim zamknięciu i nie maleje przy pomniejszonym programie
  let t=0;new ResizeObserver(()=>{clearTimeout(t);t=setTimeout(()=>{const w=Math.round(parseFloat(mb.style.width)),h=Math.round(parseFloat(mb.style.height));
    if(!(w>100&&h>100)||P.setWH&&P.setWH[0]===w&&P.setWH[1]===h)return;P.setWH=[w,h];save()},200)}).observe(mb)}}
