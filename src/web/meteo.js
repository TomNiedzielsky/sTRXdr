// SPDX-License-Identifier: GPL-3.0-only
// Zakładka METEO w EMISJE: mapy pogody i dalekopis pogodowy (odbiór: wxx.go). Klik w częstotliwość włącza moduł, stroi radio
// i wybiera dekoder. Tylko odbiór. Test: testdata/meteo_test.js.
"use strict";
// Częstotliwości przydzielone w kHz; radio w USB stoi niżej (mapy 1,9 kHz, dalekopis 1,5 kHz). [kHz, od, do] = godziny UTC, bez nich cała doba.
// Źródła: plan DWD (09.2023: dalekopis całą dobę); lista NWS (Boston, New Orleans, Point Reyes, Tokio); Northwood ze spisów nasłuchowców (04.2026).
const MT_ST=[
  {id:"dwdf",k:"fax",n:"Hamburg",c:"DE",f:[[3855],[7880],[13882.5]]},
  {id:"gya",k:"fax",n:"Northwood",c:"GB",f:[[2618.5,22,5],[4610],[8040],[11086.5,6,20]]},
  {id:"nmf",k:"fax",n:"Boston",c:"US",f:[[4235,2.5,10.65],[6340.5],[9110],[12750,14,22.65]]},
  {id:"nmg",k:"fax",n:"New Orleans",c:"US",f:[[4317.9],[8503.9],[12789.9],[17146.4,12,20.75]]},
  {id:"nmc",k:"fax",n:"Point Reyes",c:"US",f:[[4346,1.67,16.13],[8682],[12786],[17151.2],[22527,18.67,23.93]]},
  {id:"jmh",k:"fax",n:"Tokyo",c:"JP",f:[[3622.5],[7795],[13988.5]]},
  {id:"dwdt",k:"rtty",n:"Hamburg",c:"DE",f:[[147.3],[4583],[7646],[10100.8],[11039],[14467.3]]}];
