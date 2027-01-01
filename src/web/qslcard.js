// SPDX-License-Identifier: GPL-3.0-only
// Karta QSL z łączności w logu (po 3.7.0, prośba Tomka 1.01.2027): kula ziemska z drogą między stacjami i podpisy wzięte z logu.
// Przycisk 🌍 przy łączności w zakładce LOG i w oknie edycji. Zapis PDF (140×90 mm), zdjęcia JPG albo kopia do schowka; karta powstaje w oknie i nigdzie sama nie wychodzi. „Wyślij mailem” tylko, gdy QRZ podaje adres.
// Miejsca stacji: /api/globe/qso (globelog.go). Kula: globe-gl.js, doczytywana przy pierwszym użyciu. Napisy na karcie są po angielsku, jak na zwykłych kartach QSL. Test: testdata/qslcard_test.js.
"use strict";
const QSL_W=1680,QSL_H=1080,QSL_CX=.7; // 140×90 mm przy ok. 300 punktach na cal; środek kuli w poziomie
// qslCam: skąd patrzeć na drogę z a do b (punkty na kuli): kierunek kamery i promień kuli w punktach karty.
// Kamera stoi nad środkiem drogi, trochę z boku, żeby łuk był łukiem, a nie prostą; blisko siebie = zbliżenie, daleko = cała kula.
function qslCam(a,b){if(!b)return {v:a,R:500};const g=Math.acos(gClamp(gDot(a,b),-1,1));
  let n=gCross(a,b);n=Math.hypot(...n)>1e-4?gNorm(n):[0,1,0];if(n[1]<0)n=n.map(x=>-x);
  let m=a.map((x,i)=>x+b[i]);m=Math.hypot(...m)>.02?gNorm(m):gNorm(gCross(a,n));
  return {v:gNorm(m.map((x,i)=>x-.42*n[i])),R:gClamp(620/(2*Math.sin(g/2)+1e-6),500,1500)}}
// qslRows: podpisy parametrów łączności; km i az = null, gdy miejsca nie znamy
function qslRows(q,km,az,apx){const d=new Date(q.t).toISOString(),r=[["DATE",d.slice(0,10)],["UTC",d.slice(11,16)],["BAND",(q.band||"").replace(/(\d)([a-z])/,"$1 $2")],["MHz",q.f?(q.f/1e6).toFixed(3):""],["MODE",q.mode||""],["RST",q.rsts||""]];
  if(km!=null)r.push(["DISTANCE",(apx?"~ ":"")+Math.round(apx?km/10:km)*(apx?10:1)+" km"],["AZIMUTH",(apx?"~ ":"")+az+"°"]);return r.filter(x=>x[1])}
// qslPdf: jedna strona 140×90 mm z obrazem JPG (bez bibliotek)
function qslPdf(jpg,w,h){const en=new TextEncoder(),out=[],at=[];let n=0;const put=x=>{const b=typeof x==="string"?en.encode(x):x;out.push(b);n+=b.length},obj=(s,bin)=>{at.push(n);put(at.length+" 0 obj\n"+s);if(bin){put("\nstream\n");put(bin);put("\nendstream")}put("\nendobj\n")};
  const W=(140/25.4*72).toFixed(2),H=(90/25.4*72).toFixed(2),c=`q ${W} 0 0 ${H} 0 0 cm /I Do Q`;put("%PDF-1.4\n");
  obj("<</Type/Catalog/Pages 2 0 R>>");obj("<</Type/Pages/Kids[3 0 R]/Count 1>>");obj(`<</Type/Page/Parent 2 0 R/MediaBox[0 0 ${W} ${H}]/Resources<</XObject<</I 4 0 R>>>>/Contents 5 0 R>>`);
  obj(`<</Type/XObject/Subtype/Image/Width ${w}/Height ${h}/ColorSpace/DeviceRGB/BitsPerComponent 8/Filter/DCTDecode/Length ${jpg.length}>>`,jpg);obj(`<</Length ${c.length}>>`,en.encode(c));
  const x=n;put(`xref\n0 ${at.length+1}\n0000000000 65535 f \n`+at.map(a=>String(a).padStart(10,"0")+" 00000 n \n").join("")+`trailer\n<</Size ${at.length+1}/Root 1 0 R>>\nstartxref\n${x}\n%%EOF\n`);
  const r=new Uint8Array(n);let i=0;for(const b of out){r.set(b,i);i+=b.length}return r}
