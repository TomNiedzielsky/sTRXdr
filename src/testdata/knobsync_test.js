// 3.1.1 (zgłoszenie Tomka): suwaki AF / RF GAIN / SQL nie szły za pokrętłem radia.
// Przyczyna w UI: setR pomijał suwak z fokusem (zostaje po kliknięciu). Teraz blokuje tylko trzymany przycisk myszy i 3 s po ruchu.
const fs=require("fs"),path=require("path");
const v1=fs.readFileSync(path.join(__dirname,"..","web","v1.js"),"utf8");
let fails=0;const ok=(c,m)=>{if(!c){fails++;console.log("BŁĄD:",m)}};
const setR=(v1.match(/const setR=\(id,v,vid\)=>\{[^\n]*/)||[""])[0];
ok(setR,"brak setR w v1.js");
ok(!/activeElement/.test(setR),"setR nie może pomijać suwaka tylko dlatego, że ma fokus");
ok(/!held\(id\)/.test(setR),"setR dalej szanuje held() (3 s po ruchu suwaka)");
const held=(v1.match(/const held=[^\n]*/)||[""])[0];
ok(/ptrDown&&document\.activeElement===\$\(id\)/.test(held),"held() blokuje odczyt, gdy suwak jest trzymany myszą");
ok(/addEventListener\("pointerdown"/.test(v1)&&/pointerup/.test(v1)&&/pointercancel/.test(v1),"śledzenie wciśnięcia myszy");
// symulacja held(): fokus bez przycisku myszy = suwak idzie za radiem
{let ptrDown=false;const uiHold={},act={el:"xAg0"},$=id=>id;const document={get activeElement(){return act.el}};
 const h=eval("("+held.replace(/^const held=/,"").replace(/;$/,"")+")");
 ok(!h("xAg0"),"fokus bez myszy → odczyt z radia przechodzi");
 ptrDown=true;ok(h("xAg0"),"trzymany myszą → odczyt z radia czeka");
 ptrDown=false;uiHold.xAg0=Date.now()+3000;ok(h("xAg0"),"3 s po ruchu → odczyt czeka");}
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("knobsync: OK");
