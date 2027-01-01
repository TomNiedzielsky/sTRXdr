"use strict";
// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr – aplikacja na telefon (PWA). Łączy się z sTRXdr.exe na komputerze (Tailscale / LAN), PIN wymagany.
const $=id=>document.getElementById(id);
const TT={pl:{stormT:"⚡ Możliwa burza w okolicy ok. {t} (prognoza). Pomyśl o odłączeniu anteny.",stormN:"⚡ Możliwa burza w okolicy teraz (prognoza). Pomyśl o odłączeniu anteny.",wtAl:"🔔 {c} · {f} MHz {m}",aOn:"🔊 Wyłącz odbiór audio",aOff:"🔊 Włącz odbiór audio",u8:"oszczędny dźwięk – słabe łącze (ADPCM 8 kHz, 32 kb/s)",aHint:"Dźwięk po filtrach DSP z komputera (NR AI, ANF…). Na iPhonie dotknij przycisk, żeby włączyć dźwięk.",
  keepOn:"nie wygaszaj ekranu",micPerm:"Zezwól na mikrofon (do PTT)",noHostTx:"Na komputerze nie wybrano wyjścia do radia (Ustawienia → Nadawanie) – mikrofon telefonu nie trafi do radia.",atuL:"TUNER",atuOn:"WŁ",atuOff:"WYŁ",atuTune:"STROJENIE",atuQ:"Strojenie anteny nadaje nośną przez kilka sekund. Kontynuować?",logout:"Wyloguj",noTx:"Nadawanie z telefonu wyłączone (ustaw na komputerze).",txOff:"Nadawanie z programu wyłączone na komputerze.",
  noHost:"Okno sTRXdr na komputerze musi być otwarte (audio).",ready:"Trzymaj PTT, żeby nadawać. Puść = odbiór.",https:"Mikrofon wymaga HTTPS (tailscale serve).",onair:"NADAJESZ",tMeters:"MIERNIKI",fAll:"WSZ.",fPh:"FON.",inView:"w widoku",inBand:"pasmo",allF:"wszystko",volL:"GŁOŚN.",bufL:"BUFOR",callPh:"ZNAK",exPh:"nr",mdPHONE:"FONIA",conn:"Łączenie…",
  noCat:"Brak radia (CAT) na komputerze.",dupe:"DUPE",logged:"Zapisano",tuneNeed:"Strojenie wymaga CAT na komputerze.",hold:"trzymaj",smo:"wygładzanie widma",supL:"Wspierający projekt",supJoin:"Chcesz być na tej liście? Kliknij",supBuy:"kup kawę",lvl:"poziom widma",rng:"zakres (kontrast)",specRst:"widmo domyślnie"},
 en:{stormT:"⚡ Possible thunderstorm nearby around {t} (forecast). Consider disconnecting the antenna.",stormN:"⚡ Possible thunderstorm nearby now (forecast). Consider disconnecting the antenna.",wtAl:"🔔 {c} · {f} MHz {m}",aOn:"🔊 Stop RX audio",aOff:"🔊 Start RX audio",u8:"low-bandwidth audio – weak link (ADPCM 8 kHz, 32 kb/s)",aHint:"Audio after the PC's DSP (AI NR, ANF…). On iPhone tap the button to enable sound.",
  keepOn:"keep screen on",micPerm:"Allow microphone (for PTT)",noHostTx:"No radio output selected on the PC (Settings → Transmit) – the phone microphone will not reach the radio.",atuL:"TUNER",atuOn:"ON",atuOff:"OFF",atuTune:"TUNE",atuQ:"Antenna tuning transmits a carrier for a few seconds. Continue?",logout:"Log out",noTx:"Phone TX is disabled (set it on the PC).",txOff:"Program TX is disabled on the PC.",
  noHost:"The sTRXdr window on the PC must be open (audio).",ready:"Hold PTT to transmit. Release = receive.",https:"Microphone needs HTTPS (tailscale serve).",onair:"ON AIR",tMeters:"METERS",fAll:"ALL",fPh:"PH",inView:"in view",inBand:"band",allF:"all",volL:"VOL",bufL:"BUF",callPh:"CALL",exPh:"no.",mdPHONE:"PHONE",conn:"Connecting…",
  noCat:"No radio (CAT) on the PC.",dupe:"DUPE",logged:"Logged",tuneNeed:"Tuning needs CAT on the PC.",hold:"hold",smo:"spectrum smoothing",supL:"Project supporters",supJoin:"Want to be on this list? Click",supBuy:"buy coffee",lvl:"spectrum level",rng:"range (contrast)",specRst:"spectrum defaults"}};Object.assign(TT,window.MTT||{}); // 2.2.2: 7 nowych języków (m/i18n.js)
const MLANGS=[["pl","Polski"],["en","English"],["de","Deutsch"],["ar","العربية"],["ru","Русский"],["it","Italiano"],["fr","Français"],["es","Español"],["pt","Português"]]; // 2.2.2
const navL=(navigator.language||"pl").slice(0,2).toLowerCase();
const S=Object.assign({lang:MLANGS.some(x=>x[0]===navL)?navL:"en",theme:"dark",step:"100",tab:"spots",fMode:"ALL",dxRange:"all",audio:false,u8:true,vol:200,keepOn:false,smo:50,lvl:0,rng:100},JSON.parse(localStorage.getItem("s710m")||"{}"));
const save=()=>localStorage.setItem("s710m",JSON.stringify(S));
const t=k=>(TT[S.lang]||TT.en)[k]||TT.en[k]||k; // 2.2.2: brakujący klucz → ENG
// 2.1.0: format godziny z ustawień okna PC (cfg.ui.timeFmt "24"|"12"), czas UTC.
function mHM(d,compact){const p=n=>String(n).padStart(2,"0");let h=d.getUTCHours();const m=d.getUTCMinutes();const tf=cfg&&cfg.ui&&cfg.ui.timeFmt;
  if(tf==="12"){const ap=h<12?"AM":"PM";h=h%12||12;return h+":"+p(m)+(compact?ap[0].toLowerCase():" "+ap)}return p(h)+(compact?"":":")+p(m)}
