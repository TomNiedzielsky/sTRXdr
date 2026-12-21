// SPDX-License-Identifier: GPL-3.0-only
// node testdata/spec3d_test.js – 3.1.0: widmo 3D (web/spec3d.js): rzut zgodny z osią wykresu, płaskie wstęgi (jedna głębokość na wstęgę).
const {s3Proj,s3Bands}=require("../web/spec3d.js");const {hzToX}=require("../web/viewwin.js");let fails=0;
const ok=(c,m)=>{if(!c){console.log("FAIL",m);fails++}};const near=(a,b,t)=>Math.abs(a-b)<=(t||1e-6);
const W=1600,padL=36,cx=padL+(W-padL)/2,vs=14000000,sp=100000;
// płaszczyzna odniesienia (k=0) = ta sama kreska co na wykresie i w wodospadzie
for(const hz of [vs+1000,vs+sp/2,vs+sp-1000]){const x=hzToX(hz,vs,sp,padL,W);ok(near(s3Proj(x,300,0,cx,0)[0],x),"oś "+hz)}
// środek (VFO w CENTER) zostaje kreską przy każdej głębi; bliżej = dalej od środka, symetrycznie
for(const k of [0,0.2,0.35])ok(near(s3Proj(cx,500,k,cx,0)[0],cx),"środek k="+k);
const l=s3Proj(cx-300,200,0.3,cx,0),r=s3Proj(cx+300,200,0.3,cx,0);ok(l[0]<cx-300&&r[0]>cx+300&&near(cx-l[0],r[0]-cx),"perspektywa");
// wstęgi: szum = 0, każda wstęga jedna głębokość na całej szerokości, mocniejsza bliżej
const {s3Shift}=require("../web/spec3d.js");
const N=100,bins=new Uint8Array(N),out=new Uint8Array(N);let st={tr:[]};
// testy algorytmu wstęg na stałych parametrach (zestaw z 18.12 rano), niezależnie od zmian domyślnych
const ALG={sm:0,gap:3,edge:1,glue:30};
const row=(f,o2)=>{bins.fill(80);f();return Array.from(s3Bands(bins,st,100,210,out,o2||ALG))};
const ssb=()=>{for(let i=20;i<30;i++)bins[i]=150+(i%3)*20;bins[24]=120},cw=v=>()=>{for(let i=60;i<63;i++)bins[i]=v};
let o=row(()=>{ssb();cw(120)()});
ok(o[5]===0&&o[45]===0&&o[90]===0,"szum = tło");
ok(o.slice(19,31).every(v=>v===o[20])&&o[20]>0,"SSB jedna głębokość (z dołkiem) "+o.slice(18,32));
ok(o.slice(59,64).every(v=>v===o[60])&&o[60]>0,"CW jedna głębokość");ok(o[20]>o[60],"mocniejsza bliżej");
// C2: stacja CW chwilę nie nadaje i wraca słabsza – ślad trzyma głębokość (bez skoku = bez ukosu)
const z0=o[60];for(let k=0;k<5;k++)row(ssb);o=row(()=>{ssb();cw(108)()});ok(Math.abs(o[60]-z0)<=z0*0.05+2,"CW po przerwie "+z0+"→"+o[60]);
// SSB z wahaniami siły – głębokość prawie stała
const zs=o[20];for(let k=0;k<20;k++)o=row(()=>{ssb();if(k%2)for(let i=20;i<30;i++)bins[i]-=25});ok(Math.abs(o[20]-zs)<=zs*0.15,"SSB stabilna "+zs+"→"+o[20]);
// nowa, mocna stacja pojawia się od razu blisko; dwie stacje obok siebie się nie mieszają
st={tr:[]};o=row(()=>{for(let i=40;i<44;i++)bins[i]=210;for(let i=50;i<53;i++)bins[i]=115});
ok(o[41]>200&&o[51]>0&&o[51]<o[41]/2,"dwie stacje osobno "+o[41]+" / "+o[51]);
// strojenie: ślad przesuwa się z widmem i dalej trzyma głębokość
const zt=o[51];s3Shift(st,10);o=row(()=>{for(let i=30;i<34;i++)bins[i]=210;for(let i=40;i<43;i++)bins[i]=112});ok(Math.abs(o[41]-zt)<=3,"strojenie "+zt+"→"+o[41]);
// C3: kursor VFO = płaszczyzna; wstęga na częstotliwości VFO leży na niej przy każdej głębi (CENTER i FIX, VFO poza środkiem)
const {s3PlaneX}=require("../web/spec3d.js");
for(const vfo of [vs+sp/2,vs+sp*0.12,vs+sp*0.88])for(const k of [0,0.1,0.2,0.35])for(const y of [0,150,400]){
  const xv=hzToX(vfo,vs,sp,padL,W),p=s3Proj(xv,y,k,cx,0),y1=400,f=s3Proj(xv,y1,0.35,cx,0);
  if(y===0)ok(near(p[0],s3PlaneX(xv,k,cx)),`VFO ${vfo} k=${k}: górna krawędź`);
  // punkt wstęgi leży na promieniu od punktu zbiegu przez (xv,y) – czyli wewnątrz rysowanej płaszczyzny (czworokąt xv,0 – xv,y1 – f – x0,0)
  const cross=(p[0]-cx)*y-(p[1])*(xv-cx);ok(near(cross,0,1e-6*W*W),`VFO ${vfo} k=${k} y=${y}: na płaszczyźnie`);
  ok(Math.abs(p[0]-cx)>=Math.abs(xv-cx)-1e-9&&Math.abs(p[0]-cx)<=Math.abs(f[0]-cx)+1e-9,`VFO ${vfo} k=${k}: między krawędziami`)}
