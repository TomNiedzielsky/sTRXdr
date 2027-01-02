// SPDX-License-Identifier: GPL-3.0-only
// node testdata/modwin_test.js – 3.1.0: odczepiane moduły (web/modwin.js): położenie na ekranie i magnes.
const {modScreenRect,modOver,modSnapStep,MOD_SNAP_MS,MOD_TABS}=require("../web/modwin.js");let fails=0;
const ok=(c,m)=>{if(!c){console.log("FAIL",m);fails++}};
// okno Chrome na drugim monitorze (x=1920), pasek tytułu 31 px, ramka 0; element 100 px od lewej i 80 px od góry treści
const w={screenX:1920,screenY:0,outerWidth:1440,outerHeight:951,innerWidth:1440,innerHeight:920};
let r=modScreenRect({left:100,top:80,width:800,height:600},w);
ok(r.x===2020&&r.y===111&&r.w===800&&r.h===600,"prostokąt na ekranie "+JSON.stringify(r));
r=modScreenRect({left:100,top:80,width:800,height:600},w,1.25);ok(r.x===2045&&r.w===1000,"zoom 125% "+JSON.stringify(r));
// nad miejscem: ≥ 60% mniejszego prostokąta
const T={x:0,y:100,w:1100,h:800};
ok(modOver({x:100,y:150,w:900,h:700},T),"okno w środku miejsca");
ok(!modOver({x:1920,y:0,w:1440,h:950},T),"okno na drugim monitorze");
ok(!modOver({x:800,y:100,w:900,h:700},T),"zachodzi tylko trochę");
ok(modOver({x:-200,y:0,w:1920,h:1080},T),"duże okno zakrywa całe miejsce");
// magnes: podświetlenie od razu, przypięcie po 0,6 s bez ruchu
let st={at:0,key:""};const P={x:100,y:150,w:900,h:700,moved:true,fs:false};
ok(modSnapStep(st,P,T,1000)==="hot","podświetlenie");
ok(modSnapStep(st,P,T,1000+MOD_SNAP_MS-50)==="hot","jeszcze nie przypina");
ok(modSnapStep(st,{...P,x:120},T,1000+MOD_SNAP_MS)==="hot","ruch zeruje odliczanie");
ok(modSnapStep(st,{...P,x:120},T,1000+2*MOD_SNAP_MS+10)==="dock","przypięcie po zatrzymaniu");
// bez przypinania: nieruszone od otwarcia, pełny ekran, poza miejscem
st={at:0,key:""};ok(modSnapStep(st,{...P,moved:false},T,0)==="","świeżo otwarte – nie przypina");
ok(modSnapStep(st,{...P,moved:false},T,5000)==="","świeżo otwarte – nadal nie");
ok(modSnapStep(st,{...P,fs:true},T,9000)==="","pełny ekran – nie przypina");
ok(modSnapStep(st,{...P,x:1920},T,9000)===""&&st.at===0,"poza miejscem – nic");
ok(modSnapStep(st,null,T,9000)==="","brak danych z okna modułu");
// etap 2: zakładki z nadawaniem (TX) i moduły emisji (jeden naraz) zostają w głównym oknie
for(const t of ["tx","cw","ft8","ft4","psk31","rtty","sstv","fm","wx","winlink"])ok(!MOD_TABS.includes(t),"nie do odczepienia: "+t);
ok(MOD_TABS.includes("audio")&&MOD_TABS.includes("dx")&&MOD_TABS.includes("pskr"),"AUDIO, DX i PSKR do odczepienia");
// etap 2b: tablica zakładek – klik dodaje kolumnę na końcu, drugi klik ją zabiera
const {boardNext}=require("../web/modboard.js");let L=boardNext([],"dx");L=boardNext(L,"audio");ok(L.join()==="audio,dx","dodaj – AUDIO zawsze pierwsza (3.2.0) "+L);L=boardNext(L,"log");ok(L.join()==="audio,dx,log","dalej w kolejności kliknięć "+L);L=boardNext(L,"log");
L=boardNext(L,"dx");ok(L.join()==="audio","zabierz "+L);
// 3.1.0 (decyzja Tomka 18.12): zakładki SWEEP nie ma w prawym panelu ani wśród modułów; zapisana „sweep” → DX
{const fs=require("fs"),html=fs.readFileSync(__dirname+"/../web/index.html","utf8"),pj=fs.readFileSync(__dirname+"/../web/panel.js","utf8");
 ok(!MOD_TABS.includes("sweep"),"SWEEP wśród modułów");ok(!/data-v="sweep"/.test(html)&&!/pane-sweep/.test(html),"zakładka SWEEP w index.html");
 ok(/if\(P\.side==="sweep"\)P\.side="dx";\ntabs\("sideTabs"/.test(pj),"brak przejścia zapisanej zakładki sweep → dx przed tabs()")}
// prośba Tomka 18.12: tablica – wszystkie zakładki (z TX i EMISJAMI), bez SWEEP; EMISJE = panel bieżącego modułu
{const {BOARD_TABS,boardPane}=require("../web/modboard.js");
 ok(BOARD_TABS.join()==="audio,dx,pskr,tx,em,qmb,log","zakładki tablicy (3.2.0: AUDIO pierwsza, PSK Reporter) "+BOARD_TABS);
 ok(require("../web/modboard.js").BOARD_EMS.includes("ft4"),"FT4 w emisjach tablicy");
 ok(boardPane("em","ft8")==="ft8"&&boardPane("em",undefined)==="cw"&&boardPane("em","dx")==="cw"&&boardPane("tx","ft8")==="tx","panel EMISJI");
 const fs=require("fs"),w=__dirname+"/../web/";for(const [f,re] of [["rtty.js",/paneVis\("rtty"\)/],["v1.js",/paneVis\("cw"\)/],["v1.js",/paneVis\("tx"\)/],["winlink.js",/paneVis\("winlink"\)/]])
  ok(re.test(fs.readFileSync(w+f,"utf8")),"odświeżanie panelu na tablicy: "+f+" "+re)}
// zgłoszenie Tomka 18.12: okno modułu otwiera się na cały ekran – ma mieć rozmiar elementu z programu
{const {modFixSize,modSavedOk}=require("../web/modwin.js"),av={w:1920,h:1040};
 const r=modFixSize({w:420,h:740},{ow:1920,oh:1040,iw:1920,ih:1009},av);ok(r&&r.w===420&&r.h===771,"zmaksymalizowane → rozmiar z programu "+JSON.stringify(r));
 ok(modFixSize({w:420,h:740},{ow:436,oh:779,iw:420,ih:740},av)===null,"dobry rozmiar – bez zmian");
 ok(modFixSize({w:3000,h:2000},{ow:1920,oh:1040,iw:1920,ih:1009},av)===null,"większy niż ekran – zostaje ekran");
 ok(modSavedOk({x:0,y:0,w:800,h:600},av)&&!modSavedOk({x:0,y:0,w:1920,h:1009},av)&&!modSavedOk(1,av),"zapamiętany pełny ekran nie wraca")}
// okno na cały monitor wraca po starcie (prośba Tomka 23.12), Windows: ramka 8 px, pasek zadań 40 px, drugi monitor od x=1920
{const {modIsMax,modFillRect,modGeoNow,modWantMax}=require("../web/modwin.js"),j=JSON.stringify,sc={availWidth:1920,availHeight:1040,availLeft:1920,availTop:0},av={w:1920,h:1040};
 const W=(ow,oh,x,y,hid,t)=>({outerWidth:ow,outerHeight:oh,innerWidth:ow-16,innerHeight:oh-39,screenX:x,screenY:y,screen:sc,document:{hidden:!!hid},performance:{now:()=>t||9000}});
 const n=W(916,639,2000,60),m=W(1936,1056,1912,-8);
 ok(!modIsMax(n)&&modIsMax(m),"rozpoznaje zmaksymalizowane");
 const g=modGeoNow(n);ok(j(g)===j({x:2000,y:60,w:900,h:600}),"zwykłe okno "+j(g));
 const x=modGeoNow(m,g);ok(j(x)===j({w:900,h:600,x:1960,y:40,max:1}),"zmaksymalizowane: ten monitor, rozmiar sprzed "+j(x));
 ok(modGeoNow(W(1936,1056,1912,-8,true))===null&&modGeoNow(W(1936,1056,1912,-8,false,500))===null,"schowane / tuż po otwarciu – nie zapisuj");
 ok(modWantMax(x,av)&&!modWantMax(g,av)&&modWantMax({x:0,y:0,w:1920,h:1001},av)&&!modWantMax(1,av),"kto wraca na cały monitor (też stary zapis)");
 ok(modIsMax(W(1920,1061,0,19)),"Linux: pasek tytułu poza rozmiarem okna");
 const t={x:0,y:0,w:1900,h:1000},P0={x:0,y:0,w:1920,h:1040,moved:true};ok(modSnapStep({at:0,key:""},P0,t,1)==="hot"&&modSnapStep({at:0,key:""},Object.assign({max:true},P0),t,1)==="","magnes nie zabiera okna na cały monitor");
 // 161OS222 28.12: główne okno pamięta też rozmiar (z ramką); bez zmiany nic nie zapisuje; „na cały monitor” nie kasuje zwykłego rozmiaru
 {const {modRemember}=require("../web/modwin.js"),P={winAt:[2000,60]};
  ok(modRemember(n,P)&&j(P)===j({winAt:[2000,60],winSz:[916,639]}),"miejsce i rozmiar "+j(P));ok(!modRemember(n,P),"bez zmiany – bez zapisu");
  ok(modRemember(W(1000,639,2000,60),P)&&P.winSz[0]===1000,"sama zmiana rozmiaru też się zapisuje");
  ok(modRemember(m,P)&&P.winMax===1&&j(P.winSz)==="[1000,639]","na cały monitor: rozmiar sprzed zostaje "+j(P));ok(!modRemember(m,P),"max bez zmiany");
  ok(modRemember(n,P)&&!("winMax" in P)&&j(P.winSz)==="[916,639]","powrót do zwykłego okna");
  ok(!modRemember(W(160,28,-32000,-32000,true),P),"zminimalizowane – nie zapisuj")}
 // IS0FVE 25.12: okno „na cały monitor” zapisane na drugim monitorze, otwarte na pierwszym – ma wypełnić drugi (atrapa dwóch ekranów)
 const {modFillAt}=require("../web/modwin.js"),two=ok2=>{const A={availWidth:1920,availHeight:1040,availLeft:0,availTop:0},B={availWidth:1366,availHeight:728,availLeft:1920,availTop:0};
  const w={screen:A,screenX:0,screenY:0,outerWidth:1920,outerHeight:1040,innerWidth:1920,innerHeight:1005,n:0,resizeTo(a,b){this.outerWidth=this.innerWidth=a;this.outerHeight=b;this.n++},
   moveTo(x,y){if(!ok2&&x>=1920)x=1400;this.screenX=x;this.screenY=y;this.screen=x>=1920?B:A;this.n++},setTimeout(f){f()}};return w};
 let q=two(true);modFillAt(q,[1960,40,900,498]);ok(q.screenX===1920&&q.outerWidth===1366&&q.outerHeight===728,"na cały drugi monitor "+[q.screenX,q.outerWidth,q.outerHeight]);
 q=two(false);modFillAt(q,[1960,40,900,498]);ok(q.screenX===0&&q.outerWidth===1920,"bez zgody Chrome: cały pierwszy "+[q.screenX,q.outerWidth]);
 q=two(true);modFillAt(q,[40,40,900,498]);ok(q.n===0,"już na swoim monitorze: bez ruszania");
 // główne okno po starcie (Tomek 25.12): drugi monitor odłączony = okno poza ekranem wraca; na ekranie – bez ruszania
 const {modRescue}=require("../web/modwin.js"),at=(x,y,s)=>{const w={screen:s||{availWidth:1536,availHeight:816,availLeft:0,availTop:0},screenX:x,screenY:y,outerWidth:1440,outerHeight:920,moveTo(a,b){this.screenX=a;this.screenY=b}};return [modRescue(w),w.screenX,w.screenY].join()};
 ok(at(-241,-1112)==="true,0,0"&&at(1960,40)==="true,0,0","monitor odłączony → na obecny "+at(-241,-1112));
 ok(at(-8,-8)==="false,-8,-8"&&at(300,200)==="false,300,200"&&at(-241,-1112,{availWidth:1707,availHeight:912,availLeft:-281,availTop:-1152})==="false,-241,-1112","widoczne okno zostaje");
 const r=modFillRect(n);ok(j(r)===j({x:1912,y:0,w:1936,h:1048}),"wypełnia monitor "+j(r))}
// odczepiona zakładka otwiera się obok panelu i nie wraca sama (zgłoszenie Tomka 26.12: AUDIO po 1,3 s wklejało się z powrotem)
{const {modBeside,modMoved}=require("../web/modwin.js"),A={x:0,y:0,w:1920,h:1040},box=(r,w,h,a)=>Object.assign(modBeside(r,w,h,a),{w,h});
 const P1={x:1574,y:239,w:340,h:694},b=box(P1,420,734,A);ok(b.x+b.w<P1.x&&b.y===239&&!modOver(b,P1),"z lewej panelu "+JSON.stringify(b));
 const P2={x:10,y:239,w:340,h:694},c=box(P2,420,734,A);ok(c.x>=P2.x+P2.w,"panel z lewej → okno z prawej "+JSON.stringify(c));
 const M2={x:1920,y:-200,w:1920,h:1040},P3={x:3490,y:40,w:340,h:694},d=box(P3,420,734,M2);ok(d.x>=1920&&d.x+d.w<P3.x,"drugi monitor "+JSON.stringify(d));
 const e=box({x:5,y:200,w:1500,h:700},1500,740,A);ok(e.x>=0&&e.x+e.w<=1920&&e.y+e.h<=1040,"widmo całe na ekranie "+JSON.stringify(e));
 const s={};ok(!modMoved(s,"0,0",250)&&!modMoved(s,"1484,279",500)&&!modMoved(s,"1484,279",9000),"ustawianie okna przez program to nie ruch użytkownika");
 ok(modMoved(s,"1490,279",9250)&&modMoved(s,"1484,279",9500),"ruch użytkownika włącza magnes na stałe")}
if(fails){console.log(fails+" błędów");process.exit(1)}// Zgłoszenie Jeffa 31.12 (log): powiększone okno logu przesuwane po ekranie wracało do programu, bo zakrywało cały panel.
{const A=require("assert"),t={x:1475,y:230,w:430,h:690},st=()=>({at:0,key:""});
  const dock=a=>{const s=st(),p=Object.assign({moved:true,mod:"log"},a);require("../web/modwin.js").modSnapStep(s,p,t,0);return require("../web/modwin.js").modSnapStep(s,p,t,700)};
  A.strictEqual(dock({x:900,y:150,w:1000,h:800}),"","powiększony log zakrywa panel, ale ma zostać oknem");
  A.strictEqual(dock({x:1100,y:200,w:800,h:760}),"","powiększony log przy prawym brzegu");
  A.strictEqual(dock({x:1470,y:200,w:446,h:770}),"dock","okno w zwykłym rozmiarze na swoim miejscu dalej się przypina");
  A.strictEqual(dock({x:1500,y:300,w:300,h:300}),"dock","małe okno nad panelem dalej się przypina");}
console.log("modwin OK");