let aFrames=0,ws=null,connected=false,myId="",status=null,rig={},ptt=null,cfg=null,F=null,spots=[],logList=[];
const CATMD={"1":"LSB","2":"USB","3":"CW-U","4":"FM","5":"AM","6":"RTTY-L","7":"CW-L","8":"DATA-L","9":"RTTY-U","A":"DATA-FM","B":"FM-N","C":"DATA-U","D":"AM-N","E":"PSK","F":"DATA-FM-N"};
const BANDR=[["160",1810e3,2000e3],["80",3500e3,3800e3],["60",5351e3,5367e3],["40",7000e3,7200e3],["30",10100e3,10150e3],["20",14000e3,14350e3],["17",18068e3,18168e3],["15",21000e3,21450e3],["12",24890e3,24990e3],["10",28000e3,29700e3],["6",50000e3,52000e3]]; // zakresy pasm (jak BANDS na komputerze)
const BANDS=[["160","00"],["80","01"],["60","02"],["40","03"],["30","04"],["20","05"],["17","06"],["15","07"],["12","08"],["10","09"],["6","10"]];
function send(o){if(ws&&ws.readyState===1)ws.send(JSON.stringify(o))}
function sendBin(b){if(ws&&ws.readyState===1&&ws.bufferedAmount<64*1024)ws.send(b)}
function toast(m,err){const b=$("toast");for(const o of [...b.children])if(o.textContent===m)o.remove(); // ten sam komunikat tylko raz – stos zasłaniał przyciski
  const d=document.createElement("div");d.textContent=m;if(err)d.className="err";b.appendChild(d);setTimeout(()=>d.remove(),3500)}
// powiadomienie z Polowania: stoi, aż użytkownik je dotknie (Tomek 1.01.2027); najnowsze na górze
function alertBox(m){const d=document.createElement("div");d.textContent=m+"  ✕";d.onclick=()=>d.remove();$("alerts").prepend(d)}
let stormSeen=0; // jedna burza = jedno okienko; burza trwająca albo za mniej niż 10 minut = „teraz” (jak web/storm.js)
function stormBox(at){if(!at||at===stormSeen)return;stormSeen=at;const d=new Date(at),p=n=>String(n).padStart(2,"0");
  alertBox(at-Date.now()<600000?t("stormN"):t("stormT").replace("{t}",p(d.getHours())+":"+p(d.getMinutes())))}
const fmtVFO=hz=>{const s=String(Math.round(hz)).padStart(7,"0");return `${s.slice(0,-6)}.${s.slice(-6,-3)}.${s.slice(-3)}`};
document.documentElement.dataset.theme=S.theme;

// ---------- audio ----------
const cl=new S710Client({sendBin,onMeters:m=>{$("aInfo").textContent=`${m.buf} ms · ${m.lvl.toFixed(0)} dB${m.under?" · ⚠"+m.under:""}`},onMic:m=>{$("micLvl").style.width=Math.max(0,Math.min(100,(m.pk+60)/60*100))+"%"}});
function hello(){send({cmd:"hello",role:"phone",audio:!!S.audio,codec:S.u8?3:1,lite:true,maxFps:15,name:(navigator.userAgentData&&navigator.userAgentData.mobile?"Android":/iPhone|iPad/.test(navigator.userAgent)?"iPhone":"phone")})}
async function setAudio(on){S.audio=on;save();if(on){try{await cl.start();cl.setVol(S.vol/100)}catch(e){toast("Audio: "+e.message,true);S.audio=false}}else await cl.stop();hello();renderAudio()}
function renderAudio(){$("aBtn").textContent=S.audio?t("aOn"):t("aOff");$("aBtn").classList.toggle("on",S.audio)}
$("aBtn").onclick=()=>setAudio(!S.audio);
S.vol=Math.max(0,Math.min(500,+S.vol||0)); // YAE-29: głośność 0–500% (wzmocnienie ponad maksimum telefonu)
function showVol(){$("volV").textContent=S.vol+"%"}
$("vol").value=S.vol;showVol();$("vol").oninput=e=>{S.vol=+e.target.value;showVol();save();cl.setVol(S.vol/100)};
$("u8").checked=S.u8;$("u8").onchange=e=>{S.u8=e.target.checked;save();hello()};

// ---------- WebSocket ----------
function connect(){
  ws=new WebSocket(`${location.protocol==="https:"?"wss":"ws"}://${location.host}/ws`);ws.binaryType="arraybuffer";
  ws.onopen=()=>{connected=true;$("dot").className="dot ok";hello()};
  ws.onmessage=e=>{
    if(typeof e.data!=="string"){const b0=new Uint8Array(e.data,0,1)[0];if(b0===2)onFrame(e.data);else if(b0===0x41&&S.audio){cl.push(e.data);aFrames++;if(!cl.player)$("aInfo").textContent=`${aFrames} pkt · ${S.u8?"ADPCM 8k":"PCM 16k"}`}return}
    const m=JSON.parse(e.data);
    switch(m.type){
      case "hello":myId=m.id;break;
      case "status":status=m;rig=m.rig||{};SMV.feed(rig.sm,rig.po,rig.tx>0||rig.radioTx);onStatus();break;
      case "m":SMV.feed(m.sm,m.po,m.tx);break; // 3.0.3: S-metr co 100 ms (smval.js)
      case "ptt":onPTT(m.ptt);break;
      case "storm":stormBox(m.at);break; // ostrzeżenie o burzy z prognozy (storm.go)
      case "config":cfg=m.config;stormBox(cfg.stormAt);renderTx();renderSpan();break;
      case "spots":spots=m.spots||[];renderSpots();break;
      case "updInfo":window.onUpdInfo&&onUpdInfo(m);break; // 3.0.3: aplikacja Android (mapp.js)
      case "toast":toast(m.code==="tx_swr_err"?(S.lang==="pl"?"Nadawanie przerwane: SWR > "+m.detail+" – sprawdź antenę":"Transmission stopped: SWR > "+m.detail+" – check the antenna"):(m.code||"")+" "+(m.detail||""),/err|lost|only/.test(m.code));if(m.code==="auth_lost")location.href="/login.html?next=/m/";break;
      case "alert":alertBox(t("wtAl").replace("{c}",m.c).replace("{f}",(m.f/1e6).toFixed(3)).replace("{m}",m.md||"")+(m.k?" – "+m.k:m.n?" – "+m.n:""));break; // 3.3.0: lista znaków (watch.go)
      case "logAdded":loadLog();break;
    }};
  ws.onclose=ev=>{connected=false;$("dot").className="dot";release("ws");setTimeout(async()=>{try{const r=await fetch("/api/whoami",{cache:"no-store"});const j=await r.json();if(!j.auth){location.href="/login.html?next=/m/";return}}catch(e){}connect()},1500)};
}

