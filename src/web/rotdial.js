// SPDX-License-Identifier: GPL-3.0-only
// Tarcza rotora: mapa świata ze środkiem w lokatorze użytkownika (azymutalna równoodległościowa – kierunek na mapie = kierunek
// anteny), wskazówka anteny, cel, korespondent (SP/LP), zakreskowane kierunki poza granicami. Klik = obrót (zabezpieczenia: rotor.go).
// Otwierana klikiem w kierunek anteny w dolnym pasku; stan i polecenia z rotor.js (window.rotLink).
"use strict";
const RD=Math.PI/180;
// rdProj: punkt na Ziemi → [x,y] w kole o promieniu 1 (północ w górę, brzeg = 20 000 km)
function rdProj(me,lat,lon){const a=me.lat*RD,b=lat*RD,d=(lon-me.lon)*RD;
  const y=Math.sin(d)*Math.cos(b),x=Math.cos(a)*Math.sin(b)-Math.sin(a)*Math.cos(b)*Math.cos(d);
  const r=Math.atan2(Math.hypot(x,y),Math.sin(a)*Math.sin(b)+Math.cos(a)*Math.cos(b)*Math.cos(d))/Math.PI,t=Math.atan2(y,x);return [r*Math.sin(t),-r*Math.cos(t)]}
// rdAz: miejsce kliknięcia w kole → kierunek 0–359; null = poza kołem albo przy samym środku (kierunek przypadkowy)
function rdAz(x,y){const r=Math.hypot(x,y);return r>1||r<0.06?null:(Math.round(Math.atan2(x,-y)/RD)+360)%360}
// rdOff: kierunki poza granicami rotora [od, ile stopni w prawo]; null = pełny obrót
function rdOff(min,max){const w=360-(max-min);return w>0&&w<360?[((max%360)+360)%360,w]:null}
// rdIn: punkt w obrysie lądu [lon,lat,…] – obrys z antypodami w środku rysuje się „na zewnątrz” (do brzegu koła)
function rdIn(r,lat,lon){let k=false;for(let i=0,j=r.length-2;i<r.length;j=i,i+=2)
  if((r[i+1]>lat)!==(r[j+1]>lat)&&lon<(r[j]-r[i])*(lat-r[i+1])/(r[j+1]-r[i+1])+r[i])k=!k;return k}