// okno „Regulacje 3D”: wartości testowe („Zeruj”) leżą w zakresie suwaków, klucze się nie powtarzają
const {S3PAR,S3OPT,S3D0}=require("../web/spec3d.js");const keys=new Set();
for(const p of S3PAR){ok(p.d>=p.min&&p.d<=p.max&&p.st>0,"zakres "+p.k);ok(!keys.has(p.k),"powtórka "+p.k);keys.add(p.k);ok(p.n&&p.ne,"nazwy "+p.k)}
for(const p of S3OPT)ok(p.o.some(o=>o[0]===p.d),"opcja "+p.k);
ok(S3D0.s3Depth===53&&S3D0.s3Persp===0.23&&S3D0.s3Cy===0&&S3D0.s3Pt===1.3&&S3D0.s3Bri===1.75&&S3D0.s3Thr===21&&S3D0.s3Sm===2&&S3D0.s3Ttl===60&&S3D0.s3Gap===5&&S3D0.s3Edge===5&&S3D0.s3Up===0.01&&S3D0.s3Down===0.005,"domyślne = zestaw SQ9TN (18.12.2026 wieczór)");
// opcje testowe Tomka: domyślnie wyłączone (zachowanie bez zmian)
ok(S3D0.s3VfoBw==="slab"&&S3D0.s3VfoR==="thin"&&S3D0.s3VfoW===12&&S3D0.s3VfoA===35&&S3D0.s3VfoC==="#ff9a3c","tafla VFO: gruba szklana tafla (decyzja Tomka 18.12), bursztyn 12 px (zestaw Tomka)");
// gruba szklana tafla o grubości kreski (prośba Tomka 18.12): opcja „slab”, bryła na środku VFO, szerokość = grubość kreski
{const {s3VfoX,S3OPT}=require("../web/spec3d.js");const o=S3OPT.find(p=>p.k==="s3VfoBw").o.map(x=>x[0]);
 ok(o.includes("line")&&o.includes("slab")&&o.includes("rx"),"VFO: kreska, gruba tafla i pasmo odbioru do wyboru");
 const sl=s3VfoX("slab",500,24,400,700,2);ok(near(sl[0],488)&&near(sl[1],512),"gruba tafla: 24 px na środku VFO");
 const rx=s3VfoX("rx",500,24,520,820,2);ok(near(rx[0],520)&&near(rx[1],820),"szkło pasma odbioru bez zmian");
 ok(near(s3VfoX("slab",500,0,0,0,2)[1]-s3VfoX("slab",500,0,0,0,2)[0],2),"gruba tafla nigdy cieńsza niż 1 px ekranu")}
