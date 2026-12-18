// SPDX-License-Identifier: GPL-3.0-only
// Czarna skrzynka (3.1.x): odsłuch ostatnich 60 s odbioru bez dźwięku na żywo, pasek czasu (klik = odtwórz od miejsca,
// przeciągnięcie = zaznacz fragment), zwolnienie 0,75×, pętla, ■ LIVE, „Zabezpiecz” = nagranie na stałej liście z opisem
// (data i godzina UTC wpisane automatycznie). Serwer: blackbox.go (/api/bb/…) i audio.go (/api/blackbox.wav).
// Bezpieczeństwo: PTT (dowolne) albo wyłączenie odbioru audio natychmiast kończy odtwarzanie i wraca na żywo.
// Odtwarzanie idzie tylko do wyjścia odbioru PC (głośniki), nigdy do radia.
"use strict";
const BB_SEC=60,BB_SR=16000,BB_ENV=600;

// pasek = zawsze 60 s, prawa krawędź = koniec migawki o długości d s (krótsza migawka zaraz po starcie: z lewej pusto)
const bbF2S=(f,d)=>Math.max(0,Math.min(d,f*BB_SEC-(BB_SEC-d))); // ułamek szerokości → sekunda migawki
const bbS2F=(t,d)=>(t+BB_SEC-d)/BB_SEC;                          // sekunda migawki → ułamek szerokości
// zaznaczenie: ułamki szerokości f0, f1 (kolejność dowolna) → sekundy migawki
function bbSel(f0,f1,d){return {a:bbF2S(Math.min(f0,f1),d),b:bbF2S(Math.max(f0,f1),d)}}
// opis z automatu: „2026-12-18 19:42:05 UTC · 14.205 MHz USB”
function bbDescAuto(d,fa,md){const p=n=>String(n).padStart(2,"0");
  let s=`${d.getUTCFullYear()}-${p(d.getUTCMonth()+1)}-${p(d.getUTCDate())} ${p(d.getUTCHours())}:${p(d.getUTCMinutes())}:${p(d.getUTCSeconds())} UTC`;
  if(fa>0)s+=` · ${(fa/1e6).toFixed(3)} MHz${md?" "+md:""}`;return s}
// krok odtwarzania: "stop" (koniec / PTT / brak odbioru), "loop" (od początku fragmentu) albo "" (gra dalej)
function bbStep(s){if(s.ptt||!s.rxOn)return "stop";if(s.ended||s.pos>=s.b-0.02)return s.loop?"loop":"stop";return ""}
// kształt dźwięku jak w blackbox.go (bbEnvelope): szczyt w dB −60…0 → 0…255, krótszy bufor dosunięty do prawej
function bbEnv(pcm,total,n){const out=new Uint8Array(n),off=total-pcm.length;
  for(let i=0;i<n;i++){let a=Math.floor(i*total/n)-off,b=Math.floor((i+1)*total/n)-off;if(b<=0)continue;if(a<0)a=0;if(b>pcm.length)b=pcm.length;
    let pk=0;for(let j=a;j<b;j++){const x=Math.abs(pcm[j]);if(x>pk)pk=x}
    if(pk)out[i]=Math.max(0,Math.min(255,Math.round((20*Math.log10(pk/32768)+60)/60*255)))}
  return out}
// WAV 16 kHz mono ↔ próbki
function bbWav(pcm){const n=pcm.length,b=new Uint8Array(44+2*n),v=new DataView(b.buffer);const s=(o,t)=>{for(let i=0;i<t.length;i++)b[o+i]=t.charCodeAt(i)};
  s(0,"RIFF");v.setUint32(4,36+2*n,true);s(8,"WAVEfmt ");v.setUint32(16,16,true);v.setUint16(20,1,true);v.setUint16(22,1,true);
  v.setUint32(24,BB_SR,true);v.setUint32(28,2*BB_SR,true);v.setUint16(32,2,true);v.setUint16(34,16,true);s(36,"data");v.setUint32(40,2*n,true);
  for(let i=0;i<n;i++)v.setInt16(44+2*i,pcm[i],true);return b}