// ---------- widmo ----------
const spec=$("spec"),sc=spec.getContext("2d"),wf=$("wf"),wc=wf.getContext("2d");
let bins=null,avg=null,lastStart=0,lastSpan=0,lo=60,hi=200,lo0=60,hi0=200;
// Oś widma: współczynnik k=0.93 (jak na komputerze) – pokazujemy środkowe 93% ramki.
const KAX=0.93;
// YAE-25: okno widoku jak na komputerze (viewwin.js + zoomWin w app.js): nominalny span = ramka·0,93, „wycinek” z 500 kHz (FT-710), powiększenie programu ×1/2/4/8.
const CROP_HZ=300000,ZS=[1,2,4,8];
function V(){const span=F.end-F.start,nom=span*KAX;let s=F.start+span*(1-KAX)/2,sp=nom;
  if(S.crop&&F.span===8&&radioId()==="ft710"&&nom>CROP_HZ){s+=F.fam===2?0:(nom-CROP_HZ)/2;sp=CROP_HZ}
  const z=+S.zoom||1;if(z>1){const zp=sp/z;let zs=((rig&&rig.fa)||F.vfo||s+sp/2)-zp/2;zs=Math.max(s,Math.min(s+sp-zp,zs));s=zs;sp=zp}
  return {s,sp}}
const LUT=(()=>{const st=[[0,0,0,0],[.12,0,0,60],[.3,0,40,160],[.45,0,150,220],[.6,40,220,120],[.72,240,240,40],[.86,255,120,0],[.95,255,20,20],[1,255,255,255]];const o=[];
  for(let i=0;i<256;i++){const x=i/255;let k=0;while(k<st.length-2&&x>st[k+1][0])k++;const a=st[k],b=st[k+1],u=Math.max(0,Math.min(1,(x-a[0])/(b[0]-a[0])));o.push([a[1]+(b[1]-a[1])*u|0,a[2]+(b[2]-a[2])*u|0,a[3]+(b[3]-a[3])*u|0])}return o})();
