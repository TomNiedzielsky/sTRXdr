// SPDX-License-Identifier: GPL-3.0-only
"use strict";
// 3.1.0 (C1): widmo 3D – nowy typ widma (WebGL2) w miejscu wodospadu, nad nim mniejszy wykres.
// Oś X i czas (w dół) jak w wodospadzie; siła sygnału = głębokość: mocne wstęgi wychodzą do przodu.
// Płaszczyzna odniesienia (z=0) pokrywa się z osią wykresu, więc klik i strojenie działają jak w wodospadzie
// (płótna 3D nie łapią myszy – klik trafia w #wf pod spodem). Ukryte przy widmie ze sweepu S-metra.

// ---- Matematyka rzutu (wspólna dla shadera, nakładki i testu testdata/spec3d_test.js) ----
// k ∈ [0, kmax): 0 = płaszczyzna odniesienia (oś wykresu), większe = bliżej widza (mocniejsza wstęga).
// Wstęga od razu ma swoją głębokość i tylko spada (decyzja Tomka: bez „wchodzenia w głąb”).
// A: kotwica – 1 = płaszczyzna odniesienia (tył) nieruchoma; 1-kmax = przód nieruchomy, a tył ucieka do punktu zbiegu.
function s3Proj(x,y,k,cx,cy,A=1){const s=A/(1-k);return [cx+(x-cx)*s,cy+(y-cy)*s,s]}
// Wstęgi (3.1.0, prośba Tomka: płaskie, jedna wstęga = jedna głębokość): w wierszu szukamy grup sąsiednich binów nad progiem
// (wygładzenie trójkątne o promieniu s3Sm – 1 = 1-2-1, przerwa do s3Gap binów nie dzieli wstęgi, brzegi +s3Edge). C2 – śledzenie stacji: każda wstęga jest
// dopasowywana do „śladu” z poprzednich wierszy (największa wspólna szerokość) i dziedziczy jego głębokość, zmienianą powoli
// (szybciej w górę, wolno w dół). Ślad żyje s3Ttl wierszy bez sygnału, więc przerwy w CW nie zmieniają głębokości.
// Wynik: 0 = tło (nie rysujemy), 1…255 = głębokość całej wstęgi. Stan śladów: st={tr:[]}.
// Regulacje 3D (okno „Regulacje 3D”, spec3dui.js; h:1 = schowane w oknie, wartość zostaje z P / zestawu): klucz w P, nazwa PL/ENG, zakres, krok, wartość domyślna (= „Zeruj”).
// Domyślne = zestaw Tomka 18.12.2026 (wieczór, test 3.1.0) – decyzja Tomka: „to są ustawienia domyślne”.
// 18.12.2026: domyślne = zestaw SQ9TN pod SSB (sklejanie 30, pamięć 60, VFO tafla) – „dobry kierunek”.
const S3PAR=[
 {k:"s3Depth",n:"Głębia",ne:"Depth",min:0,max:100,st:1,d:53},
 {k:"s3Persp",h:1,n:"Siła perspektywy",ne:"Perspective strength",min:0.05,max:0.6,st:0.01,d:0.23},
 {k:"s3Cx",n:"Punkt zbiegu – poziomo (%)",ne:"Vanishing point – horizontal (%)",min:0,max:100,st:1,d:50},
 {k:"s3Cy",n:"Punkt zbiegu – pionowo (%)",ne:"Vanishing point – vertical (%)",min:-100,max:100,st:1,d:0},
 {k:"s3Row",n:"Wysokość wiersza (px)",ne:"Row height (px)",t:"Jak szybko obraz spada w głąb",te:"How fast the picture falls into depth",min:0.5,max:1,st:0.05,d:0.5},
 {k:"s3Pt",n:"Wielkość punktu",ne:"Point size",min:0.6,max:3,st:0.02,d:1.3},
 {k:"s3Bri",n:"Jasność",ne:"Brightness",min:0.3,max:2.5,st:0.05,d:1.75},
 {k:"s3Thr",n:"Próg – korekta",ne:"Threshold – correction",min:0,max:60,st:1,d:21},
 {k:"s3Sig",h:1,n:"Próg AUTO (× szum)",ne:"AUTO threshold (× noise)",min:0.5,max:6,st:0.1,d:1.5},
 {k:"s3Sm",h:1,n:"Wygładzanie (biny)",ne:"Smoothing (bins)",min:0,max:4,st:1,d:2},
 {k:"s3Gap",h:1,n:"Przerwa we wstędze (biny)",ne:"Gap inside a signal (bins)",min:0,max:10,st:1,d:5},
 {k:"s3Edge",h:1,n:"Poszerzenie brzegów (biny)",ne:"Edge widening (bins)",min:0,max:5,st:1,d:5},
 {k:"s3Rng",n:"Zakres głębi",ne:"Depth range",t:"Skala stała: jak mocna stacja stoi już na samym przodzie (nad szumem)",te:"Fixed scale: how strong a station must be to stand right at the front (above noise)",min:20,max:200,st:1,d:60},
 {k:"s3Ttl",n:"Pamięć stacji (wiersze)",ne:"Station memory (rows)",min:1,max:60,st:1,d:60},
 {k:"s3Up",h:1,n:"Szybkość zbliżania",ne:"Approach speed",min:0.01,max:1,st:0.01,d:0.01},
 {k:"s3Down",h:1,n:"Szybkość oddalania",ne:"Recede speed",min:0.005,max:0.5,st:0.005,d:0.005},
 {k:"s3Glue",n:"Sklejanie wstęg",ne:"Join signals",t:"Ile wierszy wstęga trzyma się mimo przerw w mowie (0 = wył.)",te:"How many rows a signal holds through speech gaps (0 = off)",min:0,max:60,st:1,d:50},
 {k:"s3Grid",n:"Siatka głębi",ne:"Depth grid",t:"Jasność siatki (0 = wył.)",te:"Grid brightness (0 = off)",min:0,max:100,st:1,d:0},
 {k:"s3GridR",h:1,n:"Siatka – linie poziome co (wiersze)",ne:"Grid – horizontal lines every (rows)",min:5,max:100,st:1,d:52},
 {k:"s3GridV",h:1,n:"Siatka – linie pionowe (%)",ne:"Grid – vertical lines (%)",min:0,max:100,st:1,d:19},
 {k:"s3GridZ",h:1,n:"Siatka – warstwy w głąb",ne:"Grid – layers in depth",min:1,max:12,st:1,d:3},
 {k:"s3GridX",h:1,n:"Siatka – gęstość linii pionowych (×)",ne:"Grid – vertical line density (×)",min:1,max:5,st:1,d:3},
 {k:"s3Far",h:1,n:"Mniejsze punkty w oddali (0 = wył.)",ne:"Smaller points far away (0 = off)",min:0,max:100,st:1,d:0},
 {k:"s3Mtn",n:"Góry",ne:"Mountains",t:"Wyciąga wstęgi w górę według siły sygnału – powstaje na nich faktura (px, 0 = wył.)",te:"Pulls signals up by strength, giving them a texture (px, 0 = off)",min:0,max:60,st:1,d:0},
 {k:"s3Fr",n:"Wysokość wykresu (%)",ne:"Graph height (%)",min:10,max:70,st:1,d:10},
 {k:"s3VfoW",n:"VFO – grubość (px)",ne:"VFO – width (px)",min:1,max:30,st:1,d:12},
 {k:"s3VfoA",n:"VFO – przezroczystość",ne:"VFO – opacity",min:0,max:100,st:1,d:35}];
