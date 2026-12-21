// SPDX-License-Identifier: GPL-3.0-only
// 2.2.0: Tłumacz mowy (Beta, opcjonalny) – whisper.cpp (MIT) lokalnie; program i model pobierane na żądanie
// do %LOCALAPPDATA%\sTRXdr\whisper\. Gdy wyłączony – nic nie działa w tle. Fragmenty ~5 s odbioru (bramka energii)
// idą jako WAV 16 kHz do /api/translator/chunk; tekst (domyślnie po polsku) w dymkach jak w czacie CW/PSK.
// Własne pływające okno (bez zaciemnienia – panel radia działa normalnie), otwierane przyciskiem pod DNF/NAR.
Object.assign(T.pl,{tTr:"Tłumacz mowy",trOn:"Włącz tłumacza",trOff:"Wyłącz tłumacza",trModel:"Model",trTiny:"tiny – szybki, ~75 MB",trBase:"base – dokładniejszy, ~140 MB",trSmall:"small – najlepszy do SSB, ~190 MB",
 trLang:"Język mowy",trAuto:"wykryj sam",trTo:"Tłumacz na",trToNo:"Tylko transkrypcja",trDl:"Pobierz",trReady:"gotowy",trMissing:"nie pobrano",trBin:"Program whisper.cpp",trDling:"Pobieranie",
 trNoRx:"Najpierw uruchom odbiór audio (przycisk audio na górze).",trNeedDl:"Najpierw pobierz program i model (⚙ → Pobierz).",trOffline:"Tłumacz: brak połączenia z programem.",
 trHint:"Opcjonalne: nic nie jest w instalatorze. Pobieranie jednorazowe (program ok. 4 MB z GitHub – whisper.cpp, licencja MIT; model z Hugging Face) do folderu %LOCALAPPDATA%\\sTRXdr\\whisper. Rozpoznawanie mowy działa bez Internetu; przekład na polski wysyła sam tekst do translate.googleapis.com (w trybie bez Internetu zostaje oryginał). Słucha odbioru radia fragmentami ok. 5 s; ciszę pomija.",
 trClear:"Wyczyść",trCfgT:"Ustawienia tłumacza: pobieranie programu i modelu, język mowy",trOpenL:"Tłumacz",trOpenT:"Otwórz okno tłumacza mowy (dymki z przekładem na polski). Okno nie blokuje panelu.",
 trFail:"bez przekładu (brak Internetu lub błąd) – oryginał",trOrig:"oryginał"});
Object.assign(T.en,{tTr:"Speech translator",trOn:"Turn translator on",trOff:"Turn translator off",trModel:"Model",trTiny:"tiny – fast, ~75 MB",trBase:"base – more accurate, ~140 MB",trSmall:"small – best for SSB, ~190 MB",
 trLang:"Speech language",trAuto:"detect",trTo:"Translate to",trToNo:"Transcription only",trDl:"Download",trReady:"ready",trMissing:"not downloaded",trBin:"whisper.cpp program",trDling:"Downloading",
 trNoRx:"Start the audio receive first (audio button at the top).",trNeedDl:"Download the program and model first (⚙ → Download).",trOffline:"Translator: no connection to the program.",
 trHint:"Optional: nothing is in the installer. One-time download (program about 4 MB from GitHub – whisper.cpp, MIT licence; model from Hugging Face) to %LOCALAPPDATA%\\sTRXdr\\whisper. Speech recognition works offline; translation to Polish sends only the text to translate.googleapis.com (in offline mode the original stays). Listens to radio receive in ~5 s pieces; silence is skipped.",
 trClear:"Clear",trCfgT:"Translator settings: program and model download, speech language",trOpenL:"Translator",trOpenT:"Open the speech translator window (bubbles translated to Polish). The window does not block the panel.",
 trFail:"not translated (offline or error) – original",trOrig:"original"});