function onFrame(buf){
  const dv=new DataView(buf),n=dv.getUint16(34,true);
  F={flags:dv.getUint8(1),span:dv.getUint8(2),op:dv.getUint8(3),fam:dv.getUint8(4),sm:dv.getUint8(5),start:dv.getUint32(8,true),end:dv.getUint32(12,true),vfo:dv.getUint32(16,true),n};
  const b=new Uint8Array(buf,36,n); if(b[0]>b[1]+25)b[0]=b[1];
  if(!avg||avg.length!==n){avg=Float32Array.from(b)}else{const a=(+S.smo||0)/100;for(let i=0;i<n;i++)avg[i]=avg[i]*a+b[i]*(1-a)}
  const s=Array.from(b).sort((x,y)=>x-y);lo0=lo0*0.9+(s[n>>1]-12)*0.1;hi0=hi0*0.9+Math.max(s[n>>1]+60,s[n-1]+15)*0.1;
  {const c=(lo0+hi0)/2-(+S.lvl||0),h=(hi0-lo0)/2*100/(+S.rng||100);lo=c-h;hi=c+h}
  bins=b; drawSpec(); pushWF(); 
}
function size(c){const d=devicePixelRatio||1,W=c.clientWidth,H=c.clientHeight;if(c.width!==Math.round(W*d)||c.height!==Math.round(H*d)){c.width=Math.round(W*d);c.height=Math.round(H*d)}return [c.width,c.height,d]}
// 3.0.3: sweep S-metrem – przyciski nad widmem i okienko ustawień (sweepui.js)
const swUI=SweepUI({host:document.querySelector("section.scope"),tab:$("swTab"),send,lang:()=>S.lang});
function drawSpec(){
  const [W,H,d]=size(spec);sc.clearRect(0,0,W,H);if(!F||!avg)return;
  const n=avg.length,v=V();swUI.view(v.s,v.s+v.sp);const span=v.sp,VS=v.s,bw=(F.end-F.start)/n,X=i=>(F.start+(i+.5)*bw-VS)/span*W,y=v=>H-Math.max(0,Math.min(1,(v-lo)/(hi-lo)))*H*0.92;
  sc.strokeStyle="rgba(255,255,255,.06)";sc.lineWidth=1;sc.fillStyle="rgba(200,190,170,.6)";sc.font=`${10*d}px ui-monospace,monospace`;
  const step=[1e3,2e3,5e3,1e4,2e4,5e4,1e5,2e5,5e5].find(s=>span/s<=6)||1e6;
  for(let f=Math.ceil(VS/step)*step;f<VS+span;f+=step){const x=(f-VS)/span*W;sc.beginPath();sc.moveTo(x,0);sc.lineTo(x,H);sc.stroke();sc.fillText((f/1e6).toFixed(step>=1e4?2:3),x+2,H-3)}
  // filtr
  const md=CATMD[rig.md]||"";let a=-1500,bb=1500;if(/LSB|DATA-L|RTTY-L/.test(md)){a=-2700;bb=0}else if(/USB|DATA-U|RTTY-U|PSK/.test(md)){a=0;bb=2700}else if(/CW/.test(md)){a=-250;bb=250}
  const vf=rig.connected&&rig.fa?rig.fa:F.vfo; sc.fillStyle="rgba(120,200,255,.12)";sc.fillRect((vf+a-VS)/span*W,0,(bb-a)/span*W,H);
  const g=sc.createLinearGradient(0,0,0,H);g.addColorStop(0,"rgba(255,180,60,.5)");g.addColorStop(1,"rgba(255,180,60,.03)");
  sc.beginPath();sc.moveTo(0,H);for(let i=0;i<n;i++)sc.lineTo(X(i),y(avg[i]));sc.lineTo(W,H);sc.closePath();sc.fillStyle=g;sc.fill();
  sc.beginPath();for(let i=0;i<n;i++){const x=X(i);i?sc.lineTo(x,y(avg[i])):sc.moveTo(x,y(avg[i]))}sc.strokeStyle="#ffe2a6";sc.lineWidth=1.2*d;sc.stroke();
  // spoty
  sc.font=`bold ${10*d}px ui-monospace,monospace`;const ends=[-1e9,-1e9,-1e9];
  const vis=spots.filter(s=>s.f>=VS&&s.f<=VS+span&&(S.fMode==="ALL"||s.md===S.fMode)).sort((a,b)=>a.f-b.f);
  for(const s of vis){const x=(s.f-VS)/span*W,w=sc.measureText(s.c).width+4*d;const row=ends.findIndex(e=>e<x);
    sc.fillStyle="rgba(255,210,122,.35)";sc.fillRect(x,0,1,H);if(row<0)continue;ends[row]=x+w;
    sc.fillStyle="rgba(255,210,122,.95)";sc.fillText(s.c,x+2,(11+row*12)*d)}
  const xv=(vf-VS)/span*W;sc.strokeStyle="#ff4d3d";sc.lineWidth=1.5*d;sc.beginPath();sc.moveTo(xv,0);sc.lineTo(xv,H);sc.stroke();
}
function pushWF(){
  const [W,H]=size(wf);if(!F||!bins)return;const vw=V(),span=vw.sp;
  let dx=0;if(lastSpan===span&&lastStart&&vw.s!==lastStart)dx=-Math.round((vw.s-lastStart)/span*W);else if(lastSpan&&lastSpan!==span){wc.fillStyle="#000";wc.fillRect(0,0,W,H)}
  lastStart=vw.s;lastSpan=span;
  wc.drawImage(wf,0,0,W,H-2,dx,2,W,H-2); // przesuń w dół o 2 px (i w bok przy strojeniu)
  if(dx>0){wc.fillStyle="#000";wc.fillRect(0,2,dx,H)}else if(dx<0){wc.fillStyle="#000";wc.fillRect(W+dx,2,-dx,H)}
  const img=wc.createImageData(W,2),n=bins.length,k=255/Math.max(5,(hi-lo)*0.85);
  for(let x=0;x<W;x++){const i=Math.max(0,Math.min(n-1,Math.floor((vw.s+x/W*span-F.start)/(F.end-F.start)*n)));let v=(bins[i]-lo-4)*k;v=v<0?0:v>255?255:v|0;const c=LUT[v];for(let r=0;r<2;r++){const o=(r*W+x)*4;img.data[o]=c[0];img.data[o+1]=c[1];img.data[o+2]=c[2];img.data[o+3]=255}}
  wc.putImageData(img,0,0);
}
// strojenie: dotknięcie = środek filtra, przeciągnięcie = przesuwanie, pokrętło
function canTune(){return rig&&rig.connected}
let tuneHz=0,tuneT=0,tunePend=0,tuneTimer=0;
function curVfo(){if(Date.now()-tuneT<800&&tuneHz)return tuneHz;return rig.connected&&rig.fa?rig.fa:(F?F.vfo:0)}
function tuneTo(hz){if(!canTune()){toast(t("tuneNeed"),true);return}hz=Math.round(hz);tuneHz=hz;tuneT=Date.now();tunePend=hz;$("vfo").textContent=fmtVFO(hz);
  if(!tuneTimer)tuneTimer=setTimeout(tuneFlush,60)}
