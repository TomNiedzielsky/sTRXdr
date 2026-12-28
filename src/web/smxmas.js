// SPDX-License-Identifier: GPL-3.0-only
// 4 świąteczne S-metry (prośba Tomka 23.12): choinka, bałwan, sanie, sylwester – style 21–24, dokładane za smglass.js.
// Same pojawiają się 1 grudnia i znikają po 15 stycznia. Raz w sezonie program sam włącza choinkę (prośba Tomka 23.12: „żeby się
// odpaliło po instalacji z choinką”); kto zmieni styl, ma już swój, a po świętach wraca styl sprzed choinki (xmasStart, woła smeter.js).
// Od 28 grudnia tak samo, raz w sezonie, włącza się sylwester (prośba Tomka 28.12).
// Test: testdata/smxmas_test.js.
Object.assign(T.pl,{smS21:"Choinka 🎄",smS22:"Bałwan ⛄",smS23:"Sanie Mikołaja 🎅",smS24:"Sylwester 🎆"});
Object.assign(T.en,{smS21:"Christmas tree 🎄",smS22:"Snowman ⛄",smS23:"Santa's sleigh 🎅",smS24:"New Year's Eve 🎆"});
const xmasOn=d=>d.getMonth()===11||d.getMonth()===0&&d.getDate()<=15;
// P.smX / P.smY = rok grudnia, w którym choinka / sylwester już się włączyły; P.smPrev = styl sprzed nich. Zwraca true, gdy coś zmieniono.
function xmasStart(P,d){const y=d.getFullYear()-(d.getMonth()===0?1:0);
  if(!xmasOn(d)){if(!(P.smStyle>20))return false;P.smStyle=P.smPrev||1;return true}
  const ny=d.getMonth()===0||d.getDate()>=28,k=ny?"smY":"smX";
  if(P[k]===y)return false;P[k]=y;if(!(P.smStyle>20))P.smPrev=P.smStyle;P.smStyle=ny?24:21;return true}
