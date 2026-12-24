// SPDX-License-Identifier: GPL-3.0-only
// 3.0.3 (t973u, t985u, t990u): sweep S-metrem – małe przyciski nad widmem (tylko gdy źródłem widma jest sweep):
// stop/wznów, bramka, ustawienia; przesuwane okienko ustawień (krok, tempo, próg bramki, uśrednianie, filtr = krok),
// pamięta pozycję. Wspólne dla okna PC i telefonu (m/). Widoczny wycinek widma idzie do serwera (zakres = to, co widać).
(function(){
  const TT={pl:{stop:"Stop",go:"Start",gate:"Bramka",title:"Sweep S-metrem",step:"Krok",auto:"Auto",dwell:"Tempo",gateLv:"Próg bramki",avg:"Uśrednianie",filt:"Filtr = krok"},
            en:{stop:"Stop",go:"Start",gate:"Gate",title:"S-meter sweep",step:"Step",auto:"Auto",dwell:"Speed",gateLv:"Gate threshold",avg:"Averaging",filt:"Filter = step"}};
  const STEPS=[0,50,100,250,500,1000,2500,5000,10000];
  const sTxt=r=>r<=130?"S"+Math.round(r/130*9):"S9+"+Math.round((r-130)/125*60); // skala jak smeter.js
  const hz=v=>v>=1000?(v/1000)+" kHz":v+" Hz";
  const CSS=".swbar{position:absolute;top:4px;left:50%;transform:translateX(-50%);z-index:6;display:none;gap:4px}"+
    ".swbar .btn{padding:2px 8px;min-height:0;font-size:12px;opacity:.9}.swbar .btn.open{border-color:var(--red,#ff4d3d)}"+
    ".swwin{position:fixed;z-index:9000;display:none;min-width:250px;background:var(--panel,#111214);color:var(--txt,#e9e2d4);border:1px solid var(--line,#2b2d31);border-radius:8px;box-shadow:0 6px 24px rgba(0,0,0,.5);font-size:13px}"+
    ".swwin .swhd{display:flex;align-items:center;justify-content:space-between;gap:8px;padding:6px 8px;cursor:move;border-bottom:1px solid var(--line,#2b2d31);touch-action:none}"+
    ".swwin label{display:grid;grid-template-columns:110px 1fr 56px;align-items:center;gap:6px;padding:5px 10px}.swwin label b{font-family:monospace;text-align:right}";
  function SweepUI(o){
    const T=k=>(TT[o.lang()]||TT.en)[k];
    if(!document.getElementById("swCss")){const s=document.createElement("style");s.id="swCss";s.textContent=CSS;document.head.appendChild(s)}
    const bar=document.createElement("div");bar.className="swbar";
    bar.innerHTML='<button class="btn sm" data-a="p"></button><button class="btn sm tog" data-a="g"></button><button class="btn sm" data-a="s">⚙</button>';
    o.host.appendChild(bar);
    const win=document.createElement("div");win.className="swwin";
    win.innerHTML='<div class="swhd"><b data-k="title"></b><button class="btn sm" data-a="x">✕</button></div>'+
      '<label><span data-k="step"></span><select data-c="step"></select><b></b></label>'+
      '<label><span data-k="dwell"></span><input type="range" data-c="dwell" min="40" max="200" step="10"><b data-v="dwell"></b></label>'+
      '<label><span data-k="gateLv"></span><input type="range" data-c="gateLv" min="10" max="255" step="1"><b data-v="gateLv"></b></label>'+
      '<label><span data-k="avg"></span><input type="range" data-c="avg" min="0" max="9" step="1"><b data-v="avg"></b></label>'+
      '<label><span data-k="filt"></span><input type="checkbox" data-c="filter"><b></b></label>';
    document.body.appendChild(win);
    const q=s=>win.querySelector(s),c=k=>q('[data-c="'+k+'"]');
    let st=null,conf={},editT=0,lv=null;
    const vals=()=>{q('[data-v="dwell"]').textContent=c("dwell").value+" ms";q('[data-v="gateLv"]').textContent=sTxt(+c("gateLv").value);q('[data-v="avg"]').textContent=c("avg").value};
    const texts=()=>{win.querySelectorAll("[data-k]").forEach(e=>e.textContent=T(e.dataset.k));
      c("step").innerHTML=STEPS.map(v=>'<option value="'+v+'">'+(v?hz(v):T("auto"))+'</option>').join("");c("step").value=String(conf.step||0)};
    const send=()=>{editT=Date.now();o.send({cmd:"sweepCfg",sweep:conf})};
    const read=()=>{conf=Object.assign({},conf,{step:+c("step").value,dwell:+c("dwell").value,gateLv:+c("gateLv").value,avg:+c("avg").value,filter:c("filter").checked});vals()};
    win.addEventListener("input",()=>{read()});win.addEventListener("change",()=>{read();send()});
    // przesuwanie za nagłówek; pozycja zapamiętana
    const KEY="strxSweepWin";
    const zoom=()=>window.uiZoom?uiZoom():1; // telefon nie ma autoscale.js ani windrag.js
    const place=(x,y)=>{const w=win.offsetWidth||260,h=win.offsetHeight||200,z=zoom();x=Math.max(0,Math.min(innerWidth/z-w,x));y=Math.max(0,Math.min(innerHeight/z-h,y));win.style.left=x+"px";win.style.top=y+"px";return [x,y]};
    {let d=null;const hd=q(".swhd");
     hd.addEventListener("pointerdown",e=>{if(e.target.closest("button"))return;const z=zoom();d=[e.clientX/z-win.offsetLeft,e.clientY/z-win.offsetTop];hd.setPointerCapture(e.pointerId)});
     hd.addEventListener("pointermove",e=>{const z=zoom();if(d)place(e.clientX/z-d[0],e.clientY/z-d[1])});
     hd.addEventListener("pointerup",()=>{if(!d)return;d=null;localStorage.setItem(KEY,JSON.stringify([win.offsetLeft,win.offsetTop]))})}
    const fill=()=>{c("step").value=String(conf.step||0);c("dwell").value=conf.dwell;c("gateLv").value=conf.gateLv;c("avg").value=conf.avg;c("filter").checked=!!conf.filter;vals()};
    const open=on=>{win.style.display=on?"block":"none";if(on){texts();fill();const p=JSON.parse(localStorage.getItem(KEY)||"null");const r=o.host.getBoundingClientRect(),z=zoom();place(p?p[0]:r.left/z+20,p?p[1]:r.top/z+30)}};
    q('[data-a="x"]').onclick=()=>open(false);
    bar.addEventListener("click",e=>{const b=e.target.closest("button");if(!b||!st)return;
      if(b.dataset.a==="p")o.send({cmd:"sweepPause",on:!st.paused});
      if(b.dataset.a==="g"){conf=Object.assign({},conf,{gate:!conf.gate});b.classList.toggle("on",conf.gate);send()}
      if(b.dataset.a==="s")open(win.style.display!=="block")});
    // 3.0.3 (t1045u): zakładka Sweep (telefon, www, PC): start/stop i zakres; logika sweepu w programie przy radiu
    const tb=o.tab;let tBtn=null,tRng=null;
    if(tb){tb.innerHTML='<button class="btn" data-a="r"></button><b class="mono" data-a="rng"></b>';tBtn=tb.querySelector("button");tRng=tb.querySelector("b");
      tBtn.onclick=()=>o.send({cmd:"sweepRun",on:!(st&&!st.paused)})}
    const mhz=v=>(v/1e6).toFixed(3);
    const tabUpd=()=>{if(!tb)return;const run=!!(st&&!st.paused);tBtn.textContent=run?"⏸ "+T("stop"):"▶ "+T("go");tBtn.classList.toggle("on",run);
      tRng.textContent=st&&st.hi>st.lo?mhz(st.lo)+" – "+mhz(st.hi)+" MHz":"—"};
    // dotknięcie / kliknięcie widma: sweep staje (obraz zamrożony), radio idzie na wskazaną częstotliwość (strojenie robi wywołujący)
    function specTap(){if(st&&!st.paused){st.paused=true;o.send({cmd:"sweepPause",on:true});tabUpd()}}
    // stan z serwera (Status.sweep; brak = źródło widma inne niż sweep)
    function update(s){st=s||null;tabUpd();bar.style.display=st?"flex":"none";if(!st){open(false);return}
      const pb=bar.querySelector('[data-a="p"]'),gb=bar.querySelector('[data-a="g"]');
      pb.textContent=st.paused?"▶ "+T("go"):"⏸ "+T("stop");pb.classList.toggle("on",!!st.paused);gb.textContent=T("gate");
      if(Date.now()-editT>1500){conf=Object.assign({},st.conf||{});
        if(win.style.display==="block"&&!win.contains(document.activeElement))fill()}
      gb.classList.toggle("on",!!conf.gate);gb.classList.toggle("open",!!st.open);
      const l=o.lang();if(l!==lv){lv=l;if(win.style.display==="block")texts()}}
    // widoczny wycinek widma → serwer (przy zmianie, najwyżej co 0,4 s)
    let vLo=0,vHi=0,vT=0;
    function view(lo,hi){if(!st||!(hi>lo))return;const now=Date.now(),tol=(hi-lo)*0.01;
      if((Math.abs(lo-vLo)>tol||Math.abs(hi-vHi)>tol)&&now-vT>400){vLo=lo;vHi=hi;vT=now;o.send({cmd:"sweepView",lo:Math.round(lo),hi:Math.round(hi)})}}
    tabUpd();
    return {update,view,specTap};
  }
  window.SweepUI=SweepUI;
})();
