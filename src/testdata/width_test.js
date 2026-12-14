// node testdata/width_test.js – WIDTH: odczyt SH z radia (gałka) musi aktualizować listę i opis Hz razem (syncWidth w panel.js).
const fs=require("fs"),path=require("path");
const src=fs.readFileSync(path.join(__dirname,"../web/panel.js"),"utf8");
const take=re=>{const m=src.match(re);if(!m){console.log("FAIL brak "+re);process.exit(1)}return m[0]};
const SSBW=["(def)",300,400,600,850,1100,1200,1500,1650,1800,1950,2100,2200,2300,2400,2500,2600,2700,2800,2900,3000,3200]; // FTDX101D, CAT 2308-L Table 3
const CWW=["(def)",50,100,150,200,250,300,350,400,450,500,600,800,1200,1400,1700,2000,2400,3000];
const lx=k=>"(def)";
const els={widthSel:{value:"",id:"widthSel"},widthHz:{textContent:""}};
const $=id=>els[id];
const document={activeElement:null};
let widthSent=0;
eval(take(/function widthTable\(md\)\{[^\n]*\}/));
const fn=take(/function syncWidth\(rig,md\)\{[\s\S]*?\n\s*sel\.value[^\n]*\}/);
eval(fn);
let fails=0;const ok=(c,msg)=>{if(!c){fails++;console.log("FAIL",msg)}};
// po wyborze 2200 (indeks 12) lista zostaje w fokusie, radio odpowiada 12
els.widthSel.value="12";document.activeElement=els.widthSel;widthSent=Date.now();
syncWidth({width:11},"2");ok(els.widthSel.value==="12","tuż po wyborze stary odczyt nie cofa listy");
// gałka na radiu: 2400 Hz = SH0014, lista w fokusie, ale po oknie 2,5 s odczyt obowiązuje
widthSent=Date.now()-3000;
syncWidth({width:14},"2");ok(els.widthSel.value===14,"gałka: lista = indeks 14");ok(els.widthHz.textContent==="2400 Hz","gałka: opis 2400 Hz, jest "+els.widthHz.textContent);
// bez fokusu zawsze
document.activeElement=null;widthSent=Date.now();
syncWidth({width:12},"1");ok(els.widthHz.textContent==="2200 Hz","SSB indeks 12 = 2200 Hz");
syncWidth({width:12},"3");ok(els.widthHz.textContent==="800 Hz","CW indeks 12 = 800 Hz");
syncWidth({width:0},"2");ok(els.widthHz.textContent==="(def)","indeks 0 = domyślna");
els.widthHz.textContent="x";syncWidth({width:-1},"2");ok(els.widthHz.textContent==="x","brak odczytu – bez zmian");
// 3.0.1: IF SHIFT (syncIS) – gałka w radiu dochodzi do pola; blokada tylko ~2,5 s po własnej zmianie
els.ifShift={value:"0"};let isSent=0;
eval(take(/function syncIS\(rig\)\{[^\n]*\}/));
document.activeElement=els.ifShift;isSent=Date.now();els.ifShift.value="200";
syncIS({ifShift:0});ok(els.ifShift.value==="200","IS: tuż po wpisaniu stary odczyt nie cofa pola");
isSent=Date.now()-3000;syncIS({ifShift:-300});ok(els.ifShift.value===-300,"IS: gałka po 2,5 s mimo fokusu");
document.activeElement=null;isSent=Date.now();syncIS({ifShift:500});ok(els.ifShift.value===500,"IS: bez fokusu zawsze");
syncIS({});ok(els.ifShift.value===500,"IS: brak odczytu – bez zmian");
if(fails){console.log(fails+" błędów");process.exit(1)}
console.log("width + IF SHIFT OK");