// pływające okno: przeciąganie za pasek tytułu, rozciąganie za narożnik, pozycja i rozmiar zapamiętane w P[key]
function floatWin(el,key){const hd=el.querySelector(".fwhead");
  const clamp=()=>{const b=el.getBoundingClientRect();el.style.left=Math.max(0,Math.min(innerWidth-120,b.left))+"px";el.style.top=Math.max(0,Math.min(innerHeight-40,b.top))+"px"};
  const keep=()=>{if(el.hidden)return;const b=el.getBoundingClientRect();if(b.width<100)return;P[key]=[b.left,b.top,b.width,b.height].map(Math.round);save()};
  const r=P[key];if(Array.isArray(r))Object.assign(el.style,{left:r[0]+"px",top:r[1]+"px",width:r[2]+"px",height:r[3]+"px"});
  hd.addEventListener("pointerdown",e=>{if(e.button!==0||e.target.closest("button,select,input"))return;const b=el.getBoundingClientRect(),dx=e.clientX-b.left,dy=e.clientY-b.top;hd.setPointerCapture(e.pointerId);
    const mv=ev=>{el.style.left=(ev.clientX-dx)+"px";el.style.top=(ev.clientY-dy)+"px"},up=()=>{hd.removeEventListener("pointermove",mv);hd.removeEventListener("pointerup",up);clamp();keep()};
    hd.addEventListener("pointermove",mv);hd.addEventListener("pointerup",up)});
  let t=0;new ResizeObserver(()=>{clearTimeout(t);t=setTimeout(keep,300)}).observe(el);
  return {open(){el.hidden=false;clamp()},close(){el.hidden=true},get on(){return !el.hidden}}}
const TR={on:false,rx:null,sp:null,z:null,buf:[],n:0,busy:false,floor:0.003,st:null,poll:0,watch:0};
if(!P.trModel)P.trModel="base";if(!P.trLang)P.trLang="auto";
if(P.trTo===undefined)P.trTo=P.trToEn?"en":"pl"; // domyślnie na polski (2.2.0 beta miało tylko „na angielski”)
async function trStatus(){try{const r=await fetch("/api/translator/status");TR.st=await r.json()}catch(e){TR.st=null}trRender();
  clearTimeout(TR.poll);if(TR.st&&TR.st.busy)TR.poll=setTimeout(trStatus,1000)}
function trRender(){const s=TR.st,el=$("trSt");if(!el)return;
  $("trGo").textContent=TR.on?lx("trOff"):lx("trOn");$("trGo").classList.toggle("on",TR.on);$("trOpen").classList.toggle("on",TR.on||!$("trWin").hidden);
  if(!s){el.textContent=lx("trOffline");return}
  const ok=v=>v?"✓ "+lx("trReady"):"✗ "+lx("trMissing");
  el.textContent=lx("trBin")+": "+ok(s.bin)+" · tiny: "+ok(s.models&&s.models.tiny)+" · base: "+ok(s.models&&s.models.base)+" · small: "+ok(s.models&&s.models.small);
  const p=$("trProg");p.hidden=!s.busy;if(s.busy){const pc=s.total>0?Math.round(100*s.done/s.total):0;$("trProgI").style.width=pc+"%";$("trProgT").textContent=lx("trDling")+" "+(s.what||"")+" "+pc+"% ("+(s.done/1048576).toFixed(0)+" MB)"}
  if(s.err)$("trErr").textContent=s.err;$("trDl").disabled=!!s.busy}
function trBubble(j){const c=$("trChat"),el=document.createElement("div");el.className="cwmsg rx";
  el.innerHTML='<small></small><div class="pskt"></div>';el.querySelector("small").textContent=new Date().toTimeString().slice(0,8)+(P.trTo?" → "+P.trTo.toUpperCase():"");
  el.querySelector(".pskt").textContent=j.text;
  if(j.orig||j.note){const o=document.createElement("small");o.className="tro";o.textContent=j.note?lx(j.note):lx("trOrig")+": "+j.orig;el.appendChild(o)}
  c.appendChild(el);while(c.children.length>200)c.firstChild.remove();c.scrollTop=c.scrollHeight}
