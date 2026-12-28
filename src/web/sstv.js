// SPDX-License-Identifier: GPL-3.0-only
// SSTV (1.0.3): odbiór na żywo (tryb rozpoznany z VIS), nadawanie obrazu z dysku, galeria z eksportem PNG.
(function(){
Object.assign(T.pl,{sstvRx:"Odbiór",sstvAbort:"Przerwij odbiór",sstvClearL:"Wyczyść ekran",sstvDelL:"Usuń zaznaczone",sstvDelQ:"Usunąć zaznaczone obrazy z galerii?",sstvTxH:"Nadawanie",sstvPick:"Wybierz obraz…",sstvModeL:"Tryb",sstvOv:"znak na obrazie",
  sstvSend:"Nadaj",sstvGal:"Galeria",sstvAll:"Zaznacz wszystkie",sstvExport:"Eksportuj PNG",sstvAuto:"Auto – jak ostatni odebrany",sstvWait:"czekam na obraz (VIS)…",sstvRxAuto:"Auto – rozpoznaj sam",sstvUnk:"Nieobsługiwany tryb SSTV",
  sstvOff:"moduł wyłączony",sstvNoImg:"Najpierw wybierz obraz.",sstvSel:"Zaznacz obrazy w galerii.",sstvSaved:"Zapisano obraz SSTV w galerii.",sstvExpOk:"Wyeksportowano obrazy:",
  sstvTxOn:"Nadawanie SSTV",sstvEmpty:"Brak odebranych obrazów.",modeOnSstv:"Moduł SSTV włączony – radio ustawione wg „Ustawienia SSTV”.",sstv_err:"SSTV:",sstvConfirm:"Nadać obraz SSTV?",
  sstvConfirmD:"Tryb {m}, ok. {s} s nadawania ciągłego. Stop TX lub Esc przerywa."});
Object.assign(T.en,{sstvRx:"Receive",sstvAbort:"Abort receive",sstvClearL:"Clear screen",sstvDelL:"Delete selected",sstvDelQ:"Delete the selected images from the gallery?",sstvTxH:"Transmit",sstvPick:"Choose image…",sstvModeL:"Mode",sstvOv:"callsign on image",
  sstvSend:"Send",sstvGal:"Gallery",sstvAll:"Select all",sstvExport:"Export PNG",sstvAuto:"Auto – as last received",sstvWait:"waiting for image (VIS)…",sstvRxAuto:"Auto – detect",sstvUnk:"Unsupported SSTV mode",
  sstvOff:"module off",sstvNoImg:"Choose an image first.",sstvSel:"Select images in the gallery.",sstvSaved:"SSTV image saved to gallery.",sstvExpOk:"Exported images:",
  sstvTxOn:"SSTV transmit",sstvEmpty:"No received images.",modeOnSstv:"SSTV module on – radio set by “SSTV conf”.",sstv_err:"SSTV:",sstvConfirm:"Send SSTV image?",
  sstvConfirmD:"Mode {m}, about {s} s of continuous TX. Stop TX or Esc aborts."});
const MODES={"Martin M1":[320,256,115],"Martin M2":[320,256,59],"Scottie S1":[320,256,110],"Scottie S2":[320,256,72],"Scottie DX":[320,256,270],"Robot 36":[320,240,37],"Robot 72":[320,240,73],"PD50":[320,256,51],"PD90":[320,256,91],"PD120":[640,496,127],"PD160":[512,400,161],"PD180":[640,496,188],"PD240":[640,496,248],"PD290":[800,616,289]};
const S={last:"",items:[],sel:new Set(),src:null,rx:null,txTill:0};
const cv=$("sstvCv"),cx=cv.getContext("2d"),tcv=$("sstvTxCv"),tcx=tcv.getContext("2d");
function blank(c,x){x.fillStyle="#05080c";x.fillRect(0,0,c.width,c.height)}
blank(cv,cx);blank(tcv,tcx);
function txMode(){const v=$("sstvMode").value;return v||S.last||"Martin M1"}
function fillModes(){const s=$("sstvMode"),cur=s.value;s.innerHTML=`<option value="">${esc(lx("sstvAuto"))}${S.last?" ("+esc(S.last)+")":""}</option>`+Object.keys(MODES).map(m=>`<option>${m}</option>`).join("");s.value=cur;
  const r=$("sstvRxMode"),rc=r.value;r.innerHTML=`<option value="">${esc(lx("sstvRxAuto"))}</option>`+Object.keys(MODES).map(m=>`<option>${m}</option>`).join("");r.value=rc}
function st(){const on=v1.active==="sstv";tgl("sstvOn",on);$("sstvOn").textContent=lx(on?"modOff":"modOn");
  $("sstvSt").textContent=S.txTill>Date.now()?lx("sstvTxOn"):on?(S.rx?S.rx.mode:lx("sstvWait")):lx("sstvOff")}
// podgląd nadawanego obrazu: kadrowanie do proporcji trybu + opcjonalny znak
function preview(){const [w,h]=MODES[txMode()];tcv.width=w;tcv.height=h;blank(tcv,tcx);if(!S.src)return;
  const im=S.src,r=Math.max(w/im.width,h/im.height),dw=im.width*r,dh=im.height*r;tcx.drawImage(im,(w-dw)/2,(h-dh)/2,dw,dh);
  if($("sstvOv").checked){const call=myCall()||"",fs=Math.round(h/7);tcx.font=`bold ${fs}px "DejaVu Sans",Arial,sans-serif`;tcx.lineWidth=Math.max(2,fs/9);
    tcx.strokeStyle="rgba(0,0,0,.85)";tcx.fillStyle="#ffd27a";tcx.strokeText(call,w*0.04,h-fs*0.35);tcx.fillText(call,w*0.04,h-fs*0.35)}
  $("sstvTxInfo").textContent=`${txMode()} · ${w}×${h} · ~${MODES[txMode()][2]} s`}
$("sstvFile").onchange=e=>{const f=e.target.files[0];if(!f)return;const u=URL.createObjectURL(f),im=new Image();im.onload=()=>{S.src=im;preview()};im.src=u};
$("sstvMode").onchange=preview;$("sstvOv").onchange=e=>{send({cmd:"sstvCfg",overlay:e.target.checked});preview()};
$("sstvOn").onclick=()=>{if(!canTune()){showToast(L().cat_needed,true);return}send({cmd:v1.active==="sstv"?"modeExit":"modeEnter",value:"sstv"})};
$("sstvConfBtn").onclick=()=>window.openConf&&openConf("sstv");
$("sstvRxMode").onchange=e=>send({cmd:"sstvRxMode",mode:e.target.value});
$("sstvRxReset").onclick=()=>send({cmd:"sstvRxReset"});
S.iy=0;
if($("sstvClear"))$("sstvClear").onclick=()=>{S.rx=null;S.iy=0;blank(cv,cx);send({cmd:"sstvRxReset"});st()};
if($("sstvDel"))$("sstvDel").onclick=async()=>{const files=[...S.sel];if(!files.length){showToast(lx("sstvSel"),true);return}
  if(!await confirmBox(lx("sstvDelQ"),files.length+""))return;S.sel=new Set();send({cmd:"sstvDel",files})};
function idleLine(m){if(S.rx)return;const b=atob(m.d),w=b.length;if(cv.width!==w){cv.width=w;cv.height=256;blank(cv,cx);S.iy=0}
  const img=cx.createImageData(w,1);for(let x=0;x<w;x++){const v=b.charCodeAt(x);img.data[4*x]=img.data[4*x+1]=img.data[4*x+2]=v;img.data[4*x+3]=255}
  cx.putImageData(img,0,S.iy);S.iy=(S.iy+1)%cv.height;cx.fillStyle="#ffb000";cx.fillRect(0,S.iy,w,1)}
$("sstvSend").onclick=async()=>{if(!S.src){showToast(lx("sstvNoImg"),true);return}const m=txMode();preview();
  if(!await confirmBox(lx("sstvConfirm"),lx("sstvConfirmD").replace("{m}",m).replace("{s}",MODES[m][2])))return;
  const [w,h]=MODES[m],d=tcx.getImageData(0,0,w,h).data,rgb=new Uint8Array(w*h*3);for(let i=0,j=0;i<d.length;i+=4){rgb[j++]=d[i];rgb[j++]=d[i+1];rgb[j++]=d[i+2]}
  let bin="";for(let i=0;i<rgb.length;i+=0x8000)bin+=String.fromCharCode.apply(null,rgb.subarray(i,i+0x8000));
  send({cmd:"sstvTx",mode:m,w,h,data:btoa(bin)})};
$("sstvStop").onclick=()=>{host.stopKeyer&&host.stopKeyer();send({cmd:"sstvStop"})};
document.addEventListener("keydown",e=>{if(e.code==="Escape"&&S.txTill>Date.now())send({cmd:"sstvStop"})});
// galeria
function gal(){const g=$("sstvGal");if(!S.items.length){g.innerHTML=`<div class="mini">${esc(lx("sstvEmpty"))}</div>`;return}
  g.innerHTML=S.items.map(it=>{const d=new Date(it.t*1000).toISOString();return `<label class="sstvIt${S.sel.has(it.file)?" on":""}" data-f="${esc(it.file)}"><input type="checkbox"${S.sel.has(it.file)?" checked":""}><img loading="lazy" src="/api/sstv/${encodeURIComponent(it.file)}" alt=""><span class="mono">${d.slice(0,10)} ${d.slice(11,16)} UTC</span><span class="mono">${it.f?(it.f/1e6).toFixed(3)+" MHz":"–"} · ${esc(it.mode)}${it.complete?"":" ·…"}</span></label>`}).join("")}
$("sstvGal").addEventListener("change",e=>{const l=e.target.closest(".sstvIt");if(!l)return;const f=l.dataset.f;e.target.checked?S.sel.add(f):S.sel.delete(f);l.classList.toggle("on",e.target.checked)});
$("sstvAll").onclick=()=>{const all=S.sel.size<S.items.length;S.sel=new Set(all?S.items.map(i=>i.file):[]);gal()};
$("sstvExport").onclick=async()=>{const files=[...S.sel];if(!files.length){showToast(lx("sstvSel"),true);return}
  try{if(window.showDirectoryPicker){const dir=await showDirectoryPicker({mode:"readwrite"});
      for(const f of files){const b=await (await fetch("/api/sstv/"+encodeURIComponent(f))).blob();const fh=await dir.getFileHandle(f,{create:true});const w=await fh.createWritable();await w.write(b);await w.close()}}
    else for(const f of files){const a=document.createElement("a");a.href="/api/sstv/"+encodeURIComponent(f);a.download=f;document.body.appendChild(a);a.click();a.remove()}
    showToast(lx("sstvExpOk")+" "+files.length)}catch(e){if(e.name!=="AbortError")showToast("SSTV: "+e.message,true)}};
function rxStart(m){S.rx={mode:m.mode,w:m.w,h:m.h};S.iy=0;cv.width=m.w;cv.height=m.h;blank(cv,cx);
  $("sstvRxInfo").textContent=`${m.mode} · ${m.f?(m.f/1e6).toFixed(3)+" MHz":""} · ${fmtHM(m.t*1000)} UTC`;st()}
function rxLine(m){if(!S.rx)return;const b=atob(m.d),w=S.rx.w,img=cx.createImageData(w,1);for(let x=0;x<w;x++){img.data[4*x]=b.charCodeAt(3*x);img.data[4*x+1]=b.charCodeAt(3*x+1);img.data[4*x+2]=b.charCodeAt(3*x+2);img.data[4*x+3]=255}cx.putImageData(img,0,m.y)}
const on0=window.onMsg;
window.onMsg=m=>{on0&&on0(m);
  switch(m.type){
    case "config":{const c=m.config||{};$("sstvOv").checked=!!(c.sstv&&c.sstv.overlay);if(c.sstv&&c.sstv.lastMode&&c.sstv.lastMode!==S.last){S.last=c.sstv.lastMode;fillModes()}break}
    case "mode":st();if(m.active==="sstv")send({cmd:"sstvList"});break;
    case "sstvList":S.items=m.items||[];if(m.last&&m.last!==S.last){S.last=m.last;fillModes()}gal();break;
    case "sstvStart":rxStart(m);break;
    case "sstvRxMode":$("sstvRxMode").value=m.mode||"";break;
    case "sstvUnk":{const t=`${lx("sstvUnk")}: ${m.name||"?"} (VIS ${m.vis})`;$("sstvRxInfo").textContent=t;showToast(t,true);break}
    case "sstvLine":rxLine(m);break;
    case "sstvIdle":idleLine(m);break;
    case "sstvEnd":S.rx=null;if(m.saved){showToast(lx("sstvSaved"));S.last=m.item.mode;fillModes();preview()}send({cmd:"sstvList"});st();break;
    case "sstvTx":S.txTill=m.sec?Date.now()+m.sec*1000+1500:0;st();break;
    case "toast":if(m.code==="sstv_err")S.txTill=0;break;
    case "ptt":if(!(m.ptt&&m.ptt.on)&&S.txTill){S.txTill=0;st()}break;
  }};
$("sideTabs").addEventListener("click",()=>setTimeout(()=>{if(P.side==="sstv"){send({cmd:"sstvList"});st()}},0));
fillModes();preview();st();setInterval(st,1000);if(typeof applyLang==="function"){const al=applyLang;window.applyLang=function(){al.apply(this,arguments);fillModes();preview();st()};applyLang()}
})();