ok(S3OPT.filter(p=>/^#/.test(p.d)).every(p=>p.c===1&&p.o.every(o=>/^#[0-9a-f]{6}$/i.test(o[0]))),"kolory: pełna paleta (c:1), podpowiedzi #rrggbb");
ok(S3D0.s3Glue===50&&S3D0.s3Grid===0,"sklejanie domyślnie 50 wierszy, siatka wył.");
ok(S3D0.s3GridR===52&&S3D0.s3GridV===19,"siatka (wył.): zapamiętane wartości Tomka");
ok(S3D0.s3GridZ===3&&S3D0.s3GridX===3&&S3D0.s3Anch==="back","siatka 3 warstwy ×3, kotwica tył");
// kotwica „przód”: przy zmianie głębi pełna głębia (przód) stoi w miejscu, a tył ucieka do punktu zbiegu
{const cx=500,cy=0;for(const km of [0.1,0.25,0.4]){const A=1-km,p=s3Proj(900,300,km,cx,cy,A),q=s3Proj(900,300,0,cx,cy,A);
  ok(near(p[0],900)&&near(p[1],300),"przód nieruchomy kmax="+km);ok(Math.abs(q[0]-cx)<400&&q[1]<300,"tył bliżej punktu zbiegu kmax="+km)}
  ok(near(s3Proj(900,300,0.2,cx,cy)[0],s3Proj(900,300,0.2,cx,cy,1)[0]),"kotwica tył = jak dotąd")}
// sklejanie w czasie: SSB rwie się na kawałki w różnych miejscach – z opcją cała stacja ma jedną głębokość, także w krótkiej przerwie
{const frag=[[20,24],[26,29],[21,23],[25,29],[20,22]];const run=glue=>{const s={tr:[]},b=new Uint8Array(N),u=new Uint8Array(N),res=[];
  for(let r=0;r<12;r++){b.fill(80);if(r!==7){const f=frag[r%5];for(let i=f[0];i<=f[1];i++)b[i]=150+(r%3)*25}
    res.push(Array.from(s3Bands(b,s,100,210,u,{sm:0,glue})))}return res};
  const g0=run(0),g8=run(8);ok(g0[7].slice(18,32).every(v=>v===0),"bez sklejania przerwa pusta");
  ok(g8[7][22]>0,"sklejanie łata przerwę");
  for(const r of [4,6,8,10]){const v=g8[r].slice(20,30);ok(v.every(x=>x===v[0])&&v[0]>0,"sklejanie: jedna wstęga w wierszu "+r+" "+v)}
  ok(g8[11][10]===0&&g8[11][40]===0,"sklejanie nie rozlewa się na szum")}
// sklejanie dłuższe niż „Pamięć stacji”: przerwa 20 wierszy przy pamięci 5 i sklejaniu 30 – stacja wraca na tę samą głębokość
{const s={tr:[]},b=new Uint8Array(N),u=new Uint8Array(N),row=on=>{b.fill(0);if(on)for(let x=20;x<=28;x++)b[x]=180;return Array.from(s3Bands(b,s,100,210,u,{sm:0,ttl:5,glue:30}))};
  for(let r=0;r<10;r++)row(true);const z0=row(true)[24];let gap=true;for(let r=0;r<20;r++)gap=gap&&row(false)[24]===z0;
  ok(gap,"sklejanie 30 > pamięć 5: przerwa 20 wierszy wypełniona");ok(s.tr.length===1&&row(true)[24]===z0,"po przerwie ta sama stacja i głębokość");
  for(let r=0;r<31;r++)row(false);ok(s.tr.length===0,"po sklejaniu stacja zapomniana")}
// kolejne opcje testowe – domyślnie wyłączone; VFO domyślnie jak dotąd (płaszczyzna przez całą głębię)
ok(S3D0.s3Far===0&&S3D0.s3Mtn===0&&S3D0.s3Lbl==="on"&&S3D0.s3Drag==="on"&&S3D0.s3VfoP==="plane","opcje: oddal/góry wył., znaki Clustera wł. (19.12), mysz wł., VFO tafla");
// znak Clustera przy wstędze: głębokość śladu stacji pod częstotliwością spotu
{const {s3TrackAt}=require("../web/spec3d.js");const s={tr:[{a:10,b:14,t:.8},{a:40,b:42,t:.3}]};
  ok(s3TrackAt(s,12)===.8&&s3TrackAt(s,43)===.3&&s3TrackAt(s,25)===-1,"ślad pod spotem")}
// skala S-metra: przeliczka jak smeter.js (S9 = 130 → −73 dBm)
{const {s3SmDbm}=require("../web/spec3dsm.js");ok(s3SmDbm(0)===-127&&s3SmDbm(130)===-73&&s3SmDbm(255)===-13,"dBm z S-metra");
  const {S3D0}=require("../web/spec3d.js");ok(S3D0.s3SmS==="off","skala S domyślnie wył.")}
// zgłoszenie Tomka 18.12.2026 (FIX): stacja dostrojona przy brzegu widma, wstęga blisko (k>0) – przy stałym punkcie
// zbiegu (50%) leży obok kreski VFO; przy punkcie zbiegu „za VFO” zawsze na niej
{const {s3VanX}=require("../web/spec3d.js"),pw=1600,pl=36,xv=hzToX(vs+5000,vs,sp,pl,pw),k=0.3;
 const cFix=s3VanX("fix",xv,pl,pw,0.5),cV=s3VanX("vfo",xv,pl,pw,0.5);
 ok(Math.abs(s3Proj(xv,100,k,cFix,0)[0]-xv)>50,"stały punkt zbiegu: wstęga przy brzegu przesunięta od VFO");
 for(const kk of [0,0.1,0.3])ok(near(s3Proj(xv,100,kk,cV,0)[0],xv),"za VFO: stacja na VFO na głębokości "+kk);
 ok(near(cFix,pl+(pw-pl)*0.5),"stały = suwak %");ok(s3VanX("vfo",-500,pl,pw,0.5)===pl,"VFO poza widmem → brzeg");
 ok(near(s3VanX("vfo",NaN,pl,pw,0.25),pl+(pw-pl)*0.25),"brak VFO → suwak")}
// prośba Tomka 18.12.2026: dalsza krawędź bryły VFO własnym kolorem (do wyboru), inny niż VFO
{const {S3OPT,S3D0}=require("../web/spec3d.js"),o=S3OPT.find(q=>q.k==="s3VfoC2");
 ok(o&&o.c&&/^#[0-9a-f]{6}$/i.test(S3D0.s3VfoC2)&&S3D0.s3VfoC2!==S3D0.s3VfoC,"opcja koloru dalszej krawędzi VFO")}
// domyślne Tomka (wygładzanie 2, przerwa 5, brzegi 5): dwie stacje SSB 3 kHz obok siebie (odstęp 12 binów) nadal osobno
st={tr:[]};{const q=row(()=>{for(let i=30;i<40;i++)bins[i]=210;for(let i=52;i<62;i++)bins[i]=130},{});ok(q[35]>0&&q[57]>0&&q[35]!==q[57],"domyślne: dwie stacje osobno "+q[35]+" / "+q[57])}
// 3.2.0: klik w znak Clustera w 3D = spot pod kursorem (częstotliwość spotu, nie miejsce na osi)
{const {s3SpotAt}=require("../web/spec3d.js");const a={c:"SP9X",f:7074300},b={c:"DL1A",f:7080000};
  const R=[{x:100,y:50,w:40,h:14,s:a},{x:300,y:80,w:40,h:14,s:b}];
  ok(s3SpotAt(R,120,57)===a&&s3SpotAt(R,339,93)===b&&s3SpotAt(R,200,57)===null&&s3SpotAt([],1,1)===null,"klik w znak 3D")}
// 19.12 (prośby Tomka): ramka częstotliwości nad VFO przy samym 3D, lustrzana skala S, znaki Clustera bez wstęgi na górze
{const m=require("../web/spec3d.js"),src=require("fs").readFileSync(__dirname+"/../web/spec3d.js","utf8");
 ok(m.s3FmtHz(7074000)==="7.074.000"&&m.s3FmtHz(14195050)==="14.195.050"&&m.s3FmtHz(475500)==="0.475.500","częstotliwość jak na wyświetlaczu");
 const o=m.S3OPT.find(x=>x.k==="s3VfoF");ok(o&&o.d==="on"&&!o.h,"opcja „Częstotliwość nad VFO” w oknie, domyślnie wł.");
 ok(/function vfoFreqOn\(\)\{return P\.s3Graph==="off"&&P\.s3VfoF!=="off"\}/.test(src),"ramka tylko bez górnego wykresu");
 const pl=36,pw=1636,xl=pl+(pw-pl)*.2;ok(Math.abs(m.s3Mirror(xl,pl,pw)-(pl+(pw-pl)*.8))<1e-9,"lustro 20% → 80%");
 ok(/setLineDash/.test(src.slice(src.indexOf("function smScale"),src.indexOf("let lblRects"))),"pozioma linia łączy znaki S");
 {const R=[{x:100,y:4,w:80,h:17}],y1=m.s3Bump(R,120,4,50,14,4);R.push({x:120,y:y1,w:50,h:14});const y2=m.s3Bump(R,130,4,50,14,4);
  ok(y1===36&&y2===52&&m.s3Bump(R,400,4,50,14,4)===4,"znaki i ramka VFO nie nachodzą – piętro niżej");
  ok(m.s3Bump([{x:0,y:0,w:999,h:999}],10,4,20,14,3)===4+3*16,"najwyżej n pięter")}
 ok(/let px=x,py=y0;if\(t>=0\)\[px,py\]=s3Proj/.test(src)&&!/if\(t<0\)continue/.test(src),"znak bez wstęgi nie znika – idzie na górę");
 ok(/if\(!P\.s3LblV2\)\{P\.s3Lbl="on";P\.s3LblV2=1\}/.test(src),"znaki Clustera włączone raz wszystkim");
 const app=require("fs").readFileSync(__dirname+"/../web/app.js","utf8");ok(/S3D\.spotAt\(evX\(e,el\),evY\(e,el\)\);if\(s3\)\{spotClick\(s3\)/.test(app)&&/function spotClick\(s\)\{[\s\S]{0,200}send\(\{cmd:"mode"/.test(app),"klik w znak = częstotliwość i emisja spotu")}
// 19.12 (prośba Tomka): „Wysokość wiersza / spadanie” płynnie 0,5–1,0 co 0,05; wielkość punktu i jasność w oknie
{const m=require("../web/spec3d.js"),r=m.S3PAR.find(p=>p.k==="s3Row"),pt=m.S3PAR.find(p=>p.k==="s3Pt"),br=m.S3PAR.find(p=>p.k==="s3Bri");
 ok(r.min===0.5&&r.max===1&&r.st===0.05&&r.d===0.5&&!r.h,"wiersz 0,5–1,0 co 0,05");ok(pt&&!pt.h&&br&&!br.h,"punkt i jasność widoczne w oknie")}
// 19.12 (decyzja Tomka): skala S stała S1…S9+60 (wcześniej skakała z poziomami widma, widać było jeden znak),
// linia w kolorze z okna ⚙ 3D pokazuje wskazanie S-metra programu (szybko w górę, powoli w dół)
{const {S3SM_MARKS,s3SmText,s3SmDepth,s3SmBall,s3SmDbm}=require("../web/spec3dsm.js");
 ok(S3SM_MARKS.map(m=>m[0]).join()==="S1,S3,S5,S7,S9,+20,+40,+60","wszystkie znaki S1…S9+60");
 ok(s3SmDepth(-121)===0&&s3SmDepth(-13)===1&&s3SmDepth(-73)>0.4&&s3SmDepth(-73)<0.5&&s3SmDepth(-200)===0&&s3SmDepth(0)===1,"stała głębokość znaków");
 ok(s3SmDepth(s3SmDbm(130))===s3SmDepth(-73),"linia S-metra na tej samej skali co znaki");
 ok(s3SmText(0)==="S0"&&s3SmText(130)==="S9"&&s3SmText(65)==="S5"&&s3SmText(255)==="S9+60"&&s3SmText(172)==="S9+20","tekst odczytu S");
 ok(s3SmBall(null,80,0.1)===80&&s3SmBall(80,120,0.1)===120,"wskazanie: szybko w górę");
 ok(s3SmBall(120,40,0.5,40)===100&&s3SmBall(100,90,1,40)===90,"wskazanie: powoli w dół, nie niżej niż odczyt");
 const {S3OPT,S3D0}=require("../web/spec3d.js"),o=S3OPT.find(x=>x.k==="s3SmC");
 ok(o&&o.c===1&&S3D0.s3SmC==="#5dff8a","kolor linii S-metra do wyboru (paleta), domyślnie zielony");
 const sp=require("fs").readFileSync(require("path").join(__dirname,"..","web","spec3d.js"),"utf8");
 ok(!/s3Levels\(\)/.test(sp.slice(sp.indexOf("function smScale"),sp.indexOf("function smNowMark"))),"skala S nie zależy od poziomów widma");
 ok(/smNow=\{raw,t:Date\.now\(\)\}/.test(sp)&&/now-smNow\.t>2000/.test(sp),"odczyt S-metra; stary (TX) – bez linii");
 ok(/P\.s3SmS==="on"\?P\.s3SmHide\+P\.s3SmC\+/.test(sp),"zmiana odczytu / koloru odświeża nakładkę");
 const ui=require("fs").readFileSync(require("path").join(__dirname,"..","web","spec3dui.js"),"utf8");ok(/"s3SmS","s3SmC"/.test(ui),"kolor w oknie obok skali S");}
// 19.12 (prośba Tomka): skala głębi stała – wstęgi nie pływają, gdy odezwie się inna (mocniejsza) stacja
{const {s3Hi,S3D0}=require("../web/spec3d.js");
 if(S3D0.s3Scale!=="hold"){console.log("FAIL: domyślnie skala AUTO-HOLD (decyzja Tomka 21.12)");fails++}
 if(s3Hi("fix",100,150,60)!==160||s3Hi("fix",100,250,60)!==160){console.log("FAIL: stała skala zależy od najsilniejszej stacji");fails++}
 if(s3Hi("auto",100,250,60)!==250||s3Hi("auto",100,105,60)!==115){console.log("FAIL: AUTO jak dawniej");fails++}
 // ta sama stacja (poziom 140) – głębokość taka sama, czy obok gra słaba, czy mocna stacja
 const st1={tr:[]},st2={tr:[]},o=new Uint8Array(64),b=new Uint8Array(64).fill(80);
 for(let i=20;i<26;i++)b[i]=140;const z1=s3Bands(b,st1,100,s3Hi("fix",100,150,60),o,{sm:0})[22];
 for(let i=40;i<46;i++)b[i]=250;const z2=s3Bands(b,st2,100,s3Hi("fix",100,250,60),o,{sm:0})[22];
 if(z1!==z2||!z1){console.log("FAIL: przy stałej skali wstęga przesunęła się przez inną stację",z1,z2);fails++}}
// 19.12 (prośba Tomka): AUTO-HOLD – przez 10 s jak AUTO (największy zakres), potem trzyma; od nowa po zmianie pasma
{const {s3HoldHi,S3OPT}=require("../web/spec3d.js"),h={};let t=0,r=0;
 // wiersze widma co 0,25 s; pk = najsilniejsza stacja (średnia krocząca), próg 100
 const run=(ms,thr,pk,f)=>{for(const e=t+ms;t<e;t+=250)r=s3HoldHi(h,thr,pk,f,1e5,t);return r};
 if(!S3OPT.find(x=>x.k==="s3Scale").o.some(x=>x[0]==="hold")){console.log("FAIL: brak opcji AUTO-HOLD");fails++}
 run(3000,100,150,7.0e6);run(3000,100,180,7.0e6);const a=run(3000,100,130,7.0e6); // uczy się: największy zakres 80
 run(1000,100,130,7.0e6);const b=run(5000,100,250,7.0e6);                        // po 10 s mocna stacja – trzyma 80
 const c=run(500,110,250,7.02e6);                                                // szum w górę, małe przestrojenie – 110+80
 if(a!==180||b!==180||c!==190){console.log("FAIL: AUTO-HOLD nie trzyma po 10 s",a,b,c);fails++}
 const d=run(500,100,250,14.0e6);                                                // inne pasmo – uczy się od nowa
 if(d!==250){console.log("FAIL: AUTO-HOLD po zmianie pasma",d);fails++}
 t+=5000;const e=run(250,100,120,14.0e6);                                         // przerwa >2 s (była inna opcja) – od nowa
 if(e!==120){console.log("FAIL: AUTO-HOLD po przerwie",e);fails++}
 // 21.12: nadawanie 30 s (status co 0,5 s) – miarka zostaje, choć po nim odzywa się mocniejsza stacja
 const {s3HoldKeep}=require("../web/spec3d.js");run(11000,100,160,14.0e6);
 for(let i=0;i<60;i++){t+=500;s3HoldKeep(h,t)}
 const g=run(500,100,240,14.0e6);if(g!==160){console.log("FAIL: AUTO-HOLD po nadawaniu",g);fails++}
 // nadawanie w trakcie pomiaru nie zjada 10 s pomiaru
 const k={};s3HoldHi(k,100,120,7e6,1e5,0);for(let x=500;x<=20000;x+=500)s3HoldKeep(k,x);
 if(s3HoldHi(k,100,180,7e6,1e5,20250)!==180){console.log("FAIL: AUTO-HOLD: PTT skróciło pomiar");fails++}}
// 19.12 (prośba Tomka): linia S-metra chowa się tylko tam, gdzie zasłania ją mocniejsza (bliższa) wstęga – z perspektywą
{const {s3SmVis,s3SmOcc}=require("../web/spec3dsm.js");const {s3Proj}=require("../web/spec3d.js");
 const ok=(c,m)=>{if(!c){console.log("BŁĄD:",m);fails++}};
 // płaska wstęga na głębokości 0,1 między x 400 a 500 (wszystkie wiersze); linia na głębokości 0,02
 const band=(kb)=>(x,y)=>x>=400&&x<=500?kb:-1,A=1,cx=500,cy=300,kmax=.12,k=.02,y=200;
 const occ=(x,kb)=>s3SmOcc(x,y,k,kmax,cx,cy,A,band(kb));
 ok(Math.abs(occ(450,.1)-.1)<1e-9,"wstęga mocniejsza zasłania linię");
 ok(occ(395,.1)>0,"perspektywa: bliższa wstęga zasłania punkt przesunięty na ekranie (x 395)");
 ok(occ(600,.1)<0,"poza wstęgą linia widoczna");
 ok(occ(450,.01)<0,"słabsza (dalsza) wstęga nie zasłania linii");
 // zasłonięty punkt linii i punkt wstęgi trafiają w ten sam piksel ekranu
 {const x=420,kr=.1,f=(A/(1-k))*(1-kr)/A,xp=cx+(x-cx)*f,yp=cy+(y-cy)*f,a=s3Proj(x,y,k,cx,cy,A),b=s3Proj(xp,yp,kr,cx,cy,A);
  ok(Math.abs(a[0]-b[0])<1e-6&&Math.abs(a[1]-b[1])<1e-6,"rzut: ten sam punkt ekranu")}
 // tylko fragment przecięcia znika, reszta linii zostaje
 const seg=s3SmVis(300,700,1,x=>occ(x,.1),k);
 ok(seg.length===2&&seg[0][0]===300&&seg[1][1]===700,"dwa widoczne odcinki po obu stronach wstęgi: "+JSON.stringify(seg));
 ok(seg[0][1]>385&&seg[0][1]<400&&seg[1][0]>499&&seg[1][0]<503,"luka tylko na wstędze: "+JSON.stringify(seg));
 ok(JSON.stringify(s3SmVis(300,700,1,()=>-1,k))==="[[300,700]]","bez wstęg – cała linia");
 const {S3OPT}=require("../web/spec3d.js");ok((S3OPT.find(p=>p.k==="s3SmHide")||{}).d==="on","opcja s3SmHide domyślnie wł. (decyzja Tomka)");}
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("spec3d OK");