function tuneFlush(){clearTimeout(tuneTimer);tuneTimer=0;if(tunePend){send({cmd:"tune",hz:tunePend});tunePend=0}}
for(const c of [spec,wf]){let sx=0,sv=0,moved=false,id=null;
  c.addEventListener("pointerdown",e=>{id=e.pointerId;try{c.setPointerCapture(id)}catch(_){}sx=e.clientX;sv=curVfo();moved=false});
  c.addEventListener("pointermove",e=>{if(id!==e.pointerId||!F)return;const dx=e.clientX-sx;if(Math.abs(dx)>6)moved=true;if(moved){const st=+S.step;const hz=sv-dx/c.clientWidth*V().sp;tuneTo(Math.round(hz/st)*st)}});
  c.addEventListener("pointerup",e=>{if(id!==e.pointerId)return;id=null;if(!moved&&F){
    if(canTune())swUI.specTap(); // 3.0.3 (t1045u): sweep staje, obraz zamrożony
    // dotknięcie spotu?
    const vv=V(),f=vv.s+(e.offsetX/c.clientWidth)*vv.sp;const near=spots.find(s=>Math.abs(s.f-f)<vv.sp/40);
    if(near&&c===spec&&e.offsetY<50){spotTune(near);return}
    const md=CATMD[rig.md]||"";let off=0;if(/LSB|DATA-L|RTTY-L/.test(md))off=1500;else if(/USB|DATA-U|RTTY-U|PSK/.test(md))off=-1500;
    const st=+S.step;tuneTo(Math.round((f+off)/st)*st)}});
}
// pokrętło
{const k=$("knob");let a0=null,acc=0,ang=0,id=null;
  const angle=e=>{const r=k.getBoundingClientRect();return Math.atan2(e.clientY-(r.top+r.height/2),e.clientX-(r.left+r.width/2))*180/Math.PI};
  k.addEventListener("pointerdown",e=>{id=e.pointerId;try{k.setPointerCapture(id)}catch(_){}a0=angle(e)});
  k.addEventListener("pointermove",e=>{if(id!==e.pointerId)return;const a=angle(e);let d=a-a0;if(d>180)d-=360;if(d<-180)d+=360;a0=a;acc+=d;ang+=d;$("kdot").style.transform=`rotate(${ang}deg)`;
    const n=Math.trunc(acc/12);if(n){acc-=n*12;const st=+S.step;tuneTo(Math.round(curVfo()/st)*st+n*st);if(navigator.vibrate)navigator.vibrate(4)}});
  k.addEventListener("pointerup",()=>id=null);k.addEventListener("pointercancel",()=>id=null);}
function seg(id,key,cb){const el=$(id);const upd=()=>el.querySelectorAll("button").forEach(b=>b.classList.toggle("on",b.dataset.v===String(S[key])));el.addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;S[key]=b.dataset.v;save();upd();cb&&cb(b.dataset.v)});upd();return upd}
seg("stepSeg","step",v=>$("kstep").textContent=(+v>=1000?(+v/1000)+" kHz":v+" Hz"));$("kstep").textContent=(+S.step>=1000?(+S.step/1000)+" kHz":S.step+" Hz");
$("modeSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;if(!canTune()){toast(t("tuneNeed"),true);return}let v=b.dataset.v;if(v==="3"&&rig.md==="3")v="7";else if(v==="C"&&rig.md==="C")v="8";send({cmd:"mode",value:v})});
$("bands").innerHTML=BANDS.map(([n,c])=>`<button data-c="${c}">${n}</button>`).join("");
$("bands").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;if(!canTune()){toast(t("tuneNeed"),true);return}send({cmd:"band",value:b.dataset.c})});
seg("tabs","tab",v=>{showTab();if(v==="log")loadLog()});function showTab(){document.querySelectorAll(".pane").forEach(p=>p.classList.toggle("on",p.id==="p-"+S.tab))}showTab();
seg("fMode","fMode",renderSpots);seg("dxRange","dxRange",renderSpots);

// ---------- stan ----------
function onStatus(){
  const s=status;swUI.update(s.sweep);$("srcChip").textContent=(s.source||"").toUpperCase();
  const vf=Date.now()-tuneT<800&&tuneHz?tuneHz:(rig.connected&&rig.fa?rig.fa:(F?F.vfo:0));if(vf)$("vfo").textContent=fmtVFO(vf);
  $("mode").textContent=CATMD[rig.md]||"—";renderSpan();
  const tx=rig.tx>0;$("mLbl").textContent=tx?"PO":"S";
  $("modeSeg").querySelectorAll("button").forEach(b=>{const x=b.dataset.v,m=rig.md;b.classList.toggle("on",x===m||(x==="3"&&m==="7")||(x==="C"&&m==="8"))});
  const NV=new Set(["S","PO","SWR","ALC","COMP","VDD","IDD"]); // 1.0.6: bez surowych liczb przy tych paskach
  $("meters").innerHTML=[["S",rig.sm],["PO",rig.po],["SWR",rig.swr],["ALC",rig.alc],["COMP",rig.comp],["VDD",rig.vdd],["IDD",rig.idd]].map(([n,x])=>`<div class="mt${NV.has(n)?" nv":""}"><span class="lbl">${n}</span><div class="mbar"><i style="width:${x>0?Math.min(100,x/255*100):0}%"></i></div>${NV.has(n)?"":`<b class="mono">${x>=0?x:"—"}</b>`}</div>`).join("");
  if(s.logVer!==logVerSeen){logVerSeen=s.logVer;if(S.tab==="log")loadLog()}
  onPTT(s.ptt);renderTx();
  $("ver").textContent="sTRXdr "+s.version;
}
let logVerSeen=-1;
// S-metr: płynne wskazanie i kropka szczytu (2 s) – wspólna balistyka smval.js (3.0.3); skala 1…9, +10, +20, +60 (S9 ≈ 130, +60 ≈ 255)
{const pos=[1,3,5,7,9].map(x=>130*x/9/255).concat([10,20,60].map(d=>(130+125*d/60)/255));document.querySelectorAll("#sscale span").forEach((e,i)=>e.style.left=(pos[i]*100)+"%")}
SMV.meter(r=>r.tx?r.po:r.sm,(smA,smP,tx)=>{
  $("sm").style.width=Math.min(100,smA/255*100)+"%";$("smPk").style.left=Math.min(100,smP/255*100)+"%";$("sscale").style.visibility=tx?"hidden":"";
  $("smV").textContent=tx?"":(smA<=130?"S"+Math.round(smA/130*9):"+"+Math.round((smA-130)/125*60))});