if(typeof module!=="undefined")module.exports={rdProj,rdAz,rdOff,rdIn};
else (function(){
Object.assign(T.pl,{rotDialT:"Tarcza z mapą: otwórz / zamknij",rotDialH:"Klik w mapę obraca antenę w tym kierunku.",rotNoLoc:"Wpisz swój lokator (Ustawienia → Stacja), a pojawi się mapa."});
Object.assign(T.en,{rotDialT:"Dial with map: open / close",rotDialH:"Click the map to turn the antenna in that direction.",rotNoLoc:"Enter your locator (Settings → Station) to see the map."});
const S=800,C=S/2,R=C-46; // płótno i promień mapy; na pierścieniu dookoła – stopnie
let win=null,cv=null,land=null,me=null,map=null,hover=null;
const pt=(az,r)=>[C+R*r*Math.sin(az*RD),C-R*r*Math.cos(az*RD)];
// tło (lądy i siatka) rysowane raz na lokator
function drawMap(){const m=document.createElement("canvas");m.width=m.height=S;const c=m.getContext("2d");
  c.save();c.beginPath();c.arc(C,C,R,0,7);c.fillStyle="#0b2340";c.fill();c.clip();
  if(me&&land){c.fillStyle="#3d6b4f";const al=-me.lat,ao=me.lon>0?me.lon-180:me.lon+180;
    for(const r of land){c.beginPath();for(let i=0,j=r.length-2;i<r.length;j=i,i+=2){ // długie odcinki dzielone, bo na tej mapie są łukami
        const n=Math.max(1,Math.ceil(Math.max(Math.abs(r[i]-r[j]),Math.abs(r[i+1]-r[j+1]))/2));
        for(let k=1;k<=n;k++){const [x,y]=rdProj(me,r[j+1]+(r[i+1]-r[j+1])*k/n,r[j]+(r[i]-r[j])*k/n);c.lineTo(C+R*x,C+R*y)}}
      c.closePath();if(rdIn(r,al,ao)){c.moveTo(C+R+2,C);c.arc(C,C,R+2,0,2*Math.PI)}c.fill("evenodd")}}
  c.restore();c.strokeStyle="rgba(255,255,255,.18)";c.lineWidth=1;
  for(const k of [.25,.5,.75]){c.beginPath();c.arc(C,C,R*k,0,7);c.stroke()}
  c.textAlign="center";c.textBaseline="middle";
  for(let a=0;a<360;a+=10){const b=a%30===0;c.strokeStyle=b?"rgba(255,255,255,.18)":"#9aa4ad";c.beginPath();c.moveTo(...pt(a,b?.06:1));c.lineTo(...pt(a,b?1:1.02));c.stroke();
    if(b){c.font=(a%90?"":"bold ")+(a%90?22:28)+"px Arial,sans-serif";c.fillStyle=a%90?"#b8c0c8":"#fff";c.fillText(a%90?a:"NESW"[a/90],...pt(a,1.075))}}
  c.strokeStyle="#9aa4ad";c.lineWidth=2;c.beginPath();c.arc(C,C,R,0,7);c.stroke();map=m}
function draw(){if(!win)return;const L=window.rotLink,r=L.state;if(!r){close();return}
  if(!map)drawMap();const c=cv.getContext("2d");c.clearRect(0,0,S,S);c.drawImage(map,0,0);
  const line=(a,col,w,dash)=>{c.strokeStyle=col;c.lineWidth=w;c.setLineDash(dash||[]);c.beginPath();c.moveTo(C,C);c.lineTo(...pt(a,1));c.stroke();c.setLineDash([])};
  const off=rdOff(L.min,L.max);if(off){c.fillStyle="rgba(248,81,73,.28)";c.beginPath();c.moveTo(C,C);c.arc(C,C,R,(off[0]-90)*RD,(off[0]+off[1]-90)*RD);c.closePath();c.fill()}
  if(L.az!=null){line(L.az,"#38e8ff",3);line((L.az+180)%360,"#38e8ff",3,[4,12]);
    if(L.dx&&me){const [x,y]=rdProj(me,L.dx.lat,L.dx.lon);c.beginPath();c.arc(C+R*x,C+R*y,9,0,7);c.fillStyle="#38e8ff";c.fill();c.strokeStyle="#fff";c.lineWidth=2;c.stroke()}}
  if(hover!=null&&r.conn)line(hover,"rgba(255,255,255,.55)",2);
  if(r.conn){if(r.moving)line(r.goal,"#ffb347",4,[16,12]);line(r.az,"#ffb347",8);
    c.fillStyle="#ffb347";c.beginPath();c.moveTo(...pt(r.az,1.03));c.lineTo(...pt(r.az-3.5,.9));c.lineTo(...pt(r.az+3.5,.9));c.closePath();c.fill()}
  c.fillStyle="#f85149";c.beginPath();c.arc(C,C,9,0,7);c.fill();c.strokeStyle="#fff";c.lineWidth=2;c.stroke();
  win.querySelector(".nm").textContent=rotText(r,lx("rotNo"));win.querySelector(".hv").textContent=hover==null?"":hover+"°";
  win.querySelector(".mini").textContent=me?lx("rotDialH"):lx("rotNoLoc");win.querySelector(".warn").classList.toggle("on",!!r.moving)}
async function load(){try{const j=await(await fetch("/api/locate?call=&grid=",{cache:"no-store"})).json();me=j.me||null;
    if(!land)land=await(await fetch("land.json")).json()}catch(e){}map=null;draw()}
function close(){if(win)win.remove();win=cv=null;hover=null}
function open(){win=document.createElement("div");win.id="rotWin";
  win.innerHTML=`<div class="hd"><span>${esc(lx("rotL"))}</span><b class="mono nm"></b><span class="sp"></span><span class="mono hv"></span><button class="btn sm">✕</button></div><canvas width="${S}" height="${S}"></canvas>`+
    `<div class="ft"><span class="mini"></span><button class="btn warn" title="${esc(lx("rotStopT"))}">STOP</button></div>`;
  cv=win.querySelector("canvas");win.querySelector(".hd button").onclick=close;
  win.querySelector(".warn").onclick=e=>{e.target.blur();$("rotStop").click()};
  const at=e=>{const r=cv.getBoundingClientRect(),k=S/r.width/R;return rdAz((e.clientX-r.left-r.width/2)*k,(e.clientY-r.top-r.height/2)*k)};
  cv.onpointermove=e=>{hover=at(e);cv.style.cursor=hover==null?"default":"crosshair";draw()};cv.onpointerleave=()=>{hover=null;draw()};
  cv.onclick=e=>{const a=at(e),r=window.rotLink.state;if(a!=null&&r&&r.conn)window.rotLink.turn(a)};
  let m=null;const hd=win.querySelector(".hd"); // przesuwanie za nagłówek (program bywa pomniejszony – uiZoom)
  hd.onpointerdown=e=>{if(e.target.tagName==="BUTTON")return;const r=win.getBoundingClientRect();m={x:e.clientX-r.left,y:e.clientY-r.top};hd.setPointerCapture(e.pointerId)};
  hd.onpointermove=e=>{if(!m)return;const z=uiZoom(),r=win.getBoundingClientRect();
    Object.assign(win.style,{right:"auto",bottom:"auto",left:Math.max(0,Math.min(innerWidth-r.width,e.clientX-m.x))/z+"px",top:Math.max(0,Math.min(innerHeight-r.height,e.clientY-m.y))/z+"px"})};
  hd.onpointerup=()=>{m=null};
  win.style.bottom=(innerHeight-$("logbar").getBoundingClientRect().top)/uiZoom()+10+"px"; // nad dolnym paskiem – PTT i STOP zostają odsłonięte
  document.body.appendChild(win);draw();load()}
$("rotNow").onclick=()=>win?close():open();
window.rotDialDraw=draw;
})();