// c:1 = pełna paleta kolorów (o = podpowiedzi) – prośba Tomka 18.12.2026
const S3OPT=[{k:"s3VfoC",n:"VFO – kolor",ne:"VFO – colour",d:"#ff9a3c",c:1,o:[["#ff4d3d","czerwony","red"],["#ffffff","biały","white"],["#38e8ff","cyjan","cyan"],["#7dff5a","zielony","green"],["#ff9a3c","bursztyn","amber"]]},
 {k:"s3VfoBw",n:"VFO – kształt",ne:"VFO – shape",d:"slab",o:[["line","kreska","line","grubość z suwaka VFO – grubość","width from the VFO – width slider"],["slab","tafla","pane","gruba szklana tafla o grubości kreski","thick glass pane, line width"],["rx","pasmo odbioru","passband","szkło na szerokość filtra odbioru","glass as wide as the receive filter"]]},
 {k:"s3VfoC2",h:1,n:"VFO – kolor dalszej krawędzi szklanej tafli",ne:"VFO – colour of the far edge of the glass pane",d:"#ffffff",c:1,o:[["#ffffff","biały","white"],["#ffd23c","żółty","yellow"],["#38e8ff","cyjan","cyan"],["#7dff5a","zielony","green"],["#ff4d3d","czerwony","red"]]},
 {k:"s3VfoR",h:1,n:"VFO – ramka szklanej tafli",ne:"VFO – glass pane frame",d:"thin",o:[["thin","delikatna","subtle"],["none","bez ramki","none"]]},
 {k:"s3Anch",h:1,n:"Głębia – co stoi w miejscu",ne:"Depth – what stays fixed",d:"back",o:[["back","tył","back"],["front","przód","front"]]},
 {k:"s3Scale",n:"Skala głębi",ne:"Depth scale",d:"hold",o:[["hold","AUTO-HOLD","AUTO-HOLD","przez 10 s mierzy najsilniejszą stację, potem trzyma wstęgi na swoich głębokościach w całej głębi (od nowa po zmianie pasma)","measures the strongest station for 10 s, then holds signals at their depths across the whole depth (again after band change)"],["fix","Stała","Fixed","głębokość zależy tylko od siły stacji (suwak Zakres głębi)","depth depends only on station strength (Depth range slider)"],["auto","AUTO","AUTO","przód = najsilniejsza stacja teraz; wstęgi pływają, gdy odezwie się mocniejsza","front = strongest station now; signals float when a stronger one appears"]]},
 {k:"s3SmS",n:"Skala S-metra",ne:"S-meter scale",t:"Linijka S1…S9+60 w głębi",te:"S1…S9+60 ruler in depth",d:"off",o:[["off","wył.","off"],["on","wł.","on"]]},
 {k:"s3SmC",n:"Skala S – kolor linii",ne:"S scale – line colour",d:"#5dff8a",c:1,o:[["#5dff8a","zielony","green"],["#ffffff","biały","white"],["#38e8ff","cyjan","cyan"],["#ffd23c","żółty","yellow"],["#ff4d3d","czerwony","red"]]},
 {k:"s3SmHide",n:"Skala S – chowanie linii",ne:"S scale – line hiding",t:"Linia S-metra chowa się za mocniejszymi wstęgami",te:"The S-meter line hides behind stronger signals",d:"on",o:[["on","wł.","on"],["off","wył.","off"]]},
 {k:"s3VfoP",h:1,n:"VFO – położenie w przestrzeni",ne:"VFO – position in space",d:"plane",o:[["plane","cała głębia","whole depth"],["back","w głębi (tył)","deep (back)"],["front","z przodu","in front"]]},
 {k:"s3Lbl",n:"Znaki Clustera",ne:"Cluster calls",d:"on",o:[["off","wył.","off"],["on","wł.","on"]]},
 {k:"s3CxV",n:"Punkt zbiegu – tryb",ne:"Vanishing point – mode",d:"vfo",o:[["vfo","za VFO","follows VFO","stacja na VFO zostaje w tafli VFO","station on VFO stays in the VFO pane"],["fix","stały","fixed","położenie z suwaka %","position from the % slider"]]},
 {k:"s3Drag",n:"Punkt zbiegu myszą",ne:"Vanishing point by mouse",t:"Ctrl + przeciągnij na widmie",te:"Ctrl + drag on the spectrum",d:"on",o:[["off","wył.","off"],["on","wł.","on"]]},
 {k:"s3Graph",n:"Górny wykres w 3D",ne:"Top graph in 3D",d:"on",o:[["on","pokazuj","show"],["off","ukryj","hide"]]},
 {k:"s3VfoF",n:"Częstotliwość nad VFO",ne:"Frequency above VFO",t:"Gdy górny wykres jest ukryty",te:"When the top graph is hidden",d:"on",o:[["on","wł.","on"],["off","wył.","off"]]},
 {k:"s3Fx",n:"Efekt w paśmie RX",ne:"RX passband effect",d:"off",o:[["off","brak","none"],["fire","ogień","fire"],["ice","lód","ice"],["spark","iskry","sparks"]]}];
const S3D0={};for(const p of [...S3PAR,...S3OPT])S3D0[p.k]=p.d;
function s3Bands(bins,st,thr,hi,out,o){o=o||{};const n=bins.length;out.fill(0);
  const R=o.sm??S3D0.s3Sm,GAP=o.gap??S3D0.s3Gap,E=o.edge??S3D0.s3Edge,TTL=o.ttl??S3D0.s3Ttl,UP=o.up??S3D0.s3Up,DOWN=o.down??S3D0.s3Down,G=o.glue??S3D0.s3Glue,LIFE=Math.max(TTL,G);
  // sklejanie samo trzyma stację w pamięci przez G wierszy (nie trzeba podnosić „Pamięci stacji”) – prośba Tomka 18.12.2026
  const sm=i=>{let a=0,w=0;for(let d=-R;d<=R;d++){const q=R+1-Math.abs(d);a+=bins[Math.max(0,Math.min(n-1,i+d))]*q;w+=q}return a/w},on=i=>i>=0&&i<n&&sm(i)>=thr;
  const seen=new Set();let i=0;
  while(i<n){if(!on(i)){i++;continue}
    let j=i,gap=0;while(j+1<n&&gap<=GAP){if(on(j+1+gap)){j=j+1+gap;gap=0}else gap++}
    const a=Math.max(0,i-E),b=Math.min(n-1,j+E);let m=0;for(let x=i;x<=j;x++)m=Math.max(m,sm(x));
    const tn=Math.max(0,Math.min(1,(m-thr)/Math.max(1,hi-thr)));
    let best=null,bo=0;for(const tr of st.tr){const o=Math.min(b,tr.b)-Math.max(a,tr.a)+1;if(o>bo){bo=o;best=tr}}
    if(best){best.t+=(tn-best.t)*(tn>best.t?UP:DOWN);if(!seen.has(best)){if(G){best.a=Math.min(a,best.a+.25);best.b=Math.max(b,best.b-.25)}else{best.a=a;best.b=b}}else{best.a=Math.min(best.a,a);best.b=Math.max(best.b,b)}best.ttl=LIFE}
    else{best={a,b,t:tn,ttl:LIFE};st.tr.push(best)}
    seen.add(best);const z=Math.round(best.t*254)+1;for(let x=a;x<=b;x++)out[x]=z;i=b+1}
  // opcja „sklejanie” (G>0): stacja = jedna ciągła wstęga – cała jej szerokość (powoli zwężana) na jednej głębokości,
  // także w przerwach mowy/kluczowania do G wierszy (ślad żyje co najmniej G wierszy). Kolor nadal z prawdziwego sygnału.
  if(G)for(const tr of st.tr)if(seen.has(tr)||LIFE-tr.ttl<G){const z=Math.round(tr.t*254)+1;
    for(let x=Math.max(0,Math.ceil(tr.a));x<=Math.min(n-1,tr.b);x++)if(!out[x])out[x]=z}
  st.tr=st.tr.filter(tr=>seen.has(tr)||--tr.ttl>0);
  return out}