function renderSpots(){
  // YAE-29: zakres jak na komputerze – w widoku / pasmo / wszystko (domyślnie wszystko, jak dotąd); przy wybranej emisji „w widoku” = całe pasmo
  const list=spots.filter(s=>S.fMode==="ALL"||s.md===S.fMode), vf=curVfo(), bd=BANDR.find(b=>vf>=b[1]-20e3&&vf<=b[2]+20e3);
  const rng=S.dxRange==="view"&&S.fMode!=="ALL"?"band":S.dxRange;
  let vis;
  if(rng==="view"&&F){const cur=[F.start-50e3,F.end+50e3];vis=[...list.filter(s=>s.f>=cur[0]&&s.f<=cur[1]),...list.filter(s=>!(s.f>=cur[0]&&s.f<=cur[1])).slice(-80)]}
  else if(rng==="band"&&bd)vis=list.filter(s=>s.f>=bd[1]-20e3&&s.f<=bd[2]+20e3);
  else vis=list;
  $("spots").innerHTML=vis.map((s,i)=>{const d=new Date(s.t);return `<div class="sp1" data-f="${+s.f}" data-md="${mEsc(s.md)}" data-c="${mEsc(s.c)}"><span class="f">${(s.f/1000).toFixed(1)}</span><span class="c">${mEsc(s.c)}</span><span class="t">${mHM(d,true)}</span><span class="m">${s.md&&!(s.m||"").toUpperCase().startsWith(s.md)?mEsc(TT[S.lang]["md"+s.md]||s.md)+" · ":""}${mEsc(s.m||"")}</span></div>`}).join("");
}
// najpierw częstotliwość, potem emisja (jak spotClick w app.js)
function spotTune(s){tuneTo(s.f);tuneFlush();if(canTune()){const m=s.md==="CW"?"3":s.md==="DIGI"?"C":s.md==="PHONE"?(s.f<10e6&&!(s.f>5e6&&s.f<5.5e6)?"1":"2"):"";if(m&&m!==rig.md)send({cmd:"mode",value:m})}$("lCall").value=s.c}
$("spots").addEventListener("click",e=>{const r=e.target.closest(".sp1");if(r)spotTune({f:+r.dataset.f,md:r.dataset.md,c:r.dataset.c})});

// ---------- PTT (tylko przytrzymanie, beat co 150 ms; zerwanie połączenia = TX0 na serwerze < 1 s) ----------
let held=false,beatT=0;
function txReason(){if(!cfg||!cfg.tx||!cfg.tx.enabled)return t("txOff");if(!cfg.remote||!cfg.remote.allowTx)return t("noTx");if(!rig.connected)return t("noCat");if(status&&status.audio&&!status.audio.host)return t("noHost");if(status&&status.audio&&status.audio.host&&status.audio.hostTx===false)return t("noHostTx");if(!window.isSecureContext)return t("https");return ""}
function renderTx(){const r=txReason();$("ptt").classList.toggle("dis",!!r);$("txInfo").textContent=ptt&&ptt.on&&ptt.owner===myId?t("onair"):(r||t("ready"));$("pttS").textContent=r?"":t("hold")}
let micBusy=null;
function micWarm(){if(cl.mic||micBusy||txReason())return micBusy;micBusy=cl.micStart(S.u8?2:1).catch(e=>{toast("Mic: "+e.message,true);throw e}).finally(()=>{setTimeout(()=>micBusy=null,0)});return micBusy}
// Pierwsze dotknięcie ekranu przygotowuje mikrofon (zgoda przeglądarki), żeby PTT działał od pierwszego naciśnięcia.
document.addEventListener("pointerdown",e=>{if(!e.target.closest("#ptt"))try{const p=micWarm();p&&p.catch(()=>{})}catch(_){}},{capture:true});
// 2.3.0-test4: własne nadawanie – odsłuch wyciszony (tylko wzmocnienie 0), powrót ok. 100 ms po puszczeniu PTT; bez zatrzymywania i buforowania strumienia
let rxMuteT=0;function rxMute(on){clearTimeout(rxMuteT);if(on)cl.setVol(0);else rxMuteT=setTimeout(()=>cl.setVol(S.vol/100),100)}
function press(){
  if(held)return;const r=txReason();if(r){toast(r,true);return}
  held=true;rxMute(true);$("ptt").classList.add("on");
  send({cmd:"ptt",on:true}); clearInterval(beatT); beatT=setInterval(()=>send({cmd:"beat"}),150);
  if(navigator.vibrate)navigator.vibrate(30);
  if(cl.mic){cl.micOn=true;return}
  const p=micWarm()||Promise.reject(new Error("mic"));
  p.then(()=>{if(held)cl.micOn=true}).catch(()=>release("mic"));
}
function release(why){if(!held)return;if((why==="blur"||why==="lostpointercapture")&&micBusy)return;held=false;rxMute(false);clearInterval(beatT);cl.micOn=false;send({cmd:"ptt",on:false});$("ptt").classList.remove("on")}
{const b=$("ptt");b.addEventListener("pointerdown",e=>{e.preventDefault();try{b.setPointerCapture(e.pointerId)}catch(_){}press()});
  for(const ev of ["pointerup","pointercancel","lostpointercapture"])b.addEventListener(ev,()=>release(ev));b.addEventListener("contextmenu",e=>e.preventDefault())}
document.addEventListener("visibilitychange",()=>{if(document.hidden)release("hidden")});
window.addEventListener("pagehide",()=>release("hide"));window.addEventListener("blur",()=>release("blur"));
let onairT=0;
function onPTT(p){if(!p)return;const was=ptt&&ptt.on;ptt=p;const mine=p.on&&p.owner===myId;
  if(!p.on&&held){release("server");if(p.reason&&!/puszczony/.test(p.reason))toast("TX0: "+p.reason,true)}
  $("onair").classList.toggle("on",!!p.on);document.body.classList.toggle("txon",!!p.on);$("ptt").classList.toggle("on",mine||held);
  clearInterval(onairT);if(p.on){const f=()=>{const s=Math.floor((Date.now()-p.since)/1000);$("onairT").textContent=`${Math.floor(s/60)}:${String(s%60).padStart(2,"0")} / ${Math.floor((p.maxSec||180)/60)}:${String((p.maxSec||180)%60).padStart(2,"0")}${p.kind!=="remote"?" ("+(p.kind==="keyer"?"KEYER":"PC")+")":""}`};f();onairT=setInterval(f,500)}
  renderTx()}

