// SPDX-License-Identifier: GPL-3.0-only
// Czarna skrzynka – odtwarzacz (prośba Tomka 21.12: jeden duży guzik na dole, w środku „player z prawdziwego zdarzenia”).
// Duży wykres dźwięku: klik albo przeciąganie kreski = gra od tego miejsca; uchwyty pod wykresem = fragment (pętla, 🔒, 💾).
// Ten sam odtwarzacz gra zabezpieczone nagrania z listy. Obliczenia i teksty: web/blackbox.js.
// Bezpieczeństwo: PTT (dowolne) albo wyłączenie odbioru audio od razu zatrzymuje; w pauzie zawsze słychać radio na żywo.
// Odtwarzanie idzie tylko do wyjścia odbioru PC (głośniki), nigdy do radia.
"use strict";
window.addEventListener("DOMContentLoaded",()=>{
  if(typeof MODV!=="undefined"&&MODV)return; // okno modułu nie ma dźwięku
  const st=document.createElement("style");
  st.textContent=".drow:has(#bbOpen){align-self:stretch}#bbOpen{flex:1;font-weight:bold;font-size:14px;height:28px;color:var(--amber);border-color:var(--amber);white-space:nowrap}#bbOpen.on{background:var(--amber);color:#111}"+
   "#bbWin{position:fixed;left:50%;transform:translateX(-50%);bottom:150px;z-index:60;width:min(980px,94%);max-height:calc(100% - 170px);overflow-y:auto;box-sizing:border-box;background:var(--panel);border:1px solid var(--line);border-radius:10px;padding:10px 14px;box-shadow:0 8px 32px #000a}"+
   "#bbWin .hd{display:flex;align-items:center;gap:10px;cursor:move;margin-bottom:8px;font-weight:bold;font-size:15px;touch-action:none}#bbWin .hd .nm{flex:1;color:var(--dim);font-weight:normal;font-size:12px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}"+
   "#bbCv{width:100%;height:190px;display:block;background:var(--lcd);border:1px solid var(--line);border-radius:6px;cursor:pointer;touch-action:none}"+
   "#bbWin .bar{display:flex;gap:8px;align-items:center;margin:10px 0 6px;flex-wrap:wrap}#bbWin .bar .sp{flex:1}#bbWin .bar .btn{height:36px;font-size:14px;padding:0 12px}"+
   "#bbWin .bar .btn.pp{width:72px;height:46px;font-size:22px;color:#111;background:var(--amber);border-color:var(--amber)}"+
   "#bbWin .tm{font:bold 22px Consolas,'DejaVu Sans Mono',monospace;color:var(--amber);min-width:150px}#bbWin .tm small{display:block;font-size:11px;font-weight:normal;color:var(--dim)}"+
   "#bbWin .spd{display:flex}#bbWin .ls{margin-top:8px}#bbWin .it{display:grid;grid-template-columns:auto 1fr auto auto auto;gap:6px;align-items:center;margin:4px 0;padding:2px 4px;border-radius:5px}#bbWin .it.cur{background:var(--line)}"+
   "#bbWin .it input{width:100%;box-sizing:border-box}#bbWin .it.new input{outline:1px solid var(--amber)}#bbWin .it .t{color:var(--dim);font-size:11px;font-family:Consolas,'DejaVu Sans Mono',monospace}"+
   ".bblive{color:var(--red)!important;border-color:var(--red)!important}";
  document.head.appendChild(st);

  const RUL=18,GRP=20; // px: podziałka czasu u góry wykresu, pas uchwytów u dołu
  let win=null,list=[],newId="",envLive=null,loop=false,speed=1;
  let src=null; // materiał: {pcm,d,span,env,t0 (ms początku),id,desc,fa,md,url}; null = na żywo
  let a=0,b=0,pos=0,playing=false,rx0=false,err="",job=0;
  const el=new Audio();el.preservesPitch=true;let sink="";
  const ptt=()=>typeof lastPTT!=="undefined"&&!!(lastPTT&&lastPTT.on);
  const rxOn=()=>typeof host!=="undefined"&&!!host.rx;
  function liveMute(on){if(typeof host==="undefined")return;if(host.rx)host.setDSP({bbMute:on});else host.dsp.bbMute=false}

  // ---- odtwarzanie ----
  function setSrc(s){pause();setTimeout(fnShow,0);if(src)URL.revokeObjectURL(src.url);src=s;err="";if(!s){a=b=pos=0;el.removeAttribute("src");el.load();render();return}
    s.d=s.pcm.length/BB_SR;s.env=bbEnv(s.pcm,Math.round(s.span*BB_SR),BB_ENV);s.url=URL.createObjectURL(new Blob([bbWav(s.pcm)],{type:"audio/wav"}));
    a=0;b=s.d;pos=0;el.src=s.url;render()}
  // zatrzymaj wykres: migawka ostatnich 60 s (nagrywanie trwa dalej)
  async function freeze(){if(src)return true;const n=++job;
    try{const r=await fetch("/api/blackbox.wav?sec="+BB_SEC+"&t="+Date.now());if(!r.ok)throw new Error("HTTP "+r.status);const pcm=bbPcm(await r.arrayBuffer());if(n!==job||!win)return false;
      if(pcm.length<BB_SR/2)throw new Error(lx("bbEmpty"));
      setSrc({pcm,span:BB_SEC,t0:Date.now()-pcm.length/BB_SR*1000,id:"",desc:"",fa:rig&&rig.fa||0,md:typeof MDN!=="undefined"&&rig?MDN[rig.md]||"":""});return true}
    catch(e){if(n===job)fail(e);return false}}
  function fail(e){err=e.message||String(e);showToast(lx("bbL")+": "+err,true);render()}
  function seek(t){pos=Math.max(a,Math.min(b,t));try{el.currentTime=pos}catch(e){}}
  async function play(){if(!src||playing)return;if(ptt()){showToast(lx("bbStopPtt"));return}
    if(pos>=b-0.05||pos<a)pos=a;
    playing=true;err="";rx0=rxOn();liveMute(true);render();
    try{if(el.setSinkId&&sink!==(P.aOut||"")){await el.setSinkId(P.aOut||"").then(()=>{sink=P.aOut||""}).catch(()=>{})} // karty brak → domyślna
      el.volume=Math.min(1,(P.aVol??70)/100);el.playbackRate=speed;el.currentTime=pos;if(playing)await el.play()}
    catch(e){if(e.name==="AbortError"){if(playing&&el.paused)pause();return}pause();fail(e)}}
  function pause(msg){if(playing){playing=false;el.pause();liveMute(false);if(msg)showToast(lx(msg))}render()}
  function live(){job++;setSrc(null)}
  async function jump(d){const was=!!src;if(!await freeze())return;seek(was?pos+d:src.d+Math.min(0,d));if(d<0||playing)play()}
  async function toggle(){if(playing)pause();else if(await freeze())play()}
  // pilnowanie końca, PTT i pętli – zegarem, nie rysowaniem (w zasłoniętym oknie rysowanie stoi, a radio zostałoby wyciszone)
  function step(){if(!playing)return;if(!el.seeking)pos=el.currentTime;
    const r=bbStep({ptt:ptt(),rxLost:rx0&&!rxOn(),ended:el.ended,pos,b,loop});
    if(r==="stop"){const p=ptt();if(!p)pos=Math.min(pos,b);pause(p?"bbStopPtt":"")}
    else if(r==="loop"){seek(a);if(el.paused)el.play().catch(()=>{})}
    else el.volume=Math.min(1,(P.aVol??70)/100)}
  setInterval(step,60);el.onended=step;

  // ---- zabezpieczone nagrania ----
  const cut=()=>bbWav(src.pcm.subarray(Math.floor(a*BB_SR),Math.ceil(b*BB_SR)));
  async function keep(){if(!await freeze())return;try{const t0=new Date(src.t0+a*1000);
      const q="utc="+encodeURIComponent(t0.toISOString().replace(/\.\d+Z$/,"Z"))+"&desc="+encodeURIComponent(src.id?src.desc:bbDescAuto(t0,src.fa,src.md)+fnCall());
      const r=await fetch("/api/bb/keep?"+q,{method:"POST",body:cut()});if(!r.ok)throw new Error(await r.text());
      newId=(await r.json()).id;await loadList();showToast(lx("bbKept"))}catch(e){fail(e)}}
  // 3.3.0: napisy i znaki z zaznaczonego fragmentu (web/fonia.js)
  async function txt(){if(!await freeze()||src.fn&&src.fn.busy)return;const s=src,off=a;s.fn={busy:true};fnShow();s.fn=await FONIA.run(cut(),off,s.fa);if(src===s)fnShow()}
  function fnShow(){const e=win&&win.querySelector(".fn");if(e)FONIA.show(e,src&&src.fn,t=>{seek(t);play()})}
  const fnCall=()=>{const c=src.fn&&src.fn.calls&&src.fn.calls.find(g=>g.sure>1);return c?" · "+c.call:""};
  async function save(){if(!await freeze())return;const u=URL.createObjectURL(new Blob([cut()],{type:"audio/wav"})),l=document.createElement("a");
    l.href=u;l.download="sTRXdr-"+new Date(src.t0+a*1000).toISOString().slice(0,19).replace(/:/g,"").replace("T","-")+".wav";l.click();setTimeout(()=>URL.revokeObjectURL(u),10000)}
  async function loadList(){try{list=await (await fetch("/api/bb/list")).json()}catch(e){list=[]}renderList()}
  function renderList(){if(!win)return;
    win.querySelector(".ls").innerHTML=`<div class="sub">${esc(lx("bbList"))} (${list.length})</div>`+(list.length?list.map(it=>`<div class="it${it.id===newId?" new":""}" data-id="${esc(it.id)}">`+
      `<button class="btn sm" data-a="pi" title="${esc(lx("bbPlayT"))}">▶</button><input value="${esc(it.desc)}" placeholder="${esc(lx("bbDescPh"))}" maxlength="300">`+
      `<span class="t">${bbFmtT(it.sec)}</span><a class="btn sm" href="/api/bb/wav/${esc(it.id)}?dl=1" title="${esc(lx("bbDl"))}">💾</a><button class="btn sm" data-a="del" title="${esc(lx("bbDel"))}">🗑</button></div>`).join("")
      :`<div class="mini">${esc(lx("bbNone"))}</div>`);
    const n=win.querySelector(".it.new input");if(n){if(!/ · $/.test(n.value))n.value+=" · ";n.focus();n.setSelectionRange(n.value.length,n.value.length)}render()}
  async function setDesc(id,desc){await fetch("/api/bb/desc/"+id+"?desc="+encodeURIComponent(desc),{method:"POST"});const it=list.find(x=>x.id===id);if(it)it.desc=desc;if(src&&src.id===id)src.desc=desc;render()}
  async function open1(id){if(src&&src.id===id){toggle();return}const it=list.find(x=>x.id===id),n=++job;if(!it)return;
    try{const r=await fetch("/api/bb/wav/"+id);if(!r.ok)throw new Error("HTTP "+r.status);const pcm=bbPcm(await r.arrayBuffer());if(n!==job||!win||!pcm.length)return;
      setSrc({pcm,span:pcm.length/BB_SR,t0:Date.parse(it.utc)||0,id,desc:it.desc,fa:0,md:""});play()}catch(e){fail(e)}}
  function del(id){askYes(lx("bbDelQ"),async()=>{if(src&&src.id===id)live();await fetch("/api/bb/wav/"+id,{method:"DELETE"});loadList()})}

  // ---- okno ----
  function build(){win=document.createElement("div");win.id="bbWin";const bt=(k,t,x,c="")=>`<button class="btn ${c}" data-a="${k}" title="${esc(lx(t))}">${x}</button>`;
    win.innerHTML=`<div class="hd"><span>⏺ ${esc(lx("bbL"))}</span><span class="nm"></span><button class="btn sm" data-a="x">✕</button></div><canvas id="bbCv"></canvas>`+
      `<div class="bar">${bt("rew","bbRewT","⏪ 10 s")}${bt("pp","bbPlayT","▶","pp")}${bt("fwd","bbFwdT","10 s ⏩")}<div class="tm"><span></span><small></small></div>`+
      `<span class="spd" title="${esc(lx("bbSpeedT"))}">${[0.5,0.75,1].map(v=>`<button class="btn tog" data-a="spd" data-v="${v}">${String(v).replace(".",P.lang==="en"?".":",")}×</button>`).join("")}</span>`+
      `${bt("loop","bbLoopT","🔁","tog")}<span class="sp"></span>${bt("live","bbLiveT",esc(lx("bbLive")))}${bt("keep","bbKeepT",esc(lx("bbKeep")),"warn")}${bt("save","bbDl","💾 WAV")}${bt("txt","fnBtnT",esc(lx("fnBtn")))}</div><div class="fn"></div>`+
      `<div class="mini">${esc(lx("bbHow"))}</div><div class="ls"></div>`;
    win.addEventListener("click",e=>{const t=e.target.closest("[data-a]");if(!t)return;const k=t.dataset.a,row=t.closest(".it");t.blur();
      if(k==="x")close();else if(k==="pp")toggle();else if(k==="rew")jump(-10);else if(k==="fwd")jump(10);else if(k==="live")live();else if(k==="keep")keep();else if(k==="save")save();else if(k==="txt")txt();
      else if(k==="loop")loop=!loop;else if(k==="spd"){speed=+t.dataset.v;el.playbackRate=speed}
      else if(k==="pi")open1(row.dataset.id);else if(k==="del")del(row.dataset.id);render()});
    win.addEventListener("change",e=>{const row=e.target.closest(".it");if(row&&e.target.tagName==="INPUT")setDesc(row.dataset.id,e.target.value)});
    win.addEventListener("keydown",e=>{if(e.key==="Enter"&&e.target.tagName==="INPUT"){newId="";e.target.closest(".it").classList.remove("new");e.target.blur()}});
    let m=null;const hd=win.querySelector(".hd"); // przesuwanie okna (program bywa pomniejszony – uiZoom)
    hd.addEventListener("pointerdown",e=>{if(e.target.dataset.a)return;const r=win.getBoundingClientRect();m={x:e.clientX-r.left,y:e.clientY-r.top};hd.setPointerCapture(e.pointerId)});
    hd.addEventListener("pointermove",e=>{if(!m)return;const z=uiZoom();Object.assign(win.style,{transform:"none",bottom:"auto",left:Math.max(0,e.clientX-m.x)/z+"px",top:Math.max(0,e.clientY-m.y)/z+"px"})});
    hd.addEventListener("pointerup",()=>{m=null});
    wave(win.querySelector("#bbCv"));document.body.appendChild(win);loadList();envGet();render();fnShow()}
  // wykres: klik / przeciąganie = odtwarzanie od kreski, pas na dole = uchwyty fragmentu
  function wave(cv){let g=null; // {m:"pos"|"a"|"b", f, on} – trwa przeciąganie
    const F=e=>{const r=cv.getBoundingClientRect();return Math.max(0,Math.min(1,(e.clientX-r.left)/r.width))};
    const low=e=>{const r=cv.getBoundingClientRect();return (e.clientY-r.top)/r.height>1-(GRP+6)/cv.clientHeight};
    const go=()=>{if(!g||!g.on)return;const t=bbF2S(g.f,src.d,src.span);if(g.m==="pos"){if(!el.seeking)seek(t);else pos=Math.max(a,Math.min(b,t))}
      else{({a,b}=bbTrim(a,b,g.m,t,src.d));if(pos<a||pos>b)seek(g.m==="a"?a:b)}};
    cv.addEventListener("pointerdown",async e=>{if(e.button)return;cv.setPointerCapture(e.pointerId);const h=g={f:F(e),on:false,up:false,m:low(e)?"g":"pos"};
      if(!await freeze()){g=null;return}
      if(h.m==="g")h.m=bbGrip(a,b,bbF2S(h.f,src.d,src.span));h.on=true;const k=g;g=h;go();if(h.m==="pos"){seek(bbF2S(h.f,src.d,src.span));play()}g=h.up?null:k});
    cv.addEventListener("pointermove",e=>{if(g){g.f=F(e);go()}else cv.style.cursor=low(e)?"ew-resize":"pointer"});
    const up=()=>{if(!g)return;if(!g.on){g.up=true;return}if(g.m==="pos")seek(bbF2S(g.f,src.d,src.span));g=null};
    cv.addEventListener("pointerup",up);cv.addEventListener("pointercancel",up)}
  function close(){if(!win)return;win.remove();win=null;live()} // zamknięcie = zawsze dźwięk na żywo
  async function envGet(){if(!win||src)return;try{envLive=new Uint8Array(await (await fetch("/api/bb/env")).arrayBuffer())}catch(e){}}
  setInterval(envGet,1000);

  function draw(){requestAnimationFrame(draw);const cv=win&&win.querySelector("#bbCv");if(!cv)return;
    const q=(window.devicePixelRatio||1)*uiZoom(),W=cv.clientWidth,H=cv.clientHeight,pw=Math.round(W*q),ph=Math.round(H*q);if(cv.width!==pw||cv.height!==ph){cv.width=pw;cv.height=ph}
    const c=cv.getContext("2d");c.setTransform(q,0,0,q,0,0);c.clearRect(0,0,W,H);
    const cs=getComputedStyle(document.body),V=n=>cs.getPropertyValue(n).trim(),amber=V("--amber")||"#ffb23f",cyan=V("--cyan")||"#38e8ff",dim=V("--dim")||"#888",line=V("--line")||"#333";
    const span=src?src.span:BB_SEC,d=src?src.d:BB_SEC,X=t=>bbS2F(t,d,span)*W,env=src?src.env:envLive,xa=X(a),xb=X(b),xp=X(pos),h0=H-RUL-GRP,mid=RUL+h0/2;
    // podziałka: skrzynka −60…0 s, nagranie 0:00…
    c.font="11px Consolas,monospace";c.textBaseline="middle";const stp=span>30?10:span>12?5:span>5?2:1,rec=src&&src.id;
    for(let s=0;s<=span+.01;s+=stp){const x=rec?s/span*W:W-s/span*W;c.fillStyle=line;c.fillRect(x,RUL,1,h0);c.fillStyle=dim;
      c.textAlign=x<20?"left":x>W-20?"right":"center";c.fillText(rec?s+" s":s?"−"+s+" s":src?"0":lx("bbNow"),Math.max(2,Math.min(W-2,x)),RUL/2)}
    if(env)for(let x=0;x<W;x+=3){const i0=Math.floor(x/W*env.length),i1=Math.max(i0+1,Math.floor((x+3)/W*env.length));let v=0;for(let i=i0;i<i1&&i<env.length;i++)v=Math.max(v,env[i]);
      const h=Math.max(1,v/255*(h0-8));c.globalAlpha=src&&(x<xa-2||x>xb)?.25:1;c.fillStyle=src&&x>xp?cyan:amber;c.fillRect(x,mid-h/2,2,h)}
    c.globalAlpha=1;
    if(src){const y=H-GRP;c.fillStyle=line;c.fillRect(X(0),y+8,X(d)-X(0),4);c.fillStyle=cyan;c.fillRect(xa,y+8,xb-xa,4);
      for(const x of [xa,xb]){const gx=Math.max(0,Math.min(W-10,x-5));c.fillStyle=cyan;c.fillRect(x>=W?W-1:x,RUL,1,h0);c.fillRect(gx,y+1,10,GRP-3);c.fillStyle="#0008";c.fillRect(gx+3,y+5,1,GRP-11);c.fillRect(gx+6,y+5,1,GRP-11)}
      const x=Math.max(1,Math.min(W-1,xp));c.fillStyle=V("--txt")||"#fff";c.fillRect(x-1,RUL-4,2,h0+4);c.beginPath();c.arc(Math.max(6,Math.min(W-6,x)),RUL-3,6,0,7);c.fill()}
    const tm=win.querySelector(".tm"),big=src?rec?bbFmtT(pos)+" / "+bbFmtT(d):"−"+(d-pos).toFixed(1)+" s":"● LIVE";
    const sm=err||(src?lx(playing?"bbPlaying":"bbFrozen")+(src.t0?" · "+new Date(src.t0+pos*1000).toISOString().slice(11,19)+" UTC":""):rxOn()?lx("bbNow"):lx("bbEmpty"));
    if(tm.firstChild.textContent!==big)tm.firstChild.textContent=big;if(tm.lastChild.textContent!==sm)tm.lastChild.textContent=sm}
  requestAnimationFrame(draw);
  function render(){const o=$("bbOpen");if(o)o.classList.toggle("on",!!win);if(!win)return;const Q=s=>win.querySelector(s),pp=Q('[data-a="pp"]');
    pp.textContent=playing?"⏸":"▶";pp.title=lx(playing?"bbPauseT":"bbPlayT");Q('[data-a="loop"]').classList.toggle("on",loop);Q('[data-a="live"]').classList.toggle("bblive",!!src);
    win.querySelectorAll('[data-a="spd"]').forEach(x=>x.classList.toggle("on",+x.dataset.v===speed));Q(".nm").textContent=src&&src.desc||"";
    win.querySelectorAll(".it").forEach(r=>{const cur=!!src&&src.id===r.dataset.id;r.classList.toggle("cur",cur);r.querySelector('[data-a="pi"]').textContent=cur&&playing?"⏸":"▶"})}
  $("bbOpen").onclick=e=>{e.currentTarget.blur();if(win)close();else build()};
  langHooks.push(()=>{if(win){close();build()}});
  if(typeof applyLang==="function")applyLang(); // teksty (data-i, data-ti) guzika na dole
  window.BB={live,open:()=>{if(!win)build()}};
});