async function trSend(f32){const rms=Math.sqrt(f32.reduce((a,v)=>a+v*v,0)/f32.length);
  if(rms<Math.max(0.004,TR.floor*2.2)){TR.floor=0.9*TR.floor+0.1*rms;return} // bramka energii: cisza/szum pomijane
  const fn=!!(window.FONIA&&FONIA.want()); // 3.3.0: asystent fonii (fonia.js) słucha tą samą drogą – jedno rozpoznanie dla obu
  if(TR.busy||!TR.on&&!fn)return;TR.busy=true;
  try{const q=new URLSearchParams(TR.on?{model:P.trModel,lang:P.trLang,to:P.trTo||""}:{model:FONIA.model(),lang:P.fnLang||"auto",to:""});if(fn)q.set("fn","1"); // podpowiedź literowania dla whispera
    const ac=new AbortController(),tm=setTimeout(()=>ac.abort(),65000); // 2.2.2: zawieszone zapytanie nie może zablokować TR.busy na stałe
    let j;try{const r=await fetch("/api/translator/chunk?"+q,{method:"POST",body:S710A.wavEncode(f32,16000),signal:ac.signal});j=await r.json()}finally{clearTimeout(tm)}
    if(fn&&!j.busy)FONIA.heard(j);if(j.text){$("trErr").textContent="";if(TR.on)trBubble(j)}else if(j.err&&!j.busy){$("trErr").textContent=j.err}}
  catch(e){$("trErr").textContent=lx("trOffline");if(fn)FONIA.heard({err:lx("trOffline")})}finally{TR.busy=false}}
function trDetach(){try{TR.sp&&TR.sp.disconnect();TR.z&&TR.z.disconnect();TR.rx&&TR.rx.node.disconnect(TR.sp)}catch(e){}TR.sp=TR.z=TR.rx=null;TR.buf=[];TR.n=0}
function trAttach(){const rx=host&&host.rx;if(!rx||!rx.ctx||!rx.node)return false;if(TR.rx===rx)return true;trDetach();
  const ctx=rx.ctx,step=Math.max(1,Math.round(ctx.sampleRate/16000)),sp=ctx.createScriptProcessor(4096,1,1),z=ctx.createGain();z.gain.value=0;
  sp.onaudioprocess=e=>{const x=e.inputBuffer.getChannelData(0),o=new Float32Array(Math.floor(x.length/step));
    for(let i=0;i<o.length;i++){let a=0;for(let k=0;k<step;k++)a+=x[i*step+k];o[i]=a/step}
    TR.buf.push(o);TR.n+=o.length;if(TR.n>=5*16000){const f=new Float32Array(TR.n);let p=0;for(const b of TR.buf){f.set(b,p);p+=b.length}TR.buf=[];TR.n=0;trSend(f)}};
  rx.node.connect(sp);sp.connect(z);z.connect(ctx.destination);Object.assign(TR,{rx,sp,z});return true}
// 3.3.0: odbiór dźwięku wspólny dla tłumacza i asystenta fonii – działa, dopóki choć jeden jest włączony
function trListen(){const on=TR.on||!!(window.FONIA&&FONIA.on);clearInterval(TR.watch);if(!on){trDetach();return true}
  if(!trAttach())return false;TR.watch=setInterval(()=>{if(host.rx!==TR.rx)trAttach()},2000);return true}
function trToggle(){if(TR.on){TR.on=false;trListen();trRender();return}
  const s=TR.st;if(!s||!s.bin||!(s.models&&s.models[P.trModel])){showToast(lx("trNeedDl"),true);$("trCfg").hidden=false;return}
  TR.on=true;if(!trListen()){TR.on=false;trListen();showToast(lx("trNoRx"),true);return}
  $("trErr").textContent="";trRender()}
if($("trWin")){const fw=floatWin($("trWin"),"trWin");
  $("trModel").value=P.trModel;$("trLang").value=P.trLang;$("trTo").value=P.trTo;
  $("trModel").onchange=e=>{P.trModel=e.target.value;save()};$("trLang").onchange=e=>{P.trLang=e.target.value;save()};$("trTo").onchange=e=>{P.trTo=e.target.value;save()};
  $("trDl").onclick=async()=>{$("trErr").textContent="";try{const r=await fetch("/api/translator/download?model="+P.trModel,{method:"POST"}),j=await r.json();if(j.err)$("trErr").textContent=j.err}catch(e){$("trErr").textContent=lx("trOffline")}trStatus()};
  $("trGo").onclick=trToggle;$("trClr").onclick=()=>{$("trChat").innerHTML=""};
  $("trCfgB").onclick=()=>{$("trCfg").hidden=!$("trCfg").hidden};
  $("trOpen").onclick=()=>{if(fw.on)fw.close();else{fw.open();trStatus()}trRender()};
  $("trX").onclick=()=>{fw.close();trRender()}; // zamknięcie okna nie wyłącza tłumacza (przycisk pod DNF/NAR świeci, dopóki słucha)
  langHooks.push(trRender)}