// ---------- log ----------
async function loadLog(){try{const r=await fetch("/api/log",{cache:"no-store"});logList=await r.json()||[]}catch(e){return}
  $("log").innerHTML=logList.slice(0,100).map(q=>`<div class="lq"><span class="mono">${mHM(new Date(q.t))}</span><b>${q.call}</b><span class="mono">${(q.f/1e6).toFixed(3)}</span><span>${q.mode}</span></div>`).join("");dupe()}
function band(){const f=curVfo()/1e3;const B=[["160m",1800,2000],["80m",3500,4000],["60m",5250,5450],["40m",7000,7300],["30m",10100,10150],["20m",14000,14350],["17m",18068,18168],["15m",21000,21450],["12m",24890,24990],["10m",28000,29700],["6m",50000,54000]];const b=B.find(x=>f>=x[1]&&f<=x[2]);return b?b[0]:""}
function dupe(){const c=$("lCall").value.trim().toUpperCase();const d=c&&logList.some(q=>q.call===c&&q.band===band());$("lDupe").textContent=d?t("dupe"):"";$("lCall").style.borderColor=d?"var(--red)":""}
$("lCall").addEventListener("input",dupe);
$("lAdd").onclick=()=>{const c=$("lCall").value.trim().toUpperCase();if(!c)return;const md={"1":"SSB","2":"SSB","3":"CW","7":"CW","5":"AM","4":"FM"}[rig.md]||"DATA";
  send({cmd:"logAdd",qso:{call:c,f:curVfo(),mode:md,band:band(),rsts:"59",rstr:"59",exs:String(logList.length+1).padStart(3,"0"),exr:$("lEx").value.trim()}});$("lCall").value="";$("lEx").value="";toast(t("logged")+" "+c);setTimeout(loadLog,400)};

// ---------- menu ----------
$("menuBtn").onclick=()=>$("menu").classList.add("on");$("closeMenu").onclick=()=>$("menu").classList.remove("on");
$("menu").addEventListener("click",e=>{if(e.target===$("menu"))$("menu").classList.remove("on")});
{const ls=$("langSel");for(const [v,n] of MLANGS){const o=document.createElement("option");o.value=v;o.textContent=v.toUpperCase()+" · "+n;ls.appendChild(o)}
 ls.value=S.lang;ls.onchange=()=>{S.lang=ls.value;save();texts()}}
$("themeBtn").onclick=()=>{S.theme=S.theme==="dark"?"light":"dark";save();document.documentElement.dataset.theme=S.theme};
$("logout").onclick=async()=>{release("logout");await fetch("/api/logout",{method:"POST"});location.href="/login.html?next=/m/"};
function relLevel(){const c=(lo0+hi0)/2-(+S.lvl||0),h=(hi0-lo0)/2*100/(+S.rng||100);lo=c-h;hi=c+h;$("lvlV").textContent=S.lvl;$("rngV").textContent=S.rng;drawSpec()}
for(const k of ["smo","lvl","rng"]){$(k).value=S[k];$(k).oninput=e=>{S[k]=+e.target.value;save();if(k==="smo")drawSpec();else relLevel()}}relLevel();
$("specRst").onclick=()=>{S.smo=50;S.lvl=0;S.rng=100;save();for(const k of ["smo","lvl","rng"])$(k).value=S[k];relLevel()};
$("micPerm").onclick=async()=>{try{await cl.micStart(S.u8?2:1);toast("🎙 OK")}catch(e){toast("Mic: "+e.message,true)}};
let wake=null;async function keep(){try{if(S.keepOn&&navigator.wakeLock&&!wake){wake=await navigator.wakeLock.request("screen");wake.addEventListener("release",()=>wake=null)}else if(!S.keepOn&&wake){wake.release();wake=null}}catch(e){}}
$("keepOn").checked=S.keepOn;$("keepOn").onchange=e=>{S.keepOn=e.target.checked;save();keep()};document.addEventListener("visibilitychange",()=>{if(!document.hidden)keep()});
const TABL={pl:"POZIOM",en:"LEVEL",de:"PEGEL",ar:"المستوى",ru:"УРОВЕНЬ",it:"LIVELLO",fr:"NIVEAU",es:"NIVEL",pt:"NÍVEL"};
function texts(){document.documentElement.lang=S.lang;document.documentElement.dir=S.lang==="ar"?"rtl":"ltr";document.querySelectorAll("[data-t]").forEach(e=>{e.textContent=t(e.dataset.t)});document.querySelectorAll("[data-tp]").forEach(e=>{e.placeholder=t(e.dataset.tp)});document.querySelectorAll("[data-tl]").forEach(e=>{const v=t(e.dataset.tl);e.title=v;e.setAttribute("aria-label",v)});if(typeof renderSpots==="function")try{renderSpots()}catch(e){};$("u8L").textContent=t("u8");$("aHint").textContent=t("aHint");$("keepOnL").textContent=t("keepOn");$("micPermL").textContent=t("micPerm");$("logoutL").textContent=t("logout");$("smoL").textContent=t("smo");$("specRstL").textContent=t("specRst");$("lvlL").textContent=t("lvl");$("rngL").textContent=S.lang==="pl"?"zakres":t("rng").replace(/\s*\(.*\)/,"");$("tabLevel").textContent=TABL[S.lang]||TABL.en;renderAudio();renderTx();document.documentElement.lang=S.lang;if(typeof renderSpan==="function")renderSpan()}
setInterval(()=>{const d=new Date();$("utc").textContent=mHM(d)+"Z"},1000);
window.addEventListener("resize",()=>{drawSpec()});
if("serviceWorker" in navigator&&window.isSecureContext)navigator.serviceWorker.register("/m/sw.js",{scope:"/m/"}).catch(()=>{});
// ---------- YAE-25: SPAN (jak na komputerze: cmd cat SS05…) + − / + o jeden krok ----------
const SPANS=[["3","10k"],["4","20k"],["5","50k"],["6","100k"],["7","200k"],["8c","wycinek"],["8","500k"],["9","1M"]];
function radioId(){const r=cfg&&cfg.radio;return r&&((r.caps&&r.caps.id)||(r.conf&&r.conf.model))||""}
// belka SPAN widoczna jak na komputerze (radio.js): widmo z radia albo FTDX101D z SDR, jeśli radio ma sterowanie spanem
function spanBarOn(){const r=cfg&&cfg.radio;if(!r||!r.conf)return false;const h=(r.caps&&r.caps.has)||{},id=radioId();
  return h.spanCtl!==false&&(r.conf.scope==="builtin"||((id==="ftdx101d"||id==="ftdx10")&&(r.conf.scope==="sdr"||r.conf.scope==="acc")))}