const SMX=(()=>{
const {PI,S9,MONO,SERIF,MK,TK,L,R,rr,circ,sh,no,T,rnd,rim,win,path,recess,glass,geo,arc,ticks,labels,clip,cl,sT,dB,needle,hub}=SMG.K;
const GOLD=[[0,"#fff0bf"],[.12,"#b98a35"],[.5,"#f0d48a"],[.88,"#7a5518"],[1,"#d9b562"]];
const snow=(c,w,n,h)=>{for(let i=0;i<n;i++){circ(c,rnd()*w,rnd()*h,.3+rnd()*.7);c.fillStyle=`rgba(255,255,255,${(.25+rnd()*.6).toFixed(2)})`;c.fill()}};
const hill=(c,w,y,a,col)=>{c.beginPath();c.moveTo(0,100);c.lineTo(0,y);c.bezierCurveTo(w*.3,y-a,w*.55,y+a,w,y-a*.4);c.lineTo(w,100);c.closePath();c.fillStyle=col;c.fill()};
const line=(c,pts,col,lw)=>{c.beginPath();pts.forEach((p,i)=>i?c.lineTo(...p):c.moveTo(...p));c.strokeStyle=col;c.lineWidth=lw;c.lineCap=c.lineJoin="round";c.stroke()};
const oval=(c,x,y,a,b,r,col)=>{c.beginPath();c.ellipse(x,y,a,b,r,0,2*PI);c.fillStyle=col;c.fill()};

// ---- choinka: girlanda lampek nad skalą = sygnał, na choince lampki i gwiazda
const NB=26,CB=["#ffd257","#ff5a4d","#4fd1ff","#6be675"];
const gar=(w,t)=>{const x0=86,x1=w-16;return [x0+(x1-x0)*t,38+5*Math.abs(Math.sin(t*PI*5))]};
const bulb=(c,x,y,r,col,on)=>{c.save();if(on)sh(c,col,7);circ(c,x,y,r);c.globalAlpha=on?1:.28;c.fillStyle=col;c.fill();no(c);if(on){circ(c,x-r*.3,y-r*.35,r*.35);c.fillStyle="rgba(255,255,255,.85)";c.fill()}c.restore()};
const BALL=[[46,33],[39,43],[52,47],[34,55],[46,57],[58,62],[29,70],[42,71],[55,74],[63,75]];
const star=(c,x,y,r)=>{c.beginPath();for(let i=0;i<10;i++){const a=-PI/2+i*PI/5,q=i%2?r*.42:r;c.lineTo(x+Math.cos(a)*q,y+Math.sin(a)*q)}c.closePath()};
const choinka={
 under(c,w){rim(c,w,GOLD);const b=win(5,w);clip(c,b,()=>{c.fillStyle=R(c,46,50,4,w*.8,[[0,"#1d4a3c"],[.45,"#0c2a26"],[1,"#04100f"]]);c.fillRect(0,0,w,100);snow(c,w,46,82);
   hill(c,w,86,4,L(c,0,80,0,98,[[0,"#f4f9ff"],[1,"#9db9d6"]]));
   c.fillStyle="#5b3a1e";c.fillRect(43,78,6,9);
   for(const [y,h,a] of [[52,28,25],[37,25,19],[22,22,13]]){c.beginPath();c.moveTo(46,y);c.quadraticCurveTo(46+a*.35,y+h*.7,46+a,y+h);c.quadraticCurveTo(46,y+h+5,46-a,y+h);c.quadraticCurveTo(46-a*.35,y+h*.7,46,y);
     c.fillStyle=L(c,46-a,0,46+a,0,[[0,"#0f5a33"],[.45,"#2c9a57"],[1,"#0a3d24"]]);c.fill();c.strokeStyle="rgba(240,250,255,.55)";c.lineWidth=.9;c.beginPath();c.moveTo(46-a,y+h);c.quadraticCurveTo(46,y+h+5,46+a,y+h);c.stroke()}
   BALL.forEach(([x,y],i)=>bulb(c,x,y,1.7,CB[i%4],false));star(c,46,20,6.5);c.fillStyle="#7d6a35";c.fill();
   const pts=[];for(let i=0;i<=120;i++){const [x,y]=gar(w,i/120);pts.push([x,y-3])}line(c,pts,"#2f7d4e",1);
   for(let i=0;i<NB;i++)bulb(c,...gar(w,(i+.5)/NB),2.4,(i+.5)/NB>S9?"#ff4b3e":CB[i%4],false);
   for(const [t,p] of MK)T(c,t,gar(w,p)[0]-(p===1?5:0),22,t[0]==="+"?8.6:11.5,p>S9+1e-6?"#ff8277":"#fff3d0",{f:SERIF,w:700})});recess(c,b)},
 dyn(c,w,p,pk,raw){clip(c,win(5,w),()=>{for(let i=0;i<NB;i++){const t=(i+.5)/NB;if(t<=p)bulb(c,...gar(w,t),2.7,t>S9?"#ff4b3e":CB[i%4],true)}
   BALL.forEach(([x,y],i)=>{if(p>(BALL.length-1-i+.5)/BALL.length*S9)bulb(c,x,y,2,CB[i%4],true)});
   if(raw>=130){c.save();sh(c,"#ffd95e",11);star(c,46,20,7);c.fillStyle="#fff0a8";c.fill();c.fill();c.restore()}
   const [x]=gar(w,cl(pk));c.beginPath();c.moveTo(x,31);c.lineTo(x-2.5,27.5);c.lineTo(x+2.5,27.5);c.fillStyle="#fff";c.fill();
   const m=86+(w-102)/2;T(c,sT(raw),m-36,65,raw>130?17:21,"#fff6dc",{f:SERIF,w:700,g:"rgba(255,205,90,.6)"});T(c,dB(raw)+" dBm",m+40,66,11.5,"#cfe6da",{f:MONO,w:600})})},
 over(c,w){glass(c,win(5,w),.55)}};

// ---- bałwan: w słuchawkach krótkofalowca, wskazówka = nos z marchewki, oczy patrzą na wskazanie
const bg=w=>geo(w/2,72,49,-176,-4);
const balwan={
 under(c,w){rim(c,w,[[0,"#ffffff"],[.12,"#9fb4c8"],[.5,"#e9f1f8"],[.9,"#6d8398"],[1,"#d3e0ec"]]);const b=win(5,w),x=w/2,g=bg(w);clip(c,b,()=>{
   c.fillStyle=L(c,0,0,0,100,[[0,"#10264f"],[.6,"#2f5f9e"],[1,"#7fb0dc"]]);c.fillRect(0,0,w,100);snow(c,w,70,86);
   hill(c,w,84,6,"#c4d9ee");hill(c,w,90,-4,L(c,0,84,0,100,[[0,"#fff"],[1,"#bcd2e8"]]));
   arc(c,g,g.r,0,S9,"#fff",1.2);arc(c,g,g.r+.6,S9,1,"#ff5a4d",2.6);ticks(c,g,{in:1,len:[2.5,3.5,5.5],col:"#fff",red:"#ff8a80"});labels(c,g,g.r+9,9.5,{col:"#fff",red:"#ffb0a8",w:700});
   circ(c,x,109,28);c.fillStyle=R(c,x-8,92,3,34,[[0,"#fff"],[.7,"#e2edf7"],[1,"#a9c2da"]]);c.fill();
   c.save();sh(c,"rgba(10,30,60,.45)",4,0,1.5);circ(c,x,70,22);c.fillStyle=R(c,x-7,61,2,30,[[0,"#fff"],[.65,"#e8f1f9"],[1,"#a5bfd8"]]);c.fill();c.restore();
   for(let i=-3;i<=3;i++)oval(c,x+i*3.3,83.5-i*i*.38,1.15,1.1,0,"#20262e"); // uśmiech z węgielków
   c.beginPath();c.moveTo(x-20,86);c.quadraticCurveTo(x,97,x+20,86);c.lineTo(x+20.5,91.5);c.quadraticCurveTo(x,103,x-20.5,91.5);c.closePath();c.fillStyle=L(c,x-20,0,x+20,0,[[0,"#a3161d"],[.5,"#e8363a"],[1,"#8f1218"]]);c.fill();
   c.beginPath();c.arc(x,70,23.5,1.06*PI,1.94*PI);c.strokeStyle="#1b1f26";c.lineWidth=3.2;c.stroke();c.strokeStyle="rgba(255,255,255,.35)";c.lineWidth=.6;c.stroke();
   for(const s of [-1,1]){rr(c,x+s*23-4,61,8,17,3.6);c.fillStyle=L(c,0,61,0,78,[[0,"#ef4b4b"],[1,"#8e141a"]]);c.fill();c.strokeStyle="#1b1f26";c.lineWidth=.8;c.stroke()}
   line(c,[[x-23,77],[x-20,82],[x-13,83.5]],"#1b1f26",1.3);oval(c,x-12,83.5,2.2,1.6,0,"#1b1f26")}); // mikrofon
  recess(c,b,.5)},
 dyn(c,w,p,pk,raw){const x=w/2,g=bg(w),q=cl(p,-.01,1.01),a=g.A(q);clip(c,win(5,w),()=>{
   c.save();c.globalAlpha=.12+.5*cl(p);for(const s of [-1,1])oval(c,x+s*13,75,4,2.6,0,"#ff6f7d");c.restore();
   for(const s of [-1,1]){const ex=x+s*8,ey=63;circ(c,ex,ey,3.3);c.fillStyle="#1c222b";c.fill();circ(c,ex+Math.cos(a)*1.5,ey+Math.sin(a)*1.5,1.15);c.fillStyle="#fff";c.fill()}
   c.save();c.translate(g.cx,g.cy);c.rotate(a);const len=g.r-1,m=()=>{c.beginPath();c.moveTo(len,0);c.quadraticCurveTo(len*.4,-3.1,1,-3.9);c.arc(0,0,4,-PI/2,PI/2,true);c.quadraticCurveTo(len*.4,3.1,len,0);c.closePath()};
   sh(c,"rgba(60,20,0,.5)",3,1,1.6);m();c.fillStyle=L(c,0,-4,0,4,[[0,"#ffb257"],[.45,"#ff8420"],[1,"#c9500a"]]);c.fill();no(c);
   for(const [d,h] of [[8,2.4],[15,2],[23,1.5],[31,1]]){c.beginPath();c.moveTo(d,-h);c.lineTo(d+.8,h*.2);c.strokeStyle="rgba(150,55,0,.6)";c.lineWidth=.6;c.stroke()}c.restore();
   const l=(x-62)/2+2,o={f:MONO,w:700,g:"rgba(0,20,50,.8)",gb:3};T(c,sT(raw),l,48,raw>130?16:23,"#fff",o);T(c,dB(raw),w-l,45,19,"#fff",o);T(c,"dBm",w-l,60,8,"#dcecfb",o)})},
 over(c,w){glass(c,win(5,w),.6)}};

// ---- sanie: czubek nosa Rudolfa pokazuje wskazanie, za saniami złoty pył; od S9 nos świeci
const sx=(w,p)=>80+(w-96)*p;
function renifer(c,x,y,red){c.save();c.translate(x,y); // (0,0) = czubek nosa
  for(const [a,b,d,e] of [[-10,9,-4,12],[-11,9,-7,14],[-19,9,-25,13],[-18,9,-22,15]])line(c,[[a,b],[(a+d)/2+1,(b+e)/2+1],[d,e]],"#6d4322",1.5);
  oval(c,-14.5,7.5,6.8,3.5,-.12,"#93602f");line(c,[[-10,6],[-6,1]],"#93602f",3.6);oval(c,-4,-.2,3.6,2.1,.12,"#a06c38");oval(c,-7.4,-1.6,1.9,.8,-.5,"#7b4d26");
  line(c,[[-6,-2],[-8,-6],[-7,-10]],"#e7cf9f",.9);line(c,[[-8,-6],[-11,-8.5]],"#e7cf9f",.9);line(c,[[-5,-2],[-4.6,-6],[-2.4,-9]],"#e7cf9f",.9);line(c,[[-4.6,-6],[-6,-8.6]],"#e7cf9f",.9);
  circ(c,-4.6,-.9,.55);c.fillStyle="#1a0f07";c.fill();line(c,[[-9.5,3.5],[-7,5.6]],"#d92d2d",1.4);oval(c,-21,6,1.6,1,.5,"#f1e2c6");
  c.save();if(red)sh(c,"#ff2a1f",11);circ(c,-.6,.2,red?2.1:1.4);c.fillStyle=red?"#ff4438":"#8e2a22";c.fill();if(red)c.fill();c.restore();c.restore()}
function sanie(c,x,y){c.save();c.translate(x,y); // (0,0) = przód sań
  line(c,[[-29,10.5],[-4,10.5],[1,8.5],[2.2,5.5],[.4,4.5]],"#e9c25c",1.3);line(c,[[-23,7],[-23,10.5]],"#e9c25c",1.1);line(c,[[-8,7],[-8,10.5]],"#e9c25c",1.1);
  oval(c,-22,-5,6.4,7.4,-.2,"#8a5a2c");oval(c,-24,-7,2.4,3.4,-.3,"#a87442"); // worek
  oval(c,-11.5,-2,5.2,6,0,"#d8262c");line(c,[[-9,-3],[-3.5,-2]],"#d8262c",2.8);circ(c,-2.8,-2,1.4);c.fillStyle="#fff";c.fill();
  circ(c,-10.8,-9.2,3);c.fillStyle="#f6c9a4";c.fill();oval(c,-10,-6.8,3.5,3,0,"#fff");c.beginPath();c.moveTo(-14,-10.4);c.quadraticCurveTo(-13,-17,-17.5,-14.8);c.quadraticCurveTo(-11,-20,-7.6,-10.6);c.closePath();c.fillStyle="#d8262c";c.fill();line(c,[[-13.8,-10.5],[-7.8,-10.7]],"#fff",1.8);circ(c,-17.6,-14.4,1.5);c.fillStyle="#fff";c.fill();
  circ(c,-9.4,-9,.5);c.fillStyle="#222";c.fill();
  c.beginPath();c.moveTo(-29,-5);c.quadraticCurveTo(-27,1,-20,0);c.lineTo(-7,0);c.quadraticCurveTo(-3,0,-1,-3);c.quadraticCurveTo(1,7,-6,7.6);c.lineTo(-24,7.6);c.quadraticCurveTo(-30,6,-29,-5);c.closePath();c.fillStyle=L(c,0,-4,0,8,[[0,"#c3202a"],[1,"#74101a"]]);c.fill();c.strokeStyle="#f0cf72";c.lineWidth=.8;c.stroke();c.restore()}
const mikolaj={
 under(c,w){rim(c,w,[[0,"#f08a80"],[.12,"#8f161c"],[.5,"#cf3038"],[.9,"#5b0b10"],[1,"#b0363c"]]);const b=win(5,w);clip(c,b,()=>{
   c.fillStyle=L(c,0,0,0,100,[[0,"#070b26"],[.6,"#1e2f6b"],[1,"#4a63a8"]]);c.fillRect(0,0,w,100);snow(c,w,55,66);
   const mx=w*.72;circ(c,mx,34,60);c.fillStyle=R(c,mx,34,18,60,[[0,"rgba(255,240,190,.38)"],[1,"rgba(255,240,190,0)"]]);c.fill();circ(c,mx,34,23);c.fillStyle=R(c,mx-6,27,2,30,[[0,"#fffbe8"],[.7,"#f6e6b4"],[1,"#d9c07f"]]);c.fill();
   for(const [a,d,r] of [[-8,-4,4],[6,8,5],[8,-10,2.6]])oval(c,mx+a,34+d,r,r*.85,0,"rgba(190,160,90,.22)");
   for(const [x,h] of [[12,9],[20,13],[28,8],[w-24,12],[w-14,8],[w-33,7]]){c.beginPath();c.moveTo(x-h*.42,78);c.lineTo(x,78-h);c.lineTo(x+h*.42,78);c.fillStyle="#16275a";c.fill()}
   hill(c,w,76,1.5,L(c,0,74,0,100,[[0,"#f3f8ff"],[1,"#b3c8e6"]]));
   for(const [p,l] of TK){const x=sx(w,p),r=p>S9+1e-6;line(c,[[x,78],[x,78+[2.5,3.5,5.5][l]]],r?"#c81e1e":"#14214d",[.6,.8,1.4][l])}
   for(const [t,p] of MK)T(c,t,sx(w,p)-(p===1?3:0),89,t[0]==="+"?8.5:10.5,p>S9+1e-6?"#c01818":"#14214d",{w:700})});recess(c,b,.6)},
 dyn(c,w,p,pk,raw){const q=cl(p,-.02,1.01),x=sx(w,q),y=47;clip(c,win(5,w),()=>{
   T(c,sT(raw),12,17,15,"#fff",{a:"left",f:MONO,w:700,g:"rgba(0,0,30,.8)"});T(c,dB(raw)+" dBm",raw>130?64:44,18,9,"#cfdcff",{a:"left",f:MONO,g:"rgba(0,0,30,.8)"});
   for(let i=0;i<46;i++){const t=i/46,px=x-58-t*(x-58),h=Math.sin(i*12.9898)*43758.5453,f=h-Math.floor(h);if(px>4){circ(c,px,y+7+(f-.5)*(5+15*t),.5+f*.9);c.fillStyle=`rgba(255,215,110,${((1-t)*.9).toFixed(2)})`;c.fill()}} // złoty pył
   line(c,[[x-30,y+3],[x-9,y+5]],"#e9c25c",.7);sanie(c,x-29,y+3);renifer(c,x,y,raw>=130);
   c.save();sh(c,"rgba(255,60,40,.8)",3);line(c,[[x,y+6],[x,77]],raw>=130?"#ff5145":"#ffe08a",1.1);c.restore();c.beginPath();c.moveTo(x,79.5);c.lineTo(x-3,74);c.lineTo(x+3,74);c.closePath();c.fillStyle=raw>=130?"#ff3b30":"#e0a92c";c.fill();
   const k=sx(w,cl(pk));circ(c,k,77.5,1.4);c.fillStyle="#fff";c.fill();c.strokeStyle="#14214d";c.lineWidth=.5;c.stroke()})},
 over(c,w){glass(c,win(5,w),.5)}};

// ---- sylwester: S9 = północ na szczycie łuku; od S9 fajerwerki (im mocniej, tym więcej), szampan w kieliszkach rośnie z sygnałem
const FW=[[.27,29,14,"#ffd257"],[.74,27,14,"#ff5f7a"],[.19,55,11,"#5fd3ff"],[.81,53,11,"#8df08a"],[.41,66,10,"#c79bff"],[.60,66,10,"#ffd257"]];
const boom=(c,x,y,r,col,a)=>{c.save();c.globalAlpha=a;sh(c,col,4);for(let i=0;i<16;i++){const t=i*PI/8,k=i%2?.72:1,X=Math.cos(t),Y=Math.sin(t);line(c,[[x+X*r*.3,y+Y*r*.3],[x+X*r*k*.82,y+Y*r*k*.82+r*.03]],col,.6);circ(c,x+X*r*k,y+Y*r*k+r*.06,.85);c.fillStyle="#fff";c.fill()}c.restore()};
const syear=()=>{const d=new Date();return d.getFullYear()+(d.getMonth()===11?1:0)};
const sg=w=>geo(w/2,92,66,-173,-10.19); // S9 (p=130/255) wypada dokładnie na „dwunastej”
const szk=(c,x,s,p)=>{c.save();c.translate(x,87);c.rotate(s*.13);const u=y=>3.2+2.6*Math.sin(cl((-13-y)/24)*PI*.62); // kieliszek; u = połowa szerokości na wysokości y
  const kont=y0=>{c.beginPath();c.moveTo(0,-12);for(let y=-13;y>=y0;y--)c.lineTo(-u(y),y);for(let y=Math.ceil(y0);y<=-13;y++)c.lineTo(u(y),y);c.closePath()};
  if(p===null){line(c,[[0,-12],[0,0]],"rgba(255,255,255,.75)",1);line(c,[[-5,0],[5,0]],"rgba(255,255,255,.75)",1.1);kont(-38);c.fillStyle="rgba(255,255,255,.10)";c.fill();c.strokeStyle="rgba(255,255,255,.65)";c.lineWidth=.7;c.stroke()}
  else{const y0=-14-21*cl(p);kont(y0);c.fillStyle=L(c,0,-36,0,-12,[[0,"#ffe9a0"],[1,"#d99a1e"]]);c.fill();line(c,[[-u(y0)+.6,y0],[u(y0)-.6,y0]],"#fffbe6",1.2);
    for(let i=0;i<7;i++){const y=-14-i*3.2;if(y>y0+1){circ(c,(i%3-1)*1.7,y,.5);c.fillStyle="rgba(255,255,255,.85)";c.fill()}}}c.restore()};
const sylwester={
 under(c,w){rim(c,w,GOLD);const b=win(5,w),x=w/2,g=sg(w);clip(c,b,()=>{c.fillStyle=L(c,0,0,0,100,[[0,"#05060f"],[.7,"#141433"],[1,"#33264f"]]);c.fillRect(0,0,w,100);snow(c,w,40,60);
   for(let X=4;X<w;){const W=6+rnd()*9,H=6+rnd()*13;c.fillStyle="#090a18";c.fillRect(X,95-H,W+.5,H);for(let y=97-H;y<93;y+=3)for(let q=X+1.5;q<X+W-1.5;q+=2.6)if(rnd()<.35){c.fillStyle="rgba(255,214,120,.65)";c.fillRect(q,y,1,1.2)}X+=W} // miasto
   arc(c,g,g.r,0,S9,"#f3d98f",1.2);arc(c,g,g.r+.6,S9,1,"#ff5f7a",2.6);ticks(c,g,{in:1,col:"#f3d98f",red:"#ff8ea2"});
   szk(c,w*.09,1,null);szk(c,w*.91,-1,null)});recess(c,b)},
 dyn(c,w,p,pk,raw){const g=sg(w);clip(c,win(5,w),()=>{szk(c,w*.09,1,p);szk(c,w*.91,-1,p);
   if(raw>=130){const n=1+(raw-130)/125*(FW.length-1);FW.forEach(([fx,y,r,col],i)=>{const a=cl(n-i);if(a>0)boom(c,w*fx,y,r*(.6+.4*a),col,a*.9)})}
   labels(c,g,g.r+9,10,{col:"#ffedbd",red:"#ff9db0",f:SERIF,w:700});
   T(c,""+syear(),w/2,54,15,raw>=130?"#ffe9a8":"rgba(243,217,143,.42)",{f:SERIF,w:700,ls:2,g:raw>=130?"rgba(255,200,80,.95)":0,gb:6});
   needle(c,g,p,{r0:4,r1:g.r-1,w0:2.8,w1:.8,col:"#f6d77f",hi:"#fffbe6"});hub(c,g.cx,g.cy,5,[[0,"#fff3c4"],[.5,"#d3a13a"],[1,"#5f430f"]]);
   const o={f:MONO,w:700,g:"rgba(0,0,0,.95)",gb:4};T(c,sT(raw),12,18,raw>130?13:18,"#fff3cf",{...o,a:"left"});T(c,dB(raw)+" dBm",w-12,18,10,"#e6dcff",{...o,a:"right"})})},
 over(c,w){glass(c,win(5,w),.5)}};
return [choinka,balwan,mikolaj,sylwester]})();
if(xmasOn(new Date()))SMG.M.push(...SMX);