const mtDial=(k,khz)=>Math.round(khz*1000)-(k==="rtty"?1500:1900);
const mtOnAir=(f,h)=>f.length<3||(f[1]<f[2]?h>=f[1]&&h<f[2]:h>=f[1]||h<f[2]);
const mtHM=h=>String(Math.floor(h)).padStart(2,"0")+":"+String(Math.round(h%1*60)).padStart(2,"0");
// mtFind: częstotliwość radia → [stacja, pozycja na liście]
const mtFind=hz=>{for(const s of MT_ST)for(const f of s.f)if(Math.abs(mtDial(s.k,f[0])-hz)<=100)return [s,f];return null};
if(typeof module!=="undefined")module.exports={MT_ST,mtDial,mtOnAir,mtHM,mtFind};
else if(!MODV)(()=>{
  Object.assign(T.pl,{mtFax:"Mapy pogody",mtTty:"Dalekopis pogodowy",mtPick:"wybierz stację",mtWait:"odbiór – czekam na sygnał",mtRx:"odbiór mapy, linia {n}",mtTx:"odbiór tekstu, jakość {q} %",
    mtEdge:"Lewy brzeg",mtEdgeT:"Gdy mapa zaczyna się w złym miejscu: naciśnij, a potem kliknij na mapie jej lewy brzeg. Mapy odbierane od początku ustawiają się same.",
    mtSl:"Pochylenie",mtSlT:"Gdy pionowe linie na mapie są pochylone. Ustawienie jest pamiętane.",mtSave:"Zapisz teraz",mtSaveT:"Całe mapy zapisują się same. Tym przyciskiem zapiszesz także fragment.",
    mtBig:"Powiększ",mtFold:"Folder z mapami",mtClr:"Wyczyść",mtOff:"teraz nie nadaje",mtAir:"nadaje {h} UTC",mtHint:"Na falach krótkich rano i wieczorem próbuj niższych częstotliwości, w dzień wyższych. Mapy idą z przerwami, według rozkładu stacji.",
    modeOnWx:"Moduł METEO włączony (tylko odbiór).",wx_err:"Mapa pogody:",wx_saved:"Zapisano mapę:"});
  Object.assign(T.en,{mtFax:"Weather maps",mtTty:"Weather teletype",mtPick:"choose a station",mtWait:"receiving – waiting for a signal",mtRx:"receiving a map, line {n}",mtTx:"receiving text, quality {q} %",
    mtEdge:"Left edge",mtEdgeT:"If the map starts in the wrong place: press this, then click its left edge on the map. Maps received from the beginning align themselves.",
    mtSl:"Slant",mtSlT:"Use when vertical lines on the map lean. The setting is remembered.",mtSave:"Save now",mtSaveT:"Complete maps are saved automatically. This button also saves a fragment.",
    mtBig:"Enlarge",mtFold:"Maps folder",mtClr:"Clear",mtOff:"not on the air now",mtAir:"on the air {h} UTC",mtHint:"On shortwave try lower frequencies in the morning and evening, higher ones by day. Maps are sent with breaks, following the station schedule.",
    modeOnWx:"METEO module on (receive only).",wx_err:"Weather map:",wx_saved:"Map saved:"});
  const W=1810,H=2400,cv=$("mtCv"),c=cv.getContext("2d"),view=$("mtView"),txt=$("mtTxt");cv.width=W;cv.height=H;
  let kind="fax",rows=0,q=0,edge=false,want=null,loading=false;
  const on=()=>v1.active==="wx";
  function size(n){rows=n;$("mtMap").style.aspectRatio=W+"/"+Math.max(1,n);chatEnd(view)}
  function line(y,b64){const s=atob(b64),im=c.createImageData(W,1);for(let x=0;x<W;x++){const v=s.charCodeAt(x);im.data[x*4]=im.data[x*4+1]=im.data[x*4+2]=v;im.data[x*4+3]=255}c.putImageData(im,0,y);size(y+1)}
  // cała bieżąca mapa z programu: okno otwarte w trakcie odbioru, zgubiona linia, zmiana brzegu lub pochylenia
  async function load(){if(loading)return;loading=true;try{const r=await fetch("/api/wx/now.png",{cache:"no-store"}),n=+r.headers.get("X-Rows")||0,im=await createImageBitmap(await r.blob());
    c.fillStyle="#fff";c.fillRect(0,0,W,H);if(n)c.drawImage(im,0,0);size(n)}catch(e){}loading=false}
  function setKind(k){kind=k;$("mtFaxBox").hidden=k!=="fax";txt.hidden=k!=="rtty";send({cmd:"wxKind",kind:k});send({cmd:"wxSlant",v:+P.mtSl||0})}
  function go(s,f){tuneTo(mtDial(s.k,f[0]),true);setKind(s.k);st()}
  function st(){tgl("mtOn",on());$("mtOn").textContent=lx(on()?"modOff":"modOn");const cur=mtFind(curVfo()),now=new Date(),h=now.getUTCHours()+now.getUTCMinutes()/60;
    $("mtSt").textContent=!on()?lx("sstvOff"):!cur?lx("mtPick"):kind==="rtty"?(q>.2?lx("mtTx").replace("{q}",Math.round(q*100)):lx("mtWait")):rows?lx("mtRx").replace("{n}",rows):lx("mtWait");
    tgl("mtEdge",edge);cv.style.cursor=edge?"crosshair":"";
    $("mtList").querySelectorAll("button[data-f]").forEach(b=>{const s=MT_ST[+b.dataset.s],f=s.f[+b.dataset.f],air=mtOnAir(f,h);b.classList.toggle("on",!!cur&&cur[1]===f);b.style.opacity=air?"":.5;
      b.title=(f.length<3?"":lx("mtAir").replace("{h}",mtHM(f[1])+"–"+mtHM(f[2]))+(air?"":" · "+lx("mtOff")))})}
  function list(){const num=k=>P.lang==="en"?String(k):String(k).replace(".",",");
    $("mtList").innerHTML=["fax","rtty"].map(k=>`<div class="lbl">${esc(lx(k==="fax"?"mtFax":"mtTty"))}${k==="fax"?` <button class="btn sm" id="mtInfo" title="${esc(lx("mpBtn"))}">i</button>`:""}</div>`+MT_ST.map((s,i)=>s.k!==k?"":`<div class="mtS"><span>${s.n} <small>${s.c}</small></span>${s.f.map((f,j)=>`<button class="btn sm tog mono" data-s="${i}" data-f="${j}">${num(f[0])}</button>`).join("")}</div>`).join("")).join("");st()}
  $("mtList").onclick=e=>{const b=e.target.closest("button");if(!b)return;if(b.id==="mtInfo"){mtPlan();return} // meteoplan.js
    if(!canTune()){showToast(L().cat_needed,true);return}
    const s=MT_ST[+b.dataset.s],f=s.f[+b.dataset.f];if(on())go(s,f);else{want=[s,f];send({cmd:"modeEnter",value:"wx"})}};
  $("mtOn").onclick=()=>{if(!canTune()){showToast(L().cat_needed,true);return}want=null;send({cmd:on()?"modeExit":"modeEnter",value:"wx"})};
  $("mtEdge").onclick=()=>{edge=!edge;st()};
  cv.onclick=e=>{if(!edge)return;const r=cv.getBoundingClientRect();edge=false;st();send({cmd:"wxShift",n:Math.round((e.clientX-r.left)/r.width*W)})};
  const sl=$("mtSl"),slV=()=>$("mtSlV").textContent=(+sl.value).toFixed(2);sl.value=+P.mtSl||0;slV();sl.oninput=slV;sl.onchange=()=>{P.mtSl=+sl.value;save();send({cmd:"wxSlant",v:P.mtSl})};
  $("mtSave").onclick=()=>send({cmd:"wxSave"});$("mtFold").onclick=()=>send({cmd:"wxFolder"});$("mtClr").onclick=()=>txt.textContent="";
  // powiększenie: ten sam obraz na całe okno programu
  const box=$("mtFaxBox"),home=box.parentNode,next=box.nextSibling,big=f=>{if(f===box.classList.contains("mtBig"))return;box.classList.toggle("mtBig",f);f?document.body.appendChild(box):home.insertBefore(box,next);tgl("mtBig",f);chatEnd(view,true)};
  $("mtBig").onclick=()=>big(!box.classList.contains("mtBig"));
  document.addEventListener("keydown",e=>{if(e.key==="Escape")big(false)});
  audioWf($("mtWf"),"wx",()=>kind==="rtty"?[{hz:1267,bw:16,col:"#ff4d3d"},{hz:1717,bw:16,col:"#4da3ff"}]:[{hz:1492,bw:16,col:"#4da3ff"},{hz:2292,bw:16,col:"#ff4d3d"}],()=>{},"");
  const on0=window.onMsg;window.onMsg=m=>{on0&&on0(m);switch(m.type){
    case "mode":if(m.active==="wx"){if(want)go(...want);else{const f=mtFind(curVfo());setKind(f?f[0].k:"fax")}want=null;load()}else big(false);st();break;
    case "wxStart":size(0);st();break;
    case "wxLine":if(m.y===rows)line(m.y,m.d);else load();st();break;
    case "wxImg":load();break;
    case "wxText":q=m.q||0;if(m.text){txt.textContent=(txt.textContent+m.text).slice(-40000);chatEnd(txt)}st();break}};
  (window.langHooks||[]).push(list);list();setInterval(()=>{if(paneVis("wx"))st()},1000);
  if(typeof applyLang==="function")applyLang();
})();