function spanList(){return SPANS.map(x=>x[0]).filter(v=>v!=="8c"||radioId()==="ft710")}
function curSpanV(){const x=(rig&&rig.x&&rig.x.SS05)||"";const si=x.length>=5?x.slice(4,5):(F?String(F.span):"");return si==="8"&&S.crop&&radioId()==="ft710"?"8c":si}
function setSpan(v){if(!canTune()){toast(t("tuneNeed"),true);return}S.crop=v==="8c";save();send({cmd:"cat",value:"SS05"+(S.crop?"8":v)+"0000;"});renderSpan()}
// − zawęża, + poszerza: najpierw powiększenie programu (×8…×1), potem kolejne wartości SPAN radia
function spanStep(d){const z=+S.zoom||1;let zi=ZS.indexOf(z);if(zi<0)zi=0;
  const setZ=i=>{S.zoom=ZS[i];save();renderSpan();if(F)drawSpec()};
  if(d<0){if(spanBarOn()){const l=spanList(),i=l.indexOf(curSpanV());if(i>0){setSpan(l[i-1]);return}}if(zi<ZS.length-1)setZ(zi+1);return}
  if(zi>0){setZ(zi-1);return}
  if(spanBarOn()){const l=spanList(),i=l.indexOf(curSpanV());if(i>=0&&i<l.length-1)setSpan(l[i+1])}}
function renderSpan(){const bar=$("spanBar");if(!bar)return;const on=spanBarOn(),id=radioId(),seg=$("spanSeg");
  bar.classList.toggle("nobar",!on);
  const key=id+"|"+S.lang;if(seg.dataset.k!==key){seg.dataset.k=key;seg.innerHTML=SPANS.map(([v,n])=>`<button data-v="${v}"${v==="8c"&&id!=="ft710"?" hidden":""}>${v==="8c"?(S.lang==="pl"?"wycinek":"crop"):n}</button>`).join("")}
  const cur=curSpanV();seg.querySelectorAll("button").forEach(b=>b.classList.toggle("on",b.dataset.v===cur));
  const z=+S.zoom||1;$("span").innerHTML=F?((F.end-F.start)/1000)+" kHz"+(z>1?" <span class=\"spanzv\">×"+z+"</span>":""):""}
$("spanSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(b)setSpan(b.dataset.v)});
$("spanMinus").onclick=()=>spanStep(-1);$("spanPlus").onclick=()=>spanStep(1);
texts();connect();keep();renderSpan();
if(S.audio){S.audio=false;renderAudio()} // przeglądarka wymaga dotknięcia, żeby włączyć dźwięk
setInterval(()=>{if(window.__errs&&__errs.length)document.body.dataset.errs=__errs.slice(0,8).join(" | ")},2000);

// 2.0.0 (t535): skrzynka antenowa z telefonu – WŁ/WYŁ (AC000/AC001 – Yaesu AC P3, IC-7300 CI-V 1C 01 00/01) i STROJENIE
// (AC003 → serwer: TuneATU z zabezpieczeniami TX – nadawanie włączone, zgoda na TX z telefonu, potwierdzenie).
{const w=document.createElement("div");w.className="row atu";w.innerHTML=`<span class="lbl" id="atuL"></span><div class="seg sm" id="atuSeg"><button data-v="1" id="atuOnB"></button><button data-v="0" id="atuOffB"></button></div><button class="btn warn" id="atuTuneB"></button>`;
 const ctl=document.querySelector(".ctlr");if(ctl)ctl.appendChild(w);
 const tx=()=>{$("atuL").textContent=t("atuL");$("atuOnB").textContent=t("atuOn");$("atuOffB").textContent=t("atuOff");$("atuTuneB").textContent=t("atuTune")};tx();
 const ot=window.texts;if(typeof texts==="function"){const o=texts;texts=function(){o.apply(this,arguments);tx()}}
 $("atuSeg").addEventListener("click",e=>{const b=e.target.closest("button");if(!b)return;if(!rig||!rig.connected){toast(t("noCat"),true);return}send({cmd:"cat",value:"AC00"+b.dataset.v+";"})});
 $("atuTuneB").onclick=()=>{const r=txReason();if(r&&r!==t("noHostTx")){toast(r,true);return}if(!confirm(t("atuQ")))return;send({cmd:"atuTune",confirm:true})};
 setInterval(()=>{const x=(rig&&rig.x&&rig.x.AC)||"",on=x.slice(-1)==="1"||x.slice(-1)==="2";document.querySelectorAll("#atuSeg button").forEach(b=>b.classList.toggle("on",(b.dataset.v==="1")===on&&!!x))},700)}
// 3.0.5: oczyszczanie tekstu ze spotów przed wstawieniem na stronę (jak esc() w web/app.js, którego telefon nie ładuje)
function mEsc(t){return String(t??"").replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]))}