// Płaszczyzna VFO na głębokości k: wstęga na częstotliwości VFO (x = xv na osi) leży dokładnie na niej – ten sam rzut.
function s3PlaneX(xv,k,cx,A=1){return s3Proj(xv,0,k,cx,0,A)[0]}
// Punkt zbiegu w poziomie. „za VFO” (zgłoszenie Tomka 18.12.2026, FIX): stały punkt zbiegu rozsuwa bliższe (silniejsze) wstęgi
// od środka, więc przy brzegach widma stacja dostrojona na wykresie stała obok jasnej kreski VFO; gdy punkt zbiegu leży na
// linii VFO, rzut nie przesuwa jej w poziomie – stacja na VFO jest w tafli na każdej głębokości. „stały” = suwak s3Cx (%).
function s3VanX(mode,xv,padL,pw,pct){return mode==="fix"||!Number.isFinite(xv)?padL+(pw-padL)*pct:Math.max(padL,Math.min(pw,xv))}
// głębokość śladu stacji przy binie i (±1 bin) – dla znaku Clustera przy wstędze; -1 = brak stacji
function s3TrackAt(st,i){let t=-1;for(const tr of st.tr)if(i>=tr.a-1&&i<=tr.b+1)t=Math.max(t,tr.t);return t}
function s3Shift(st,k){for(const tr of st.tr){tr.a-=k;tr.b-=k}} // strojenie: ślady jadą z widmem
// s3VfoX: lewa i prawa krawędź szklanej bryły VFO (px osi). „slab” (prośba Tomka 18.12: jak w pierwszej wersji 3D) = gruba tafla
// o grubości kreski w na środku VFO; „rx” = pasmo odbioru [pl,pr]. Zawsze co najmniej minW szerokości.
function s3VfoX(bw,xv,w,pl,pr,minW){if(bw==="slab")return [xv-Math.max(w,minW)/2,xv+Math.max(w,minW)/2];return [pl,Math.max(pl+minW,pr)]}
// s3SpotAt: prostokąty znaków Clustera [{x,y,w,h,s}] (px CSS) → spot pod punktem (x,y) albo null (3.2.0: klik w znak = częstotliwość spotu)
function s3SpotAt(rects,x,y){for(const r of rects)if(x>=r.x&&x<=r.x+r.w&&y>=r.y&&y<=r.y+r.h)return r.s;return null}
// s3Hi: górny koniec skali głębi (najbliżej widza). „auto” = do najsilniejszej stacji w widmie – gdy odezwie się mocna stacja,
// wszystkie inne cofają się w głąb (pływanie). „fix” (prośba Tomka 19.12: „niech będą na stałe”) = stały zakres nad progiem szumu:
// głębokość zależy tylko od siły danej stacji. rng w jednostkach widma radia (jak próg).
function s3Hi(mode,thr,pk,rng){return mode==="auto"?Math.max(thr+15,pk):thr+Math.max(15,rng)}
// s3HoldHi (prośba Tomka 19.12, „AUTO-HOLD”): przez pierwsze ms (10 s – decyzja Tomka 19.12) jak AUTO – zapamiętuje największy zakres
// najsilniejsza stacja − próg, potem go trzyma (wstęgi nie pływają). Od nowa: zmiana pasma / przestrojenie o więcej niż
// szerokość widma, zmiana spanu albo powrót do tej opcji po przerwie (>2 s bez wierszy). h = stan {t0,s,w,r,last}.
function s3HoldHi(h,thr,pk,start,span,now,ms=10000){
  if(h.t0==null||now-h.last>2000||Math.abs(start-h.s)>span||Math.abs(span-h.w)>1){h.t0=now;h.s=start;h.w=span;h.r=15}
  h.last=now;if(now-h.t0<ms)h.r=Math.max(h.r,pk-thr);return thr+h.r}
// s3HoldKeep: nadawanie to nie przerwa – wiersze wtedy nie dochodzą, a miarka AUTO-HOLD ma zostać (inaczej po każdym PTT > 2 s
// pomiar szedłby od nowa i wstęgi zmieniałyby głębokość). Czas nadawania nie liczy się też do 10 s pomiaru.
function s3HoldKeep(h,now){const d=now-h.last;if(h.t0==null||d>2000)return;h.t0+=d;h.last=now}
// s3FmtHz: częstotliwość VFO jak na wyświetlaczu (7074000 → „7.074.000”) – ramka nad VFO przy samym 3D (prośba Tomka 19.12)
function s3FmtHz(hz){hz=Math.round(+hz||0);const m=Math.floor(hz/1e6),k=Math.floor(hz/1e3)%1000,h=hz%1000;return m+"."+String(k).padStart(3,"0")+"."+String(h).padStart(3,"0")}
// s3Mirror: lustrzane odbicie x względem środka wodospadu (padL…pw) – druga linijka skali S-metra po prawej (prośba Tomka 19.12)
function s3Mirror(x,padL,pw){return padL+pw-x}
// s3Bump: znak Clustera (i ramka częstotliwości VFO) nie nachodzą na siebie – gdy miejsce zajęte, znak schodzi o piętro
// niżej (h + 2 px), najwyżej n pięter. rects: już postawione [{x,y,w,h}] (px). Zwraca y.
function s3Bump(rects,x,y,w,h,n){const hit=yy=>rects.some(r=>x<r.x+r.w+2&&x+w+2>r.x&&yy<r.y+r.h+2&&yy+h+2>r.y);
  for(let i=0;i<n&&hit(y);i++)y+=h+2;return y}
if(typeof module!=="undefined")module.exports={s3Hi,s3HoldHi,s3HoldKeep,s3FmtHz,s3Mirror,s3Bump,s3SpotAt,s3VfoX,s3Proj,s3Bands,s3Shift,s3TrackAt,s3PlaneX,s3VanX,S3PAR,S3OPT,S3D0};