function bbPcm(buf){const v=new DataView(buf);if(buf.byteLength<44)return new Int16Array(0);const n=Math.min(v.getUint32(40,true),buf.byteLength-44)>>1,o=new Int16Array(n);
  for(let i=0;i<n;i++)o[i]=v.getInt16(44+2*i,true);return o}
const bbFmtT=s=>{s=Math.round(s);return Math.floor(s/60)+":"+String(s%60).padStart(2,"0")};

if(typeof module!=="undefined")module.exports={bbSel,bbF2S,bbS2F,bbDescAuto,bbStep,bbEnv,bbWav,bbPcm,BB_SEC};
else window.addEventListener("DOMContentLoaded",()=>{
  if(typeof MODV!=="undefined"&&MODV)return; // okno modułu nie ma dźwięku
  Object.assign(T.pl,{bbL:"Czarna skrzynka",bbLive:"■ LIVE",bbLiveT:"Wróć do odbioru na żywo",bbBackT:"Odsłuchaj ostatnie sekundy (odbiór na żywo wyciszony)",
    bbKeep:"🔒 Zabezpiecz",bbKeepT:"Zachowaj nagranie na liście z opisem (zaznaczony fragment albo ostatnie 60 s)",bbOpenT:"Czarna skrzynka: pasek 60 s i zabezpieczone nagrania",
    bbSlowT:"Zwolnij do 0,75× (ta sama wysokość głosu)",bbLoopT:"Odtwarzaj w pętli",bbSave60:"💾 60 s",bbSave60T:"Zapisz ostatnie 60 s do pliku WAV w folderze nagrań",
    bbHint:"Kliknij pasek – odtwórz od tego miejsca. Przeciągnij – zaznacz fragment.",bbNow:"na żywo",bbFrozen:"zatrzymane",bbPlaying:"odtwarzam",
    bbList:"Zabezpieczone nagrania",bbNone:"Brak zabezpieczonych nagrań.",bbDescPh:"opis – np. znak, co powiedział",bbDl:"Pobierz plik WAV",
    bbDel:"Usuń nagranie",bbDelQ:"Usunąć to nagranie na stałe?",bbKept:"Nagranie zabezpieczone – dopisz opis",bbEmpty:"Czarna skrzynka jest pusta – włącz odbiór audio",
    bbStopPtt:"Czarna skrzynka: nadawanie – powrót na żywo",bbBackLive:"Czarna skrzynka: na żywo",bbPlayT:"Odtwórz"});
  Object.assign(T.en,{bbL:"Black box",bbLive:"■ LIVE",bbLiveT:"Back to live receive",bbBackT:"Replay the last seconds (live receive muted)",
    bbKeep:"🔒 Keep",bbKeepT:"Keep the recording on the list with a description (selected part or the last 60 s)",bbOpenT:"Black box: 60 s strip and kept recordings",
    bbSlowT:"Slow down to 0.75× (same voice pitch)",bbLoopT:"Play in a loop",bbSave60:"💾 60 s",bbSave60T:"Save the last 60 s to a WAV file in the recordings folder",
    bbHint:"Click the strip to play from that point. Drag to select a part.",bbNow:"live",bbFrozen:"frozen",bbPlaying:"playing",
    bbList:"Kept recordings",bbNone:"No kept recordings.",bbDescPh:"description – e.g. callsign, what was said",bbDl:"Download WAV file",
    bbDel:"Delete recording",bbDelQ:"Delete this recording permanently?",bbKept:"Recording kept – add a description",bbEmpty:"The black box is empty – start audio receive",
    bbStopPtt:"Black box: transmitting – back to live",bbBackLive:"Black box: live",bbPlayT:"Play"});

  const st=document.createElement("style");
  st.textContent="#bbWin{position:fixed;right:16px;bottom:150px;z-index:60;width:560px;max-height:calc(100vh - 170px);overflow-y:auto;background:var(--panel);border:1px solid var(--line);border-radius:8px;padding:8px 10px;box-shadow:0 6px 24px #0008}"+
   "#bbWin .hd{display:flex;align-items:center;gap:6px;cursor:move;margin-bottom:6px;font-weight:bold}#bbWin .hd span{flex:1}"+
   "#bbWin .bar{display:flex;gap:4px;flex-wrap:wrap;margin-bottom:6px}#bbCv{width:100%;height:72px;display:block;background:var(--lcd);border:1px solid var(--line);border-radius:4px;cursor:crosshair}"+
   "#bbWin .ax{display:flex;justify-content:space-between;color:var(--dim);font-size:11px;margin:2px 0 4px}#bbWin .ax b{color:var(--amber);font-weight:normal}"+
   "#bbWin .it{display:grid;grid-template-columns:auto 1fr auto auto auto;gap:4px;align-items:center;margin:3px 0}#bbWin .it input{width:100%;box-sizing:border-box}"+
   "#bbWin .it.new input{outline:1px solid var(--amber)}#bbWin .it .t{color:var(--dim);font-size:11px;font-family:Consolas,'DejaVu Sans Mono',monospace}"+
   ".bblive{color:var(--red)!important;border-color:var(--red)!important}";
  document.head.appendChild(st);

  // ---- odtwarzanie (jedno naraz): fragment [a,b] sekund pliku url ----
  let pl=null; // {el,a,b,url,snap:true/false,id}
  let snap=null; // zatrzymany pasek: {pcm, t (ms końca), env}
  let sel=null;  // zaznaczenie na zatrzymanym pasku: {a,b} sekundy od początku snap
  let slow=false,loop=false,win=null,list=[],newId="",envLive=null;
  const ptt=()=>typeof lastPTT!=="undefined"&&!!(lastPTT&&lastPTT.on);
  const rxOn=()=>typeof host!=="undefined"&&!!host.rx;
  function liveMute(on){if(typeof host!=="undefined"&&host.rx)host.setDSP({bbMute:!!on});else if(typeof host!=="undefined")host.dsp.bbMute=false}
  function stop(msg){if(!pl)return;const p=pl;pl=null;try{p.el.pause();p.el.removeAttribute("src");p.el.load()}catch(e){}
    if(p.own)URL.revokeObjectURL(p.url);liveMute(false);if(msg)showToast(lx(msg));render()}
  async function play(url,a,b,o){stop();o=o||{};if(ptt())return;if(!rxOn()){showToast(lx("bbEmpty"),true);return}
    const el=new Audio();el.preservesPitch=true;el.src=url;el.playbackRate=slow?0.75:1;el.volume=Math.min(1,(P.aVol??70)/100);
    if(P.aOut&&el.setSinkId){try{await el.setSinkId(P.aOut)}catch(e){}}
    pl={el,a,b,url,own:!!o.own,snap:!!o.snap,off:o.off||0,id:o.id||""};
    el.onended=()=>{if(pl&&pl.el===el)pl.ended=true};
    try{await new Promise((res,rej)=>{el.onloadedmetadata=res;el.onerror=()=>rej(new Error("audio"))});
      if(!pl||pl.el!==el)return;pl.b=Math.min(b,el.duration||b);el.currentTime=a;liveMute(true);await el.play()}
    catch(e){if(pl&&pl.el===el){pl=null;liveMute(false)}showToast(lx("bbL")+": "+e.message,true)}
    render()}
  function tick(){
    if(pl){const r=bbStep({ptt:ptt(),rxOn:rxOn(),ended:pl.ended,pos:pl.el.currentTime,b:pl.b,loop});
      if(r==="stop"){stop(ptt()?"bbStopPtt":(!rxOn()?"":"bbBackLive"));if(!sel)snap=null} // koniec: pasek wraca na żywo (zaznaczenie zostaje do zapisu/pętli)
      else if(r==="loop"){pl.ended=false;pl.el.currentTime=pl.a;if(pl.el.paused)pl.el.play().catch(()=>{})}}
    if(win)draw();requestAnimationFrame(tick)}
  requestAnimationFrame(tick);

  // ---- zatrzymany pasek: migawka ostatnich 60 s ----
  async function grab(){const r=await fetch("/api/blackbox.wav?sec="+BB_SEC+"&t="+Date.now());const pcm=bbPcm(await r.arrayBuffer());
    if(!pcm.length)throw new Error(lx("bbEmpty"));snap={pcm,t:Date.now(),env:bbEnv(pcm,BB_SEC*BB_SR,BB_ENV)};return snap}
  const snapUrl=(a,b)=>URL.createObjectURL(new Blob([bbWav(snap.pcm.subarray(Math.floor(a*BB_SR),Math.ceil(b*BB_SR)))],{type:"audio/wav"}));
  // od a do b sekund migawki (b = koniec)
  function playSnap(a,b){play(snapUrl(a,b),0,b-a,{own:true,snap:true,off:a})}
  async function back(sec){if(pl){stop();return}try{sel=null;await grab();const d=snap.pcm.length/BB_SR;playSnap(Math.max(0,d-sec),d)}catch(e){showToast(e.message,true)}}
  function live(){stop();snap=null;sel=null;render()}

  // ---- zabezpieczanie ----
  async function keep(){try{if(!snap)await grab();
      const d=snap.pcm.length/BB_SR,a=sel?sel.a:0,b=sel?sel.b:d,t0=new Date(snap.t-(d-a)*1000);
      const md=typeof MDN!=="undefined"&&rig?MDN[rig.md]||"":"",fa=rig&&rig.fa||0;
      const q="utc="+encodeURIComponent(t0.toISOString().replace(/\.\d+Z$/,"Z"))+"&desc="+encodeURIComponent(bbDescAuto(t0,fa,md));
      const r=await fetch("/api/bb/keep?"+q,{method:"POST",body:bbWav(snap.pcm.subarray(Math.floor(a*BB_SR),Math.ceil(b*BB_SR)))});
      if(!r.ok)throw new Error(await r.text());const it=await r.json();newId=it.id;if(!win)build();await loadList();showToast(lx("bbKept"))}
    catch(e){showToast(lx("bbL")+": "+e.message,true)}}
  async function loadList(){try{list=await (await fetch("/api/bb/list")).json()}catch(e){list=[]}renderList()}
  function renderList(){if(!win)return;const el=win.querySelector(".ls");
    el.innerHTML=`<div class="sub">${esc(lx("bbList"))} (${list.length})</div>`+(list.length?list.map(it=>`<div class="it${it.id===newId?" new":""}" data-id="${esc(it.id)}">`+
      `<button class="btn sm" data-a="pi" title="${esc(lx("bbPlayT"))}">${pl&&pl.id===it.id?"■":"▶"}</button><input value="${esc(it.desc)}" placeholder="${esc(lx("bbDescPh"))}" maxlength="300">`+
      `<span class="t">${bbFmtT(it.sec)}</span><a class="btn sm" href="/api/bb/wav/${esc(it.id)}?dl=1" title="${esc(lx("bbDl"))}">💾</a><button class="btn sm" data-a="del" title="${esc(lx("bbDel"))}">🗑</button></div>`).join("")
      :`<div class="mini">${esc(lx("bbNone"))}</div>`);
    const n=el.querySelector(".it.new input");if(n){if(!/ · $/.test(n.value))n.value+=" · ";n.focus();n.setSelectionRange(n.value.length,n.value.length)}}
  async function setDesc(id,desc){await fetch("/api/bb/desc/"+id+"?desc="+encodeURIComponent(desc),{method:"POST"});const it=list.find(x=>x.id===id);if(it)it.desc=desc}

  // ---- okno ----
  function build(){win=document.createElement("div");win.id="bbWin";
    win.innerHTML=`<div class="hd"><span>⏺ ${esc(lx("bbL"))}</span><button class="btn sm" data-a="x">×</button></div>`+
      `<div class="bar"><button class="btn sm" data-a="b10" title="${esc(lx("bbBackT"))}">⏪ 10 s</button><button class="btn sm" data-a="b30" title="${esc(lx("bbBackT"))}">⏪ 30 s</button>`+
      `<button class="btn sm" data-a="live" title="${esc(lx("bbLiveT"))}">${esc(lx("bbLive"))}</button><button class="btn sm tog" data-a="slow" title="${esc(lx("bbSlowT"))}">0,75×</button>`+
      `<button class="btn sm tog" data-a="loop" title="${esc(lx("bbLoopT"))}">🔁</button><button class="btn sm warn" data-a="keep" title="${esc(lx("bbKeepT"))}">${esc(lx("bbKeep"))}</button>`+
      `<button class="btn sm" data-a="s60" title="${esc(lx("bbSave60T"))}">${esc(lx("bbSave60"))}</button></div>`+
      `<canvas id="bbCv" height="72"></canvas><div class="ax"><span>−60 s</span><span>−45 s</span><span>−30 s</span><span>−15 s</span><b class="stt"></b></div>`+
      `<div class="mini">${esc(lx("bbHint"))}</div><div class="ls"></div>`;
    win.addEventListener("click",e=>{const b=e.target.closest("[data-a]");if(!b)return;const a=b.dataset.a,row=b.closest(".it");
      if(a==="x")close();else if(a==="b10")back(10);else if(a==="b30")back(30);else if(a==="live")live();else if(a==="keep")keep();
      else if(a==="s60")send({cmd:"bbSave",n:60});
      else if(a==="slow"){slow=!slow;if(pl)pl.el.playbackRate=slow?0.75:1}
      else if(a==="loop")loop=!loop;
      else if(a==="pi"&&row){if(pl&&pl.id===row.dataset.id){stop();return}const it=list.find(x=>x.id===row.dataset.id);if(it)play("/api/bb/wav/"+it.id,0,it.sec+1,{id:it.id})}
      else if(a==="del"&&row&&confirm(lx("bbDelQ"))){if(pl&&pl.id===row.dataset.id)stop();fetch("/api/bb/wav/"+row.dataset.id,{method:"DELETE"}).then(loadList)}
      render()});
    win.addEventListener("change",e=>{const row=e.target.closest(".it");if(row&&e.target.tagName==="INPUT")setDesc(row.dataset.id,e.target.value)});
    win.addEventListener("keydown",e=>{if(e.key==="Enter"&&e.target.tagName==="INPUT"){e.target.blur();newId=""}e.stopPropagation()}); // Enter/spacja w opisie ≠ skróty programu (PTT)
    win.addEventListener("keyup",e=>e.stopPropagation());
    let d=null;const hd=win.querySelector(".hd");
    hd.addEventListener("pointerdown",e=>{if(e.target.dataset.a)return;const r=win.getBoundingClientRect();d={x:e.clientX-r.left,y:e.clientY-r.top};hd.setPointerCapture(e.pointerId)});
    hd.addEventListener("pointermove",e=>{if(!d)return;win.style.left=Math.max(0,e.clientX-d.x)+"px";win.style.top=Math.max(0,e.clientY-d.y)+"px";win.style.right="auto";win.style.bottom="auto"});
    hd.addEventListener("pointerup",()=>{d=null});
    // pasek: klik = odtwórz od miejsca do końca, przeciągnięcie = zaznacz (i odtwórz zaznaczenie)
    const cv=win.querySelector("#bbCv");let drag=null;
    const sx=e=>{const r=cv.getBoundingClientRect();return Math.max(0,Math.min(r.width,e.clientX-r.left))/r.width};
    cv.addEventListener("pointerdown",async e=>{cv.setPointerCapture(e.pointerId);const f0=sx(e);drag={f0,f1:f0,ok:false};
      if(!snap){try{await grab()}catch(err){showToast(err.message,true);drag=null}}else if(pl)stop()});
    cv.addEventListener("pointermove",e=>{if(!drag||!snap)return;drag.f1=sx(e);const d=snap.pcm.length/BB_SR;
      if(Math.abs(drag.f1-drag.f0)*cv.clientWidth>5){drag.ok=true;sel=bbSel(drag.f0,drag.f1,d)}});
    cv.addEventListener("pointerup",e=>{if(!drag||!snap){drag=null;return}const d=snap.pcm.length/BB_SR,dr=drag;drag=null;
      if(dr.ok&&sel&&sel.b-sel.a>0.2)playSnap(sel.a,sel.b);
      else{sel=null;playSnap(Math.min(bbF2S(dr.f0,d),d-0.3),d)}});
    document.body.appendChild(win);loadList();render()}
  function close(){if(win){win.remove();win=null}}
  // pasek odświeżany co sekundę, gdy okno otwarte i nic nie zatrzymane
  setInterval(async()=>{if(!win||snap)return;try{envLive=new Uint8Array(await (await fetch("/api/bb/env")).arrayBuffer())}catch(e){}},1000);
  function draw(){const cv=win&&win.querySelector("#bbCv");if(!cv)return;const W=cv.clientWidth|0,H=cv.height;if(cv.width!==W)cv.width=W;
    const c=cv.getContext("2d");c.clearRect(0,0,W,H);const cs=getComputedStyle(document.documentElement),amber=cs.getPropertyValue("--amber")||"#ffb23f",cyan=cs.getPropertyValue("--cyan")||"#38e8ff";
    const env=snap?snap.env:envLive,d=snap?snap.pcm.length/BB_SR:BB_SEC;
    const sa=sel?bbS2F(sel.a,d)*W:0,sb=sel?bbS2F(sel.b,d)*W:0;
    if(sel){c.fillStyle="rgba(56,232,255,.22)";c.fillRect(sa,0,sb-sa,H);c.fillStyle=cyan;c.fillRect(sa,0,1,H);c.fillRect(sb-1,0,1,H)}
    if(env){c.fillStyle=snap?cyan:amber;for(let x=0;x<W;x++){const v=env[Math.min(env.length-1,Math.floor(x/W*env.length))]/255,h=Math.max(1,v*(H-4));
      c.globalAlpha=sel&&(x<sa||x>sb)?0.35:1;c.fillRect(x,(H-h)/2,1,h)}c.globalAlpha=1} // poza zaznaczeniem przygaszone
    if(pl&&pl.snap){const x=bbS2F((pl.off||0)+pl.el.currentTime,d)*W;c.fillStyle="#fff";c.fillRect(x-1,0,2,H)}
    const s=win.querySelector(".stt");s.textContent=pl?`${lx("bbPlaying")} ${pl.snap?"−"+Math.max(0,d-(pl.off||0)-pl.el.currentTime).toFixed(1)+" s":bbFmtT(pl.el.currentTime)}`:snap?`${lx("bbFrozen")} ${new Date(snap.t).toISOString().slice(11,19)} UTC`:lx("bbNow")}
  // przyciski: w doku i w oknie
  function render(){const on=!!pl;
    for(const id of ["bbBack","bbBack30"]){const b=$(id);if(b)b.style.display=on?"none":""}
    const lv=$("bbLive");if(lv)lv.style.display=on?"":"none";
    if(win){win.querySelector('[data-a="slow"]').classList.toggle("on",slow);win.querySelector('[data-a="loop"]').classList.toggle("on",loop);
      win.querySelector('[data-a="live"]').classList.toggle("bblive",on||!!snap);
      win.querySelectorAll('.it [data-a="pi"]').forEach(b=>{b.textContent=pl&&pl.id===b.closest(".it").dataset.id?"■":"▶"})}}
  $("bbBack").onclick=()=>back(10);$("bbBack30").onclick=()=>back(30);$("bbLive").onclick=live;$("bbKeepD").onclick=keep;
  $("bbOpen").onclick=()=>{if(win)close();else build()};
  render();if(typeof applyLang==="function")applyLang(); // podpowiedzi (data-ti) przycisków w doku
  window.BB={stop,live,keep}; // stop() przy wyłączeniu audio wywołuje też tick (brak host.rx)
});
