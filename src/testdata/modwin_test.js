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
for(const t of ["tx","cw","ft8","ft4","psk31","rtty","sstv","fm","winlink"])ok(!MOD_TABS.includes(t),"nie do odczepienia: "+t);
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
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("modwin OK");