if(typeof document!=="undefined")(function(){
Object.assign(T.pl,{s3dTip:"Widmo 3D: mocne wstęgi wychodzą do przodu, słabe zostają w głębi. Klik – strojenie jak w wodospadzie.",
  s3dSetTip:"Regulacje widma 3D",s3dNoGl:"Widmo 3D wymaga WebGL2 – karta graficzna lub przeglądarka go nie udostępnia."});
Object.assign(T.en,{s3dTip:"3D spectrum: strong signals come forward, weak ones stay deep. Click – tune as on the waterfall.",
  s3dSetTip:"3D spectrum adjustments",s3dNoGl:"The 3D spectrum needs WebGL2 – the graphics card or browser does not provide it."});
const DEF3=Object.assign({s3d:false},S3D0);
const FX={off:0,fire:1,ice:2,spark:3};
// wartość regulacji w zakresie z tabeli (brak/błąd → wartość testowa)
const PR={};for(const p of S3PAR)PR[p.k]=p;
function par(k){const p=PR[k],v=+P[k];return Number.isFinite(v)?Math.max(p.min,Math.min(p.max,v)):p.d}
for(const k in DEF3)if(P[k]===undefined)P[k]=DEF3[k];
if(!P.s3LblV2){P.s3Lbl="on";P.s3LblV2=1}
const RING=512, wrap=$("wfWrap");
const cv=document.createElement("canvas"), ov=document.createElement("canvas");
for(const c of [cv,ov]){c.style.cssText="position:absolute;inset:0;width:100%;height:100%;pointer-events:none;display:none";wrap.insertBefore(c,$("wfTime"))}
const gl=cv.getContext("webgl2",{antialias:false,alpha:false,preserveDrawingBuffer:false}), oc=ov.getContext("2d");
let prog=null,U={},tD,tM,tL,tZ,top=0,filled=0,base=0,dirty=true,lastKey="";
let nf=0,sd=0,pk=0; // AUTO 3D: poziom szumu, rozrzut szumu, poziom najsilniejszych wstęg (średnie kroczące)
const rowB=new Uint8Array(N), rowZ=new Uint8Array(N), trk={tr:[]}, meta=new Float32Array(2);
const zH=new Uint8Array(RING*N), mH=new Float32Array(RING*2); // kopia głębokości wstęg i zakresu wierszy (chowanie linii S-metra)
let lastStart=0,lastBw=0;
// skala S-metra (spec3dsm.js): kalibracja poziomu widma w paśmie odbiornika względem S-metra radia


// Efekty w paśmie odbiornika (uFx): 1 ogień – mocniejsze palą się jaśniej, 2 lód, 3 iskry (migotanie zależne od wiersza).
const VS=`#version 300 es
uniform sampler2D uD,uM,uL,uZ;uniform int uN,uRows,uTop,uVis;uniform vec2 uSz;
uniform float uVs,uVsp,uPadL,uCx,uCy,uKmax,uLo,uKc,uRowPx,uPa,uPb,uSeed,uPt,uBri,uFar,uMtn,uA;uniform int uFx;out vec4 vC;
void main(){int i=gl_VertexID%uN,j=gl_VertexID/uN;gl_PointSize=0.;gl_Position=vec4(2.,2.,2.,1.);
 if(j>=uVis)return;int r=(uTop+j)%uRows;vec2 m=texelFetch(uM,ivec2(0,r),0).rg;float v=texelFetch(uD,ivec2(i,r),0).r*255.;
 float z=texelFetch(uZ,ivec2(i,r),0).r;if(m.y<=0.||z<=0.)return;
 float hz=m.x+(float(i)+.5)/float(uN)*m.y,x=uPadL+(hz-uVs)/uVsp*(uSz.x-uPadL),y=(float(j)+.5)*uRowPx;
 float k=(z*255.-1.)/254.*uKmax,lv=clamp((v-uLo)*uKc,0.,255.);
 y-=lv/255.*uMtn;float s=uA/(1.-k);
 vec2 p=vec2(uCx,uCy)+(vec2(x,y)-vec2(uCx,uCy))*s;
 gl_Position=vec4(p.x/uSz.x*2.-1.,1.-p.y/uSz.y*2.,.5-k,1.);
 gl_PointSize=clamp(max(m.y/float(uN)/uVsp*(uSz.x-uPadL),uRowPx)*s*uPt*(uKmax>0.?1.-uFar*.6*(1.-k/uKmax):1.),1.,64.);
 vC=texelFetch(uL,ivec2(int(lv),0),0);
 if(uFx>0&&hz>=uPa&&hz<=uPb){float L=dot(vC.rgb,vec3(.3,.5,.2)),h=fract(sin(float(i)*12.9898+(float(r)+uSeed)*78.233)*43758.5453);
  if(uFx==1)vC.rgb=mix(vec3(.85,.12,0.),vec3(1.,.9,.35),L)*(1.+.6*h*L);
  else if(uFx==2)vC.rgb=mix(vec3(.2,.5,.95),vec3(.88,.98,1.),L)*(1.+.2*h);
  else vC.rgb=h>.93-L*.15?vec3(1.):vC.rgb*1.25;}
 vC.rgb*=uBri;}`;
const FS=`#version 300 es
precision mediump float;in vec4 vC;out vec4 o;void main(){o=vC;}`;
function sh(t,s){const x=gl.createShader(t);gl.shaderSource(x,s);gl.compileShader(x);if(!gl.getShaderParameter(x,gl.COMPILE_STATUS))throw new Error(gl.getShaderInfoLog(x));return x}
function tex(fmt,ifmt,type,w,h){const t=gl.createTexture();gl.bindTexture(gl.TEXTURE_2D,t);
  for(const [p,v] of [[gl.TEXTURE_MIN_FILTER,gl.NEAREST],[gl.TEXTURE_MAG_FILTER,gl.NEAREST],[gl.TEXTURE_WRAP_S,gl.CLAMP_TO_EDGE],[gl.TEXTURE_WRAP_T,gl.CLAMP_TO_EDGE]])gl.texParameteri(gl.TEXTURE_2D,p,v);
  gl.texImage2D(gl.TEXTURE_2D,0,ifmt,w,h,0,fmt,type,null);return t}
function init(){if(prog)return true;if(!gl)return false;
  try{prog=gl.createProgram();gl.attachShader(prog,sh(gl.VERTEX_SHADER,VS));gl.attachShader(prog,sh(gl.FRAGMENT_SHADER,FS));gl.linkProgram(prog);
    if(!gl.getProgramParameter(prog,gl.LINK_STATUS))throw new Error(gl.getProgramInfoLog(prog))}catch(e){console.error("spec3d",e);prog=null;return false}
  gl.pixelStorei(gl.UNPACK_ALIGNMENT,1);
  tD=tex(gl.RED,gl.R8,gl.UNSIGNED_BYTE,N,RING);tM=tex(gl.RG,gl.RG32F,gl.FLOAT,1,RING);tL=tex(gl.RGBA,gl.RGBA8,gl.UNSIGNED_BYTE,256,1);tZ=tex(gl.RED,gl.R8,gl.UNSIGNED_BYTE,N,RING);
  for(const n of ["uD","uM","uL","uZ","uN","uRows","uTop","uVis","uSz","uVs","uVsp","uPadL","uCx","uCy","uKmax","uLo","uKc","uRowPx","uPa","uPb","uSeed","uFx","uPt","uBri","uFar","uMtn","uA"])U[n]=gl.getUniformLocation(prog,n);
  clear();return true}
function clear(){filled=0;base=0;dirty=true;mH.fill(0);if(!tM)return;gl.bindTexture(gl.TEXTURE_2D,tM);gl.texSubImage2D(gl.TEXTURE_2D,0,0,0,1,RING,gl.RG,gl.FLOAT,new Float32Array(RING*2))}
const active=()=>!!P.s3d&&!!prog&&!(typeof isSweep==="function"&&isSweep());
// wiersz z wfPush (app.js) – te same surowe biny co wodospad
function push(f,bins){if(!active())return;
  if(!filled||Math.abs(f.start-base)>5e6){clear();base=f.start;trk.tr=[]}
  else if(f.start!==lastStart)s3Shift(trk,Math.round((f.start-lastStart)/((f.end-f.start)/N)));
  lastStart=f.start;lastBw=(f.end-f.start)/N;autoLv(bins);const [thr,hi]=s3Levels(f);s3Bands(bins,trk,thr,hi,rowZ,{sm:par("s3Sm"),gap:par("s3Gap"),edge:par("s3Edge"),ttl:par("s3Ttl"),up:par("s3Up"),down:par("s3Down"),glue:par("s3Glue")});
  smSample(f);
  top=(top-1+RING)%RING;rowB.set(bins);meta[0]=f.start-base;meta[1]=f.end-f.start;
  gl.bindTexture(gl.TEXTURE_2D,tD);gl.texSubImage2D(gl.TEXTURE_2D,0,0,top,N,1,gl.RED,gl.UNSIGNED_BYTE,rowB);
  gl.bindTexture(gl.TEXTURE_2D,tM);gl.texSubImage2D(gl.TEXTURE_2D,0,0,top,1,1,gl.RG,gl.FLOAT,meta);
  gl.bindTexture(gl.TEXTURE_2D,tZ);gl.texSubImage2D(gl.TEXTURE_2D,0,0,top,N,1,gl.RED,gl.UNSIGNED_BYTE,rowZ);
  zH.set(rowZ,top*N);mH[2*top]=meta[0];mH[2*top+1]=meta[1];
  filled=Math.min(RING,filled+1);dirty=true}
// odczyt S-metra (z ramki widma albo ze statusu) do linii na skali S; bez nadawania
let smNow=null; // ostatni odczyt S-metra radia {raw 0…255, t}
function smSample(f){const rg=typeof status!=="undefined"&&status&&status.rig||{};if(rg.tx>0||rg.radioTx)return;
  const raw=f.sm>0?f.sm:+rg.sm||0;if(raw>0)smNow={raw,t:Date.now()}}
// AUTO 3D (zawsze włączone, niezależne od „Poziomy” wykresu): próg tuż nad szumem, zakres do najsilniejszych wstęg
function autoLv(bins){const s=Array.from(bins).sort((a,b)=>a-b),p50=s[N>>1],p75=s[(N*3)>>2],mx=s[N-3],a=nf?0.92:0;
  nf=nf*a+p50*(1-a);sd=sd*a+Math.max(1,p75-p50)*(1-a);pk=pk*a+mx*(1-a)}
const hold={}; // stan AUTO-HOLD
function s3Levels(f){const thr=nf+par("s3Sig")*sd+4+(par("s3Thr")-10),m=P.s3Scale||S3D0.s3Scale;
  return [thr,m==="hold"?s3HoldHi(hold,thr,pk,f.start,f.end-f.start,Date.now()):s3Hi(m,thr,pk,par("s3Rng"))]}
function lut(){if(!tL)return;const a=new Uint8Array(LUT.buffer.slice(0));gl.bindTexture(gl.TEXTURE_2D,tL);gl.texSubImage2D(gl.TEXTURE_2D,0,0,0,256,1,gl.RGBA,gl.UNSIGNED_BYTE,a)}
function geo(){const dpr=devicePixelRatio||1,W=wrap.clientWidth,H=wrap.clientHeight,pw=Math.round(W*dpr),ph=Math.round(H*dpr),padL=SPEC_PADL*dpr;
  // opcja „kołysanie”: punkt zbiegu powoli krąży (okres 8 s) – ruch daje oku najsilniejsze wrażenie głębi (paralaksa); 0 = wył.
  return {dpr,pw,ph,padL,cx:s3VanX(P.s3CxV||S3D0.s3CxV,hzToX(view.cv,view.cs,view.span,padL,pw),padL,pw,par("s3Cx")/100),cy:ph*par("s3Cy")/100,rowPx:par("s3Row")*(+P.wf||1)*dpr,kmax:par("s3Depth")/100*par("s3Persp"),get A(){return P.s3Anch==="front"?1-this.kmax:1}}}
function draw(){
  const g=geo(),[lo,hi]=wfLevels();
  const key=[top,filled,view.cs|0,view.span|0,g.pw,g.ph,P.wf,S3PAR.map(p=>P[p.k]).join(),P.palette,P.lookBg,view.cv|0,curMode,P.s3VfoC,P.s3VfoC2,P.s3VfoBw,P.s3VfoR,passband(curMode).join(),P.s3Fx,P.s3VfoP,P.s3CxV,P.s3Anch,P.s3SmS,P.s3Lbl,P.s3Lbl==="on"?spots.length+"/"+spotNow:"",P.s3Graph,P.s3VfoF,P.s3SmS==="on"?P.s3SmHide+P.s3SmC+(smNow?smNow.raw:"")+"/"+Math.floor(Date.now()/250):"",lo|0,hi|0,hover&&hover.el===wf?hover.x:"",g.cx|0].join("|");
  if(key===lastKey&&!dirty)return;lastKey=key;dirty=false;
  for(const c of [cv,ov])if(c.width!==g.pw||c.height!==g.ph){c.width=g.pw;c.height=g.ph}
  const vis=Math.min(filled,Math.ceil(g.ph/g.rowPx)+1);
  gl.viewport(0,0,g.pw,g.ph);const b=LUTc[0]||[0,0,0];gl.clearColor(b[0]/255,b[1]/255,b[2]/255,1);gl.clear(gl.COLOR_BUFFER_BIT|gl.DEPTH_BUFFER_BIT);
  oc.setTransform(1,0,0,1,0,0);oc.clearRect(0,0,g.pw,g.ph);
  if(!F||!vis)return;
  gl.enable(gl.DEPTH_TEST);gl.depthFunc(gl.LEQUAL);gl.useProgram(prog);
  [[tD,"uD"],[tM,"uM"],[tL,"uL"],[tZ,"uZ"]].forEach(([t,n],i)=>{gl.activeTexture(gl.TEXTURE0+i);gl.bindTexture(gl.TEXTURE_2D,t);gl.uniform1i(U[n],i)});
  gl.uniform1i(U.uN,N);gl.uniform1i(U.uRows,RING);gl.uniform1i(U.uTop,top);gl.uniform1i(U.uVis,vis);gl.uniform2f(U.uSz,g.pw,g.ph);
  gl.uniform1f(U.uVs,view.cs-base);gl.uniform1f(U.uVsp,view.span);gl.uniform1f(U.uPadL,g.padL);gl.uniform1f(U.uCx,g.cx);gl.uniform1f(U.uCy,g.cy);
  gl.uniform1f(U.uKmax,g.kmax);gl.uniform1f(U.uA,g.A);gl.uniform1f(U.uLo,lo);gl.uniform1f(U.uKc,255/Math.max(5,hi-lo));
  gl.uniform1f(U.uRowPx,g.rowPx);const pb=passband(curMode);gl.uniform1f(U.uPa,view.cv-base+pb[0]);gl.uniform1f(U.uPb,view.cv-base+pb[1]);
  gl.uniform1f(U.uSeed,filled);gl.uniform1f(U.uPt,par("s3Pt"));gl.uniform1f(U.uBri,par("s3Bri"));gl.uniform1i(U.uFx,FX[P.s3Fx]||0); // efekt dla wstęg w paśmie odbiornika (przechodzą przez VFO)
  // opcje testowe: mniejsze punkty w oddali, „góry” (siła = wysokość), cień wstęgi na płaszczyźnie odniesienia (osobne przejście, za wstęgami)
  gl.uniform1f(U.uFar,par("s3Far")/100);gl.uniform1f(U.uMtn,par("s3Mtn")*g.dpr);
  gl.drawArrays(gl.POINTS,0,N*vis);
  // opcja „siatka głębi”: linie częstotliwości na płaszczyźnie odniesienia (tył) i na pełnej głębi (przód) + co s3GridR wierszy
  // poprzeczki – oko widzi dwie warstwy i porównuje z nimi wstęgi. 0 = wył. (decyzja Tomka: tylko jako opcja w fazie testów)
  // linie poziome co s3GridR wierszy, linie pionowe osłabiane/wyłączane przez s3GridV (prośba Tomka 18.12.2026: siatka z linii poziomych)
  // gęstość (prośba Tomka 18.12.2026): s3GridZ warstw w głąb (1 = tył + przód, jak dotąd), s3GridX podział linii częstotliwości;
  // przy 2+ warstwach dochodzą krawędzie w głąb na przecięciach – powstają „sześciany”
  const ga=par("s3Grid")/100,gv=ga*par("s3GridV")/100,gr=Math.max(5,par("s3GridR")|0),nz=Math.max(1,par("s3GridZ")|0);
  if(ga>0){const stp=niceStep(view.span)/Math.max(1,par("s3GridX")|0),y1g=vis*g.rowPx,P3=(x,y,k)=>s3Proj(x,y,k,g.cx,g.cy,g.A);oc.lineWidth=g.dpr;
    const ln=(p,q,al)=>{oc.strokeStyle=`rgba(140,170,200,${al})`;oc.beginPath();oc.moveTo(p[0],p[1]);oc.lineTo(q[0],q[1]);oc.stroke()};
    const xs=[];if(gv>0)for(let hz=Math.ceil(view.cs/stp)*stp;hz<=view.cs+view.span;hz+=stp)xs.push(hzToX(hz,view.cs,view.span,g.padL,g.pw));
    const ys=[];for(let r=gr;r<vis;r+=gr)ys.push(r*g.rowPx);
    for(let i=0;i<=nz;i++){const k=g.kmax*i/nz,f=i/nz;
      for(const x of xs)ln(P3(x,0,k),P3(x,y1g,k),gv*(.35+.25*f));
      for(const y of ys)ln(P3(g.padL,y,k),P3(g.pw,y,k),ga*(.3+.2*f))}
    if(nz>1)for(const x of xs)for(const y of [0,...ys])ln(P3(x,y,0),P3(x,y,g.kmax),gv*.25)}
  if(P.s3SmS==="on")smScale(g,vis);
  // VFO: płaszczyzna od płaszczyzny odniesienia do pełnej głębi (na środku widać tylko kreskę); kolor, grubość, przezroczystość
  const xv=hzToX(view.cv,view.cs,view.span,g.padL,g.pw),y1=vis*g.rowPx,[xf,yf]=s3Proj(xv,y1,g.kmax,g.cx,g.cy,g.A),[x0,y0]=s3Proj(xv,0,0,g.cx,g.cy,g.A),[xb,yb]=s3Proj(xv,y1,0,g.cx,g.cy,g.A),[xt,yt]=s3Proj(xv,0,g.kmax,g.cx,g.cy,g.A);
  const c=/^#[0-9a-f]{6}$/i.test(P.s3VfoC)?parseInt(P.s3VfoC.slice(1),16):0xff4d3d,a=par("s3VfoA")/100,w=par("s3VfoW")*g.dpr;
  const col=al=>`rgba(${c>>16&255},${c>>8&255},${c&255},${Math.min(1,al)})`;
  // położenie (opcja): cała głębia = płaszczyzna (jak dotąd), w głębi = kreska na płaszczyźnie odniesienia, z przodu = kreska na pełnej głębi
  const vp=P.s3VfoP||"plane";
  // tył: (x0,y0)–(xb,yb) na płaszczyźnie odniesienia, przód: (xt,yt)–(xf,yf) na pełnej głębi (przy kotwicy „tył” tył = oś ekranu)
  const ln=(ax,ay,bx,by)=>{oc.beginPath();oc.moveTo(ax,ay);oc.lineTo(bx,by);oc.stroke()};
  if(P.s3VfoBw==="rx"||P.s3VfoBw==="slab"){const pb=passband(curMode);
    glass(g,y1,col,a,...s3VfoX(P.s3VfoBw,xv,w,hzToX(view.cv+pb[0],view.cs,view.span,g.padL,g.pw),hzToX(view.cv+pb[1],view.cs,view.span,g.padL,g.pw),g.dpr));if(P.s3Lbl==="on")labels(g)}else{
  if(vp==="plane"){oc.fillStyle=col(a*.45);oc.beginPath();oc.moveTo(x0,y0);oc.lineTo(xb,yb);oc.lineTo(xf,yf);oc.lineTo(xt,yt);oc.closePath();oc.fill()}
  if(vp!=="front"){oc.lineWidth=w;oc.strokeStyle=col(a+.35);ln(x0,y0,xb,yb)}
  if(vp!=="back"){oc.lineWidth=vp==="front"?w:Math.max(g.dpr,w/2);oc.strokeStyle=col(vp==="front"?a+.35:a*.8);ln(xt,yt,xf,yf)}
  if(P.s3Lbl==="on")labels(g)}
  if(vfoFreqOn())vfoFreq(g);
  if(hover&&hover.el===wf){oc.strokeStyle="rgba(255,255,255,.35)";oc.beginPath();oc.moveTo(hover.x*g.dpr,0);oc.lineTo(hover.x*g.dpr,g.ph);oc.stroke()}
}
// opcja: tafla VFO jak szkło – bryła przez całą głębię, szerokość pasma odbioru (filtr, np. 3,2 kHz) albo grubość kreski (s3VfoX),
// ściany z lekkim wypełnieniem, krawędzie cienką linią („delikatna”) albo bez ramki
function glass(g,y1,col,a,xl,xr){
  const P3=(x,y,k)=>s3Proj(x,y,k,g.cx,g.cy,g.A),K=g.kmax,c=[[xl,0,0],[xr,0,0],[xr,y1,0],[xl,y1,0],[xl,0,K],[xr,0,K],[xr,y1,K],[xl,y1,K]].map(q=>P3(...q));
  const face=(ix,al)=>{oc.fillStyle=col(al);oc.beginPath();oc.moveTo(c[ix[0]][0],c[ix[0]][1]);for(const i of ix.slice(1))oc.lineTo(c[i][0],c[i][1]);oc.closePath();oc.fill()};
  face([0,3,7,4],a*.3);face([1,2,6,5],a*.3);face([0,1,5,4],a*.18);face([3,2,6,7],a*.18);face([4,5,6,7],a*.15);
  // dalsza krawędź (tył, płaszczyzna odniesienia) własnym kolorem – prośba Tomka 18.12.2026: od razu widać głębię bryły
  // i to, po której stronie VFO leży pasmo odbioru (LSB w lewo, USB w prawo – z passband())
  const fc=/^#[0-9a-f]{6}$/i.test(P.s3VfoC2)?P.s3VfoC2:S3D0.s3VfoC2;oc.lineWidth=1.5*g.dpr;oc.strokeStyle=fc;oc.globalAlpha=Math.min(1,a+.35);
  for(const [i,j] of [[0,1],[1,2],[2,3],[3,0]]){oc.beginPath();oc.moveTo(c[i][0],c[i][1]);oc.lineTo(c[j][0],c[j][1]);oc.stroke()}oc.globalAlpha=1;
  if(P.s3VfoR==="none")return;
  oc.lineWidth=g.dpr;oc.strokeStyle=col(a*.6+.1);
  for(const [i,j] of [[4,5],[5,6],[6,7],[7,4],[0,4],[1,5],[2,6],[3,7]]){oc.beginPath();oc.moveTo(c[i][0],c[i][1]);oc.lineTo(c[j][0],c[j][1]);oc.stroke()}}
// opcja: skala S-metra – linijka leżąca w głąb (20% szerokości, 60% wysokości) i jej lustrzane odbicie po prawej.
// 19.12 (decyzja Tomka): skala STAŁA S1…S9+60 (s3SmDepth, nie zależy od poziomów widma – wcześniej skakała i było widać
// jeden znak), a linia w kolorze z okna ⚙ 3D (s3SmC) pokazuje wskazanie S-metra programu (szybko w górę, powoli w dół).
let smDisp=null,smT=0;
function smScale(g,vis){const xb=g.padL+(g.pw-g.padL)*.2,yb=Math.min(vis*g.rowPx,g.ph)*.6,P3=k=>s3Proj(xb,yb,k,g.cx,g.cy,g.A);
  const xr=s3Mirror(xb,g.padL,g.pw),R3=k=>s3Proj(xr,yb,k,g.cx,g.cy,g.A);
  oc.font=`bold ${11*g.dpr}px Consolas,'DejaVu Sans Mono',monospace`;oc.lineWidth=g.dpr;
  oc.strokeStyle="rgba(200,210,220,.35)";for(const Q of [P3,R3]){const a=Q(0),b=Q(g.kmax);oc.beginPath();oc.moveTo(a[0],a[1]);oc.lineTo(b[0],b[1]);oc.stroke()}
  for(const [t,dbm] of S3SM_MARKS){const k=s3SmDepth(dbm)*g.kmax;
    const p=P3(k),q=R3(k),w=6*g.dpr*p[2],wq=6*g.dpr*q[2],red=dbm>-73,tw=oc.measureText(t).width,col=red?"255,107,90":"216,228,238";
    oc.strokeStyle=oc.fillStyle=`rgb(${col})`;
    oc.beginPath();oc.moveTo(p[0]-w,p[1]);oc.lineTo(p[0]+w,p[1]);oc.moveTo(q[0]-wq,q[1]);oc.lineTo(q[0]+wq,q[1]);oc.stroke();
    oc.fillText(t,p[0]+w+3*g.dpr,p[1]+4*g.dpr);oc.fillText(t,q[0]-wq-3*g.dpr-tw,q[1]+4*g.dpr);
    const l0=p[0]+w+6*g.dpr+tw,l1=q[0]-wq-6*g.dpr-tw;
    if(l1>l0){oc.strokeStyle=`rgba(${col},.3)`;oc.setLineDash([4*g.dpr,4*g.dpr]);oc.beginPath();oc.moveTo(l0,p[1]);oc.lineTo(l1,q[1]);oc.stroke();oc.setLineDash([])}}
  smNowMark(g,P3,R3,xb,xr,yb)}
// głębokość wstęgi w miejscu (x, y) płaszczyzny odniesienia – ten sam podział na wiersze i biny co shader; −1 = brak wstęgi
function zAt(g,x,y){const j=Math.round(y/g.rowPx-.5);if(j<0||j>=filled)return -1;const r=(top+j)%RING,ms=mH[2*r],msp=mH[2*r+1];if(msp<=0)return -1;
  const hz=view.cs-base+(x-g.padL)/(g.pw-g.padL)*view.span,i=Math.floor((hz-ms)/msp*N);if(i<0||i>=N)return -1;
  const z=zH[r*N+i];return z?(z-1)/254*g.kmax:-1}
// linia wskazania S-metra programu na obu linijkach; odczyt starszy niż 2 s (np. nadawanie) – bez linii
function smNowMark(g,P3,R3,xb,xr,yb){const now=Date.now(),dt=smT?Math.min(1,(now-smT)/1000):1;smT=now;
  if(!smNow||now-smNow.t>2000){smDisp=null;return}smDisp=s3SmBall(smDisp,smNow.raw,dt,40);
  const k=s3SmDepth(s3SmDbm(smDisp))*g.kmax,p=P3(k),q=R3(k),s=7*g.dpr,txt=s3SmText(Math.round(smDisp));
  const c=/^#[0-9a-f]{6}$/i.test(P.s3SmC)?P.s3SmC:S3D0.s3SmC;oc.fillStyle=oc.strokeStyle=c;oc.lineWidth=2*g.dpr;
  oc.beginPath();
  if(P.s3SmHide==="off")oc.moveTo(p[0],p[1]),oc.lineTo(q[0],q[1]);
  else for(const [a,b] of s3SmVis(Math.min(xb,xr),Math.max(xb,xr),g.dpr,x=>s3SmOcc(x,yb,k,g.kmax,g.cx,g.cy,g.A,(u,v)=>zAt(g,u,v)),k)){const u=s3Proj(a,yb,k,g.cx,g.cy,g.A),v=s3Proj(b,yb,k,g.cx,g.cy,g.A);oc.moveTo(u[0],u[1]);oc.lineTo(v[0],v[1])}
  oc.stroke();
  for(const [x,y,d] of [[p[0],p[1],-1],[q[0],q[1],1]]){oc.beginPath();oc.moveTo(x,y);oc.lineTo(x+d*s*1.6,y-s);oc.lineTo(x+d*s*1.6,y+s);oc.closePath();oc.fill()}
  oc.font=`bold ${13*g.dpr}px Consolas,'DejaVu Sans Mono',monospace`;const tw=oc.measureText(txt).width;
  oc.fillStyle="rgba(10,12,16,.85)";oc.fillRect(p[0]-s*1.6-tw-10*g.dpr,p[1]-9*g.dpr,tw+8*g.dpr,18*g.dpr);
  oc.fillStyle=c;oc.fillText(txt,p[0]-s*1.6-tw-6*g.dpr,p[1]+5*g.dpr)}
// opcja: znaki Clustera unoszą się przy wstędze, na jej głębokości (ślad stacji przy częstotliwości spotu)
let lblRects=[]; // gdzie narysowano znaki Clustera (px CSS), do kliknięcia
// 19.12 (prośba Tomka): znak przyklejony do swojej wstęgi; gdy wstęgi nie widać – na samej górze wodospadu (pod ramką
// częstotliwości VFO, piętra bez nachodzenia). Klik w znak = częstotliwość i emisja korespondenta (spotClick w app.js).
function labels(g){lblRects=[];if(!spots.length||!lastBw)return;oc.font=`bold ${11*g.dpr}px Consolas,'DejaVu Sans Mono',monospace`;
  const h=14*g.dpr,y0=3*g.dpr,fr=vfoFreqOn()?vfoFreqRect(g):null,put=fr?[fr]:[];
  for(const sp of spots){if(sp.f<view.cs||sp.f>view.cs+view.span||!spotOK(sp))continue;
    const t=s3TrackAt(trk,Math.round((sp.f-lastStart)/lastBw)),x=hzToX(sp.f,view.cs,view.span,g.padL,g.pw),tw=oc.measureText(sp.c).width+8*g.dpr;
    let px=x,py=y0;if(t>=0)[px,py]=s3Proj(x,6*g.rowPx+8*g.dpr,t*g.kmax,g.cx,g.cy,g.A);
    py=s3Bump(put,px-tw/2,py,tw,h,4);put.push({x:px-tw/2,y:py,w:tw,h});
    const col=window.FONIA?spotCol(sp,FONIA.watch()):"#ffd27a";oc.fillStyle="rgba(20,16,10,.8)";oc.strokeStyle=col;oc.lineWidth=g.dpr;oc.beginPath();oc.rect(px-tw/2,py,tw,h);oc.fill();oc.stroke();lblRects.push({x:(px-tw/2)/g.dpr,y:py/g.dpr,w:tw/g.dpr,h:h/g.dpr,s:sp});
    oc.fillStyle=col;oc.fillText(sp.c,px-tw/2+4*g.dpr,py+11*g.dpr)}}
// ramka z częstotliwością na górze VFO – tylko przy samym 3D (górny wykres ukryty), opcja s3VfoF w „Regulacjach 3D”
function vfoFreqOn(){return P.s3Graph==="off"&&P.s3VfoF!=="off"}
// położenie ramki (px płótna) albo null, gdy VFO poza widokiem
function vfoFreqRect(g){const xv=hzToX(view.cv,view.cs,view.span,g.padL,g.pw);if(!(xv>=g.padL&&xv<=g.pw))return null;
  oc.font=`bold ${12*g.dpr}px Consolas,'DejaVu Sans Mono',monospace`;const tw=oc.measureText(s3FmtHz(view.cv)).width+12*g.dpr;
  return {x:Math.max(g.padL,Math.min(g.pw-tw,xv-tw/2)),y:2*g.dpr,w:tw,h:17*g.dpr}}
function vfoFreq(g){const r=vfoFreqRect(g);if(!r)return;const t=s3FmtHz(view.cv);oc.font=`bold ${12*g.dpr}px Consolas,'DejaVu Sans Mono',monospace`;
  const c=/^#[0-9a-f]{6}$/i.test(P.s3VfoC)?P.s3VfoC:S3D0.s3VfoC,{x,y,w:tw,h}=r;
  oc.fillStyle="rgba(12,10,8,.85)";oc.strokeStyle=c;oc.lineWidth=g.dpr;oc.beginPath();oc.rect(x,y,tw,h);oc.fill();oc.stroke();
  oc.fillStyle=c;oc.fillText(t,x+6*g.dpr,y+12.5*g.dpr)}
// opcja: Ctrl + przeciągnięcie myszą przesuwa punkt zbiegu (bez strojenia)
let drag=false;
const dragPos=e=>{const r=wrap.getBoundingClientRect(),padL=SPEC_PADL;
  P.s3Cx=Math.round(Math.max(0,Math.min(100,(e.clientX-r.left-padL)/Math.max(1,r.width-padL)*100)));P.s3Cy=Math.round(Math.max(-100,Math.min(100,(e.clientY-r.top)/Math.max(1,r.height)*100)));
  window.S3UI&&S3UI.fill&&S3UI.fill()};
wrap.addEventListener("pointerdown",e=>{if(!(active()&&(P.s3Drag||S3D0.s3Drag)==="on"&&e.ctrlKey))return;drag=true;dragPos(e);wrap.setPointerCapture(e.pointerId);e.preventDefault();e.stopPropagation()},true);
wrap.addEventListener("pointermove",e=>{if(drag){dragPos(e);e.stopPropagation()}},true);
wrap.addEventListener("pointerup",e=>{if(drag){drag=false;save();e.stopPropagation()}},true);
wrap.addEventListener("click",e=>{if(active()&&(P.s3Drag||S3D0.s3Drag)==="on"&&e.ctrlKey){e.preventDefault();e.stopPropagation()}},true);
// ---- przełącznik i suwaki ----
const btn=$("s3dBtn"),set=$("s3dSetBtn");
let was=false;
function apply(){const ok=!!gl&&!(typeof isSweep==="function"&&isSweep());btn.style.display=ok?"":"none";
  const on=active();btn.classList.toggle("on",!!P.s3d);set.style.display=on?"":"none";if(!on&&window.S3UI)S3UI.close();cv.style.display=ov.style.display=on?"block":"none";
  document.body.classList.toggle("s3ng",on&&P.s3Graph==="off"); // 3.2.0: samo 3D bez górnego wykresu
  if(on&&!was){lut();dirty=true}else if(!on&&was)wfDirtyAll=true;was=on}
btn.onclick=()=>{if(!P.s3d&&!init()){showToast(lx("s3dNoGl"),true);return}
  P.s3d=!P.s3d;if(P.s3d){P.s3Fr2d=P.specFr;P.specFr=P.s3Fr;clear()}else{P.s3Fr=P.specFr;if(P.s3Fr2d)P.specFr=P.s3Fr2d}
  if(typeof applyLayout==="function")applyLayout();save();apply()};
set.onclick=()=>window.S3UI&&S3UI.toggle();
if(P.s3d&&!init())P.s3d=false;
const os=window.onStatus;window.onStatus=m=>{os&&os(m);apply()};
apply();applyLang();
window.S3D={on:active,apply,spotAt:(x,y)=>active()&&P.s3Lbl==="on"?s3SpotAt(lblRects,x,y):null,push,draw,lut:()=>{if(active())lut()},clearTracks:()=>{trk.tr=[]},txKeep:()=>s3HoldKeep(hold,Date.now())};
})();
