// 1.0.9: asystent QSO CW – przykładowe sekwencje → wyjaśnienie i propozycja odpowiedzi
const {cwAnalyze,cwGloss,cwExportText,cwSepText,cwExportName}=require("../web/cwqso.js");
const list=require("../web/cw-skroty.json"),dict={};for(const x of list)dict[String(x.abbr).toUpperCase()]=x;
let fails=0;const ok=(c,m)=>{if(!c){fails++;console.log("FAIL",m)}};
const o={my:"SQ9TN",name:"Tomasz",qth:"Czestochowa",dict,lang:"pl"};
let r=cwAnalyze("CQ CQ CQ DE SP9ABC SP9ABC K",o);
ok(r.stage==="cq"&&r.dx==="SP9ABC","cq "+JSON.stringify(r));ok(r.reply==="SP9ABC DE SQ9TN SQ9TN K","cq reply "+r.reply);ok(/woła CQ/.test(r.explain),"cq expl "+r.explain);
r=cwAnalyze("SQ9TN DE DL1XYZ DL1XYZ K",o);
ok(r.stage==="answer"&&r.dx==="DL1XYZ"&&r.toMe,"answer "+JSON.stringify(r));
ok(r.reply==="DL1XYZ DE SQ9TN TNX FER CALL UR RST 5NN 5NN NAME TOMASZ QTH CZESTOCHOWA HW? DL1XYZ DE SQ9TN KN","answer reply "+r.reply);
r=cwAnalyze("SQ9TN DE DL1XYZ R GM OM TNX FER CALL UR RST 579 579 NAME HANS HANS QTH BERLIN BERLIN HW? SQ9TN DE DL1XYZ KN",o);
ok(r.stage==="exch"&&r.rst==="579"&&r.name==="HANS"&&r.qth==="BERLIN","exch "+JSON.stringify(r));
ok(/Raport dla Ciebie: 579/.test(r.explain)&&/Imię: HANS/.test(r.explain)&&/QTH: BERLIN/.test(r.explain),"exch expl "+r.explain);
ok(r.reply==="DL1XYZ DE SQ9TN R TNX FER RPRT UR RST 5NN 5NN NAME TOMASZ QTH CZESTOCHOWA HW? DL1XYZ DE SQ9TN KN","exch reply (nie wysłałem raportu) "+r.reply);
ok(r.parts.some(p=>p.c==="rst"&&p.t==="579")&&r.parts.some(p=>p.c==="call"&&p.t==="DL1XYZ"),"wyróżnienia");
r=cwAnalyze("SQ9TN DE DL1XYZ UR 5NN NAME IS HANS",Object.assign({},o,{sent:"DL1XYZ DE SQ9TN UR RST 5NN NAME TOMEK"}));
ok(r.rst==="599"&&r.name==="HANS"&&r.reply==="DL1XYZ DE SQ9TN TNX FER QSO 73 GL SK","exch po moim raporcie "+r.reply);
r=cwAnalyze("R TNX TOMEK FB QSO 73 GL SQ9TN DE DL1XYZ SK",o);
ok(r.stage==="end"&&r.reply==="DL1XYZ DE SQ9TN TNX FER QSO 73 GL SK","end "+r.reply);
r=cwAnalyze("TU 73 SQ9TN DE DL1XYZ SK",Object.assign({},o,{sent:"DL1XYZ DE SQ9TN UR RST 5NN DL1XYZ DE SQ9TN TNX FER QSO 73 GL SK"}));ok(r.reply==="DL1XYZ DE SQ9TN TU EE","end po moim 73 "+r.reply);ok(/Kończy łączność/.test(r.explain),"end expl");
r=cwAnalyze("QRZ? DE DL1XYZ K",o);ok(r.stage==="qrz"&&r.reply==="DL1XYZ DE SQ9TN SQ9TN K","qrz "+r.reply);
r=cwAnalyze("SQ9TN DE DL1XYZ PSE AGN K",Object.assign({},o,{sent:"DL1XYZ DE SQ9TN UR RST 5NN"}));ok(r.stage==="agn"&&r.reply==="DL1XYZ DE SQ9TN UR RST 5NN","agn "+r.reply);
r=cwAnalyze("SQ9TN DE DL1XYZ K",Object.assign({},o,{name:"",qth:""}));ok(r.need.join()==="name,qth"&&!/NAME|QTH/.test(r.reply),"brak imienia/QTH "+r.reply);
r=cwAnalyze("CQ DE SP9ABC K",Object.assign({},o,{lang:"en"}));ok(/calling CQ/.test(r.explain),"en "+r.explain);
ok(/dzięki/.test(cwGloss("TNX FER CALL",dict,"pl")),"gloss "+cwGloss("TNX FER CALL",dict,"pl"));
ok(cwAnalyze("",o).reply===""&&cwAnalyze("",o).explain==="","pusty");
// przykład Tomasza: partner I8DFP wybrany kliknięciem – blokada partnera i kolejność QSO
const t={my:"SQ9TN",name:"Tomasz",qth:"Czestochowa",dict,lang:"pl",partner:"I8DFP"};
r=cwAnalyze("CQ CQ DE I8DFP I8DFP K",t);ok(r.stage==="cq"&&r.reply==="I8DFP DE SQ9TN SQ9TN K","I8DFP cq "+r.reply);
r=cwAnalyze("SQ9TN DE I8DFP K",t);ok(r.reply==="I8DFP DE SQ9TN TNX FER CALL UR RST 5NN 5NN NAME TOMASZ QTH CZESTOCHOWA HW? I8DFP DE SQ9TN KN","I8DFP report "+r.reply);
r=cwAnalyze("SQ9TN DE I8DFP R TNX UR 599 NAME GINO QTH NAPOLI HW? SQ9TN DE I8DFP KN",Object.assign({},t,{sent:"I8DFP DE SQ9TN TNX FER CALL UR RST 5NN 5NN NAME TOMASZ"}));
ok(r.reply==="I8DFP DE SQ9TN TNX FER QSO 73 GL SK"&&r.name==="GINO"&&r.qth==="NAPOLI"&&r.rst==="599","I8DFP closing "+r.reply);
r=cwAnalyze("CQ CQ DE OK1RR OK1RR K",t);ok(r.dx==="I8DFP"&&r.locked&&r.stage!=="cq","blokada partnera: CQ innej stacji "+JSON.stringify([r.dx,r.stage,r.reply]));
r=cwAnalyze("",t);ok(r.reply==="I8DFP DE SQ9TN TNX FER CALL UR RST 5NN 5NN NAME TOMASZ QTH CZESTOCHOWA HW? I8DFP DE SQ9TN KN"||r.reply==="","partner bez tekstu "+r.reply);
// separator i eksport
const ts=Date.UTC(2026,10,28,21,51);
ok(cwSepText({k:"sep",ts,dx:"I8DFP",f:3555000},"pl")==="21:51 UTC · koniec QSO z I8DFP · 3555.0 kHz","sep "+cwSepText({k:"sep",ts,dx:"I8DFP",f:3555000},"pl"));
ok(cwExportName(ts)==="sTRXdr-CW-20261128-2151.txt","nazwa "+cwExportName(ts));
const ex=cwExportText([{k:"rx",t:"CQ CQ DE I8DFP K",ts,f:3555000},{k:"tx",t:"I8DFP DE SQ9TN SQ9TN K",ts:ts+60000,f:3555000},{k:"sep",ts:ts+120000,dx:"I8DFP",f:3555000},{k:"rx",t:"Zażółć ĘĄ",ts:ts+180000}],"SQ9TN","pl",ts+200000);
ok(/2026-11-28 21:51 UTC  3555.0 kHz  ODEBR.  CQ CQ DE I8DFP K/.test(ex),"eksport rx\n"+ex);
ok(/21:52 UTC  3555.0 kHz  NADANE  I8DFP DE SQ9TN SQ9TN K/.test(ex)&&/──── 21:53 UTC · koniec QSO z I8DFP/.test(ex)&&ex.includes("Zażółć ĘĄ")&&ex.includes("\r\n"),"eksport tx/sep/utf8\n"+ex);
// 2.0.0: druga runda – RIG/WX od korespondenta po moim raporcie → moje dane (jeśli wpisane), potem zamknięcie
{const o2={my:"SQ9TN",lang:"pl",rig:"FT710",pwr:"100",ant:"DIPOLE",wx:"SUNNY 5C"};
let q=cwAnalyze("SQ9TN DE DL1XYZ R TNX UR 599 NAME HANS RIG IC7300 PWR 100W ANT YAGI WX CLOUDY 3C HW? SQ9TN DE DL1XYZ KN",{...o2,sent:"DL1XYZ DE SQ9TN UR RST 5NN 5NN"});
if(q.rig!=="IC7300"||q.ant!=="YAGI"||q.pwr!=="100W"||q.wx!=="CLOUDY 3C")ok(false,"parse rig/wx "+JSON.stringify([q.rig,q.ant,q.pwr,q.wx]));
if(q.reply!=="DL1XYZ DE SQ9TN R FB HANS TNX FER INFO RIG FT710 PWR 100W ANT DIPOLE WX SUNNY 5C HW? DL1XYZ DE SQ9TN KN")ok(false,"info2 "+q.reply);
q=cwAnalyze("SQ9TN DE DL1XYZ FB RIG IC7300 73",{...o2,sent:"DL1XYZ DE SQ9TN UR RST 5NN RIG FT710"});
if(!/73 GL SK$/.test(q.reply))ok(false,"po wymianie info → zamknięcie "+q.reply);
q=cwAnalyze("SQ9TN DE DL1XYZ RIG IC7300 KN",{my:"SQ9TN",lang:"pl",sent:"DL1XYZ DE SQ9TN UR RST 5NN"});
if(!/73 GL SK$/.test(q.reply))ok(false,"bez moich danych → zamknięcie "+q.reply);}
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("cwqso OK");