// qslMailto: gotowa wiadomość do korespondenta; załącznika mailto nie umie, więc kartę wkleja się ze schowka
function qslMailto(to,q,st){const r=qslRows(q,null,0),me=st.call||"";return "mailto:"+encodeURIComponent(to).replace("%40","@")+"?subject="+encodeURIComponent(`QSL ${q.call} de ${me}`)+"&body="+encodeURIComponent(
  [`Hello${q.name?" "+q.name.trim().split(/\s+/)[0]:""},`,"","thank you for the QSO. Here is my QSL card.","",r.map(x=>x.join(" ")).join(", "),"","","73,",[st.name,me].filter(Boolean).join(" ")].join("\r\n"))}
if(typeof module!=="undefined")module.exports={qslMailto,qslCam,qslRows,qslPdf,QSL_W,QSL_H};
else{
Object.assign(T.pl,{qslT:"Karta QSL",qslTip:"Karta QSL z kulą ziemską: zdjęcie albo PDF",qslMsg:"Tekst na karcie",qslPdfB:"Zapisz PDF",qslJpg:"Zapisz zdjęcie",qslCopy:"Kopiuj obraz",qslH:"PDF ma wymiar karty QSL (14 × 9 cm) i nadaje się do druku. „Kopiuj obraz”, a potem Ctrl+V wkleja kartę prosto do Messengera albo maila.",
  qslSaved:"Zapisane w pobranych plikach: {f}",qslCopied:"Skopiowano. Wklej kartę klawiszami Ctrl+V.",qslNoCopy:"Nie udało się skopiować, użyj „Zapisz zdjęcie”.",qslNoMe:"Wpisz swój znak i lokator w Ustawienia → Stacja i QRZ, wtedy na karcie będzie droga łączności.",qslNoDx:"Nie wiadomo, gdzie jest ta stacja. Wpisz jej lokator w edycji łączności (✎).",qslErr:"Nie udało się narysować karty",qslMail:"Wyślij mailem",qslMailTip:"Adres z QRZ: {a}",qslMailed:"Karta jest skopiowana, a program pocztowy otwiera wiadomość do {a}. Kliknij w treść wiadomości, naciśnij Ctrl+V i wyślij."});
Object.assign(T.en,{qslT:"QSL card",qslTip:"QSL card with the globe: picture or PDF",qslMsg:"Text on the card",qslPdfB:"Save PDF",qslJpg:"Save picture",qslCopy:"Copy picture",qslH:"The PDF has the size of a QSL card (14 × 9 cm) and is ready to print. “Copy picture”, then Ctrl+V, pastes the card straight into a messenger or an e-mail.",
  qslSaved:"Saved to your downloads: {f}",qslCopied:"Copied. Paste the card with Ctrl+V.",qslNoCopy:"Copying failed, use “Save picture”.",qslNoMe:"Enter your call and locator in Settings → Station & QRZ to see the path on the card.",qslNoDx:"The place of this station is not known. Enter its locator when editing the contact (✎).",qslErr:"The card could not be drawn",qslMail:"Send by e-mail",qslMailTip:"Address from QRZ: {a}",qslMailed:"The card is copied and your mail program is opening a message to {a}. Click in the message text, press Ctrl+V and send."});
const MSG="TNX FER QSO, 73!",cv=$("qslCv"),x=cv.getContext("2d");cv.width=QSL_W;cv.height=QSL_H;let gl=null,cur=null,bg=null;
const img=s=>new Promise((y,n)=>{const i=new Image();i.onload=()=>y(i);i.onerror=()=>n(Error(s));i.src=s});
// kula: osobne płótno, zostaje na następne karty
const globe=()=>gl||(gl=(async()=>{if(!window.globeGL)await new Promise((y,n)=>{const s=document.createElement("script");s.src="globe-gl.js";s.onload=y;s.onerror=()=>n(Error(s.src));document.head.appendChild(s)});
  const c=document.createElement("canvas");c.width=QSL_W;c.height=QSL_H;const G=globeGL(c,await Promise.all([img("globe-day.jpg"),img("globe-nb.jpg")]));if(!G)throw Error("WebGL2");return {c,G}})().catch(e=>{gl=null;throw e}));
// obraz kuli z drogą łączności; zwraca miejsca obu stacji na karcie
function earth({c,G},me,dx,t){const a=me?gV(me.la,me.lo):null,b=dx?gV(dx.la,dx.lo):null,k=qslCam(a||b||gV(30,10),a&&b),D=12,foc=k.R*Math.sqrt(D*D-1),Z=k.v,X=gNorm(gCross([0,1,0],Z)),Y=gCross(Z,X),
    scr=(p,C)=>{const q=p.map((v,i)=>v-C[i]),s=foc/-gDot(q,Z);return [QSL_W/2+gDot(q,X)*s,QSL_H/2-gDot(q,Y)*s]};
  let C=Z.map(v=>v*D),sx=(QSL_CX-.5)*QSL_W,sy=0;
  if(a&&b){const p=scr(a,C),q=scr(b,C),w=gClamp((k.R-500)/300,0,1);sx-=w*((p[0]+q[0])/2-QSL_W/2);sy-=w*((p[1]+q[1])/2-QSL_H*.56)} // zbliżenie: w środku droga, nie kula
  C=C.map((v,i)=>v-X[i]*sx*D/foc+Y[i]*sy*D/foc);const s=gSun(t),m=gMoon(t),off={moon:false,sun:false,aur:false,lights:true,brd:true,grid:false,grey:false};
  G.arcs.set(a&&b?[.2,.5,.8].flatMap(f=>[...a,...b,0xffd76a,f,1,0]):[]);G.dots.set([a,b].flatMap((v,i)=>v?[...v,i?0x46c8ff:0xffd76a,34,0,0]:[]));
  G.draw({C,X,Y,Z,foc,foc0:QSL_H*1.75,T:0,sun:gV(s.la,s.lo),moon:{p:gV(m.la,m.lo).map(v=>v*m.r),r:.27},Q:a||[0,1,0],Qn:[1,0,0],Qe:[0,0,1],bc:[1,1,1,1,1,1,1,1,1],reach:new Float32Array(144),nr:0,o:off,wd:9,hg:.9,move:0});
  const o=document.createElement("canvas");o.width=QSL_W;o.height=QSL_H;o.getContext("2d").drawImage(c,0,0);return {img:o,a:a&&scr(a,C),b:b&&scr(b,C)}}
// napis; za długi dla mw zmniejsza się
function put(s,X,Y,z,w,col,mw,al){x.textAlign=al||"left";const f=q=>x.font=`${w} ${q}px "Segoe UI",system-ui,"DejaVu Sans",sans-serif`;f(z);if(mw){const l=x.measureText(s).width;if(l>mw)f(z*mw/l)}x.fillStyle=col;x.fillText(s,X,Y)}
function tag(p,s,col,up){if(!p)return;x.textAlign="left";x.font='700 34px "Segoe UI",system-ui,"DejaVu Sans",sans-serif';const w=x.measureText(s).width+28,X=gClamp(p[0]-w/2,760,QSL_W-w-20),Y=gClamp(p[1]+(up?-76:30),20,QSL_H-120);
  x.fillStyle="#04101ce0";x.strokeStyle=col;x.lineWidth=2;x.beginPath();x.roundRect(X,Y,w,48,10);x.fill();x.stroke();x.fillStyle=col;x.fillText(s,X+14,Y+36)}
function draw(){if(!cur)return;const {q,p}=cur,st=serverCfg&&serverCfg.station||{},join=l=>l.filter(Boolean).join("  ·  "),me=p.me,dx=p.dx,M=70;x.direction="ltr";
  x.fillStyle="#03070d";x.fillRect(0,0,QSL_W,QSL_H);if(bg)x.drawImage(bg.img,0,0);
  const g=x.createLinearGradient(0,0,QSL_W*.52,0);g.addColorStop(0,"#050c16f5");g.addColorStop(.55,"#050c16d8");g.addColorStop(1,"#050c1600");x.fillStyle=g;x.fillRect(0,0,QSL_W,QSL_H);
  put(st.call||"",M,165,140,800,"#ffc94d",640);put(join([st.name,st.qth,st.grid]),M,222,34,500,"#dbe6ef",640);
  put("CONFIRMING QSO WITH",M,318,26,600,"#8fa5b8");put(q.call,M,412,96,800,"#fff",640);put(join([q.name,q.qth,q.country||p.name,p.grid]),M,464,32,500,"#dbe6ef",640);
  const km=me&&dx?gKm(gV(me.la,me.lo),gV(dx.la,dx.lo)):null,rows=qslRows(q,km,km===null?0:Math.round(gAz(me,dx)/GR)%360,dx&&dx.x);
  rows.forEach(([k,v],i)=>{const X=M+(i%2)*320,Y=552+(i>>1)*98;put(k,X,Y,22,600,"#8fa5b8");put(v,X,Y+46,44,700,"#fff",290)});
  const w=String(q.pwr||st.pwr||"").trim();put(join([st.rig,st.ant,w&&(/^\d+$/.test(w)?w+" W":w)]),M,962,28,500,"#dbe6ef",700);put($("qslMsg").value,M,1020,38,700,"#ffc94d",760);
  if(bg){const up=bg.a&&bg.b?bg.a[1]<bg.b[1]:true;tag(bg.a,st.call||"","#ffd76a",up);tag(bg.b,q.call,"#7fdcff",!up)}
  put("generated in sTRXdr",QSL_W-32,QSL_H-26,20,500,"#c3d0db",0,"right")}
const busy=b=>{for(const i of ["qslPdfB","qslJpg","qslCopy"])$(i).disabled=b};
async function open(q){if(!q)return;cur={q,p:{}};bg=null;$("qslMsg").value=P.qslMsg??MSG;$("qslNote").textContent="";busy(true);$("qslMail").style.display="none";draw();$("qslWin").classList.add("on");
  try{const r=await fetch("/api/globe/qso?id="+q.id,{cache:"no-store"});if(!r.ok)throw Error(await r.text());const p=await r.json(),e=await globe();if(!cur||cur.q!==q)return;cur.p=p;
    bg=earth(e,p.me,p.dx,q.t);$("qslNote").textContent=!p.me?lx("qslNoMe"):!p.dx?lx("qslNoDx"):""}
  catch(e){if(cur&&cur.q===q)$("qslNote").textContent=lx("qslErr")+": "+(e.message||e)}
  if(!cur||cur.q!==q)return;draw();busy(false);
  const a=await fetch("/api/globe/qso?mail=1&id="+q.id,{cache:"no-store"}).then(r=>r.json()).then(j=>j.mail,()=>"");if(!a||!cur||cur.q!==q)return; // bez adresu w QRZ nie ma przycisku
  cur.mail=a;$("qslMail").title=lx("qslMailTip").replace("{a}",a);$("qslMail").style.display=""}
const close=()=>{$("qslWin").classList.remove("on");cur=bg=null},blob=(t,k)=>new Promise((y,n)=>cv.toBlob(b=>b?y(b):n(Error(t)),t,k));
async function file(pdf){const q=cur.q,nm=`QSL-${q.call.replace(/[^A-Z0-9]+/gi,"_")}-${new Date(q.t).toISOString().slice(0,16).replace("T","-").replace(":","")}.${pdf?"pdf":"jpg"}`;let b=await blob("image/jpeg",.93);
  if(pdf)b=new Blob([qslPdf(new Uint8Array(await b.arrayBuffer()),QSL_W,QSL_H)],{type:"application/pdf"});
  const a=document.createElement("a");a.href=URL.createObjectURL(b);a.download=nm;a.click();setTimeout(()=>URL.revokeObjectURL(a.href),60000);showToast(lx("qslSaved").replace("{f}",nm))}
$("qslPdfB").onclick=()=>file(true);$("qslJpg").onclick=()=>file(false);
const copy=()=>navigator.clipboard.write([new ClipboardItem({"image/png":blob("image/png")})]).then(()=>true,()=>{showToast(lx("qslNoCopy"),true);return false});
$("qslCopy").onclick=async()=>{if(await copy())showToast(lx("qslCopied"))};
$("qslMail").onclick=async()=>{const {mail,q}=cur;if(await copy())$("qslNote").textContent=lx("qslMailed").replace("{a}",mail);location.href=qslMailto(mail,q,serverCfg&&serverCfg.station||{})};
$("qslMsg").addEventListener("input",()=>{P.qslMsg=$("qslMsg").value;save();draw()});
$("qslX").onclick=close;addEventListener("keydown",e=>{if(e.key==="Escape"&&cur)close()});
$("logList").addEventListener("click",e=>{const b=e.target.closest(".lqsl");if(b)open(logList.find(q=>q.id===Number(b.dataset.id)))});
$("qeQsl").onclick=()=>{const q=qeQ;qeClose();open(q)};
}
