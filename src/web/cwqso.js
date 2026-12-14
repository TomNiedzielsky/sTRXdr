// SPDX-License-Identifier: GPL-3.0-only
// 1.0.9: asystent QSO CW (własna implementacja). Z ostatnio odebranego tekstu: kto nadaje, do kogo, raport,
// imię, QTH, zakończenie – krótkie wyjaśnienie PL/ENG i proponowana odpowiedź do pola nadawania.
// Odpowiedź NIGDY nie jest nadawana sama – trafia do edytowalnego pola, nadaje dopiero przycisk ⏎ / Enter.
const CALL_RE=/^(?=[A-Z0-9\/]*[0-9])(?=[A-Z0-9\/]*[A-Z])[A-Z0-9]{1,3}[0-9][A-Z0-9]{0,3}[A-Z](\/[A-Z0-9]+)?$|^[A-Z0-9]{1,4}\/[A-Z0-9]{1,3}[0-9][A-Z0-9]{0,3}[A-Z]$/;
const NOT_NAME=new Set(["IS","HR","ES","UR","MY","OP","NAME","QTH","NR","DE","K","KN","BK","SK","AR","TNX","TU","FB","OM","YL","DR","CPY","PSE","AGN","HW","RST","5NN","599","73","88","CQ","GM","GA","GE","GN","HI","SRI","ABT","THE"]);
const isCall=w=>CALL_RE.test(w)&&!/^[0-9]+[A-Z]*$/.test(w)&&!/^[1-5][1-9N][1-9N]$/.test(w);
function cwShort(x,lang){const s=(lang==="pl"?x.pl:x.en)||x.en||x.pl||"";return s.split(/[;,(]/)[0].trim()}
// t – ostatni odebrany tekst (sklejone ostatnie dymki), my – mój znak, sent – co ostatnio nadałem
function cwAnalyze(t,o){
  o=o||{};const my=(o.my||"").toUpperCase(),lang=o.lang==="en"?"en":"pl",dict=o.dict||{},sent=(o.sent||"").toUpperCase();
  const raw=(t||"").toUpperCase().replace(/[^A-Z0-9\/? ]+/g," ");const w=raw.split(/\s+/).filter(Boolean);
  const r={dx:"",toMe:false,cq:false,rst:"",name:"",qth:"",rig:"",ant:"",pwr:"",wx:"",qsl:false,hw:false,end:false,qrz:false,agn:false,stage:"",parts:[],explain:"",reply:"",need:[]};
  // korespondent: wybrany (kliknięty) partner QSO ma pierwszeństwo; inaczej ostatnie „DE X” (X ≠ ja),
  // potem „CQ … X”, potem pierwszy znak ≠ ja
  const partner=(o.partner||"").toUpperCase();if(partner)r.dx=partner;
  if(!r.dx)for(let i=0;i<w.length-1;i++)if(w[i]==="DE"&&isCall(w[i+1])&&w[i+1]!==my)r.dx=w[i+1];
  if(!partner&&!r.dx){const ci=w.lastIndexOf("CQ");if(ci>=0)for(let i=ci+1;i<w.length;i++){if(w[i]==="CQ"||w[i]==="DE")continue;if(isCall(w[i])&&w[i]!==my){r.dx=w[i]}break}}
  if(!partner&&!r.dx)for(const x of w)if(isCall(x)&&x!==my){r.dx=x;break}
  r.locked=!!partner
  r.toMe=!!my&&w.includes(my);
  r.cq=w.includes("CQ")&&!r.toMe;
  if(partner&&r.cq&&!w.includes(partner))r.cq=false; // CQ innej stacji nie zmienia etapu wybranego QSO
  for(let i=0;i<w.length;i++){const x=w[i];
    if(/^[1-5][1-9N][1-9N]$/.test(x)&&(i===0||!/^(NR|QSO)$/.test(w[i-1])))r.rst=x.replace(/N/g,"9");
    if((x==="NAME"||x==="OP")){let j=i+1;if(w[j]==="IS"||w[j]==="HR")j++;if(w[j]&&/^[A-Z]{2,12}$/.test(w[j])&&!NOT_NAME.has(w[j]))r.name=w[j]}
    // 2.0.0: RIG/ANT/PWR/WX/QSL – do sprytniejszej odpowiedzi
    const nx=()=>{let j=i+1;if(w[j]==="IS"||w[j]==="HR"||w[j]==="ES")j++;return j};
    if(x==="RIG"||x==="TRX"){const j=nx();if(w[j]&&/^[A-Z0-9\-]{2,12}$/.test(w[j]))r.rig=w[j]}
    if(x==="ANT"){const j=nx();if(w[j]&&/^[A-Z0-9\-\/]{2,12}$/.test(w[j]))r.ant=w[j]}
    if(x==="PWR"){const j=nx();const m=w[j]&&w[j].match(/^(\d{1,4})W?$/);if(m)r.pwr=m[1]+"W"}
    if(x==="WX"){const j=nx();const s=w.slice(j,j+3).filter(y=>!/^(TEMP|ES|HR|IS)$/.test(y)&&!/^(K|KN|BK|AR|SK|73|DE)$/.test(y)&&!isCall(y));let e=s.findIndex(y=>/^(RIG|ANT|PWR|QSL|NAME|QTH|OP|HW)/.test(y));r.wx=(e<0?s:s.slice(0,e)).join(" ")}
    if(x==="QSL"&&(w[i+1]==="VIA"||w[i+1]==="?"||w[i+1]==="PSE"||w[i-1]==="PSE"))r.qsl=true;
    if(x==="HW"||x==="HW?")r.hw=true;
    if(x==="QTH"){let j=i+1;if(w[j]==="IS"||w[j]==="HR")j++;if(w[j]==="NR")j++;if(w[j]&&/^[A-Z][A-Z0-9\-]{1,15}$/.test(w[j])&&!NOT_NAME.has(w[j]))r.qth=w[j]}}
  r.end=w.some(x=>x==="73"||x==="SK"||x==="GB"||x==="CUL"||x==="EE");
  r.qrz=w.some(x=>x==="QRZ"||x==="QRZ?");
  r.agn=w.some(x=>x==="AGN"||x==="?"||x==="RPT")&&!r.end;
  // etap rozmowy
  r.stage=r.end?"end":r.agn?"agn":r.qrz?"qrz":(r.toMe&&(r.rst||r.name||r.qth))?"exch":r.toMe?"answer":r.cq?"cq":r.dx?"info":"";
  // wyjaśnienie (części z wyróżnieniem)
  const P=(t,c)=>r.parts.push(c?{t,c}:{t}),pl=lang==="pl";
  if(r.dx){P(r.dx,"call");
    if(r.stage==="cq")P(pl?" woła CQ – ogólne wywołanie, szuka korespondenta.":" is calling CQ – looking for a contact.");
    else if(r.toMe)P(pl?" nadaje do Ciebie (":" is sending to you ("),P(my,"call"),P(").");
    else P(pl?" nadaje.":" is transmitting.")}
  if(r.rst){P(pl?" Raport dla Ciebie: ":" Your report: "),P(r.rst,"rst"),P(".")}
  if(r.name){P(pl?" Imię: ":" Name: "),P(r.name,"name"),P(".")}
  if(r.qth){P(" QTH: "),P(r.qth,"qth"),P(".")}
  if(r.rig){P(pl?" Radio: ":" Rig: "),P(r.rig,"name"),P(".")}
  if(r.ant){P(pl?" Antena: ":" Antenna: "),P(r.ant,"name"),P(".")}
  if(r.pwr){P(pl?" Moc: ":" Power: "),P(r.pwr,"name"),P(".")}
  if(r.wx){P(pl?" Pogoda: ":" Weather: "),P(r.wx,"name"),P(".")}
  if(r.qsl){P(pl?" Pyta o kartę QSL.":" Asks about a QSL card.")}
  if(r.hw){P(pl?" Pyta, jak go słychać (":" Asks how you copy ("),P("HW?","ps"),P(").")}
  if(r.qrz){P(pl?" Pyta, kto woła (":" Asks who is calling ("),P("QRZ?","ps"),P(").")}
  if(r.agn){P(pl?" Prosi o powtórzenie (":" Asks for a repeat ("),P("AGN","ps"),P(").")}
  if(r.end){P(pl?" Kończy łączność (":" Is closing the contact ("),P(w.filter(x=>/^(73|SK|TU|GB|CUL|EE)$/.test(x)).slice(0,3).join(" "),"ps"),P(pl?" – pozdrowienia, koniec).":" – best regards, end).")}
  else{const ps=w.filter(x=>/^(K|KN|BK|AR)$/.test(x));if(ps.length){const k=ps[ps.length-1];
    P(pl?" Na końcu ":" Ends with "),P(k,"ps"),P(" – "+cwShort(dict[k]||{pl:"proszę nadawać",en:"over"},lang)+".")}}
  r.explain=r.parts.map(p=>p.t).join("");
  // proponowana odpowiedź
  const nm=(o.name||"").toUpperCase().trim(),qth=(o.qth||"").toUpperCase().trim(),dx=r.dx,me=my||"?";
  const nq=(nm?" NAME "+nm:"")+(qth?" QTH "+qth:"");
  if(dx&&(r.stage==="exch"||r.stage==="answer")){if(!nm)r.need.push("name");if(!qth)r.need.push("qth")}
  // co już nadałem w tym QSO (od ostatniego „Koniec QSO”)
  const iSent=/\b(RST|[1-5][1-9N][1-9N])\b/.test(sent),iClosed=/\b(73|SK)\b/.test(sent);
  const dr=r.name?` ${r.name}`:"",info=r.rig||r.ant||r.pwr||r.wx||r.qsl;
  const st=(o.rig?` RIG ${String(o.rig).toUpperCase()}`:"")+(o.pwr?` PWR ${String(o.pwr).replace(/\D/g,"")}W`:"")+(o.ant?` ANT ${String(o.ant).toUpperCase()}`:"")+(o.wx?` WX ${String(o.wx).toUpperCase()}`:"");
  const iInfo=/\b(RIG|ANT|PWR|WX)\b/.test(sent);
  const close=`${dx} DE ${me} TNX FER QSO${r.qsl?" QSL OK":""} 73 GL SK`,report=`UR RST 5NN 5NN${nq} HW? ${dx} DE ${me} KN`;
  // druga runda: korespondent podał radio/antenę/pogodę, a ja już dałem raport – odpowiedz swoimi danymi (jeśli wpisane w Ustawieniach)
  const info2=(st||r.qsl)?`${dx} DE ${me} R FB${dr} TNX FER INFO${st}${r.qsl?" QSL OK":""} HW? ${dx} DE ${me} KN`:"";
  if(!r.stage&&partner)r.stage="answer"; // wybrany partner, jeszcze nic od niego – zawołaj/odpowiedz
  switch(r.stage){
    case "cq":case "qrz":r.reply=dx?`${dx} DE ${me} ${me} K`:"";break;
    case "answer":r.reply=iSent?close:`${dx} DE ${me} TNX FER CALL ${report}`;break;
    case "exch":r.reply=iSent?((info&&!iInfo&&info2)?info2:close):`${dx} DE ${me} R TNX FER RPRT ${report}`;break;
    case "end":r.reply=!dx?"":iClosed?`${dx} DE ${me} TU EE`:close;break;
    case "agn":r.reply=r.lastSent||sent.split(/\s{2,}|\n/).pop()||"";break;
    case "info":r.reply="";break;
  }
  if(r.stage==="agn"&&o.lastSent)r.reply=o.lastSent;
  return r}
// gloss: dosłowne tłumaczenie ostatniej linii skrótami ze słownika
function cwGloss(t,dict,lang,my){return (t||"").toUpperCase().split(/\s+/).filter(Boolean).slice(-24).map(x=>{const d=dict[x];return d&&!isCall(x)?cwShort(d,lang):x}).join(" · ")}
// rozmowa CW: wpisy {k:"rx"|"tx"|"sep",t,ts,f,dx} – tekst separatora i eksport do .txt (UTF-8)
const p2=n=>String(n).padStart(2,"0");
function cwUtc(ts,full){const d=new Date(ts);return (full?`${d.getUTCFullYear()}-${p2(d.getUTCMonth()+1)}-${p2(d.getUTCDate())} `:"")+`${p2(d.getUTCHours())}:${p2(d.getUTCMinutes())} UTC`}
function cwKHz(f){return f>0?(f/1000).toFixed(1)+" kHz":""}
function cwSepText(e,lang){const pl=lang!=="en";return `${cwUtc(e.ts)} · ${pl?"koniec QSO":"end of QSO"}${e.dx?(pl?" z ":" with ")+e.dx:""}${e.f?" · "+cwKHz(e.f):""}`}
function cwExportName(ts){const d=new Date(ts);return `sTRXdr-CW-${d.getUTCFullYear()}${p2(d.getUTCMonth()+1)}${p2(d.getUTCDate())}-${p2(d.getUTCHours())}${p2(d.getUTCMinutes())}.txt`}
function cwExportText(es,my,lang,now){const pl=lang!=="en",L=[];
  L.push(`sTRXdr – ${pl?"rozmowa CW":"CW conversation"}${my?" – "+my:""} – ${pl?"eksport":"export"} ${cwUtc(now||Date.now(),true)}`);L.push("");
  for(const e of es||[]){if(e.k==="sep"){L.push("──── "+cwSepText(e,lang)+" ────");L.push("");continue}
    const t=(e.t||"").replace(/\s+/g," ").trim();if(!t)continue;
    L.push(`${cwUtc(e.ts,true)}${e.f?"  "+cwKHz(e.f):""}  ${e.k==="tx"?(pl?"NADANE ":"SENT   "):(pl?"ODEBR. ":"RCVD   ")} ${t}`)}
  return L.join("\r\n")+"\r\n"}
if(typeof module!=="undefined")module.exports={cwAnalyze,cwGloss,isCall,cwExportText,cwSepText,cwExportName};
