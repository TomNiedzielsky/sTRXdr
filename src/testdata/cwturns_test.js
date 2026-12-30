// 3.2.0: czat CW – podział na wypowiedzi i rozpoznanie nadawcy (web/cwturns.js)
const T=require("../web/cwturns.js");
let fails=0;const ok=(c,m)=>{if(!c){fails++;console.log("FAIL",m)}};
const MY="SQ9TN";
// strumień jak z dekodera: znak wypisany 2,2 kropki po końcu, spacja po 5,5 kropki; overs = [{t,wpm,tone,pause}]
function stream(overs){const ev=[];let now=0;
  for(const o of overs){const dit=1200/o.wpm;if(ev.length){now+=3.3*dit;ev.push({now,text:" ",wpm:o.wpm,tone:o.tone});now+=1.5*dit}now+=(o.pause||0);let first=true;
    for(const w of o.t.split(" ")){if(!first){now+=5.5*dit-2.2*dit;ev.push({now,text:" ",wpm:o.wpm,tone:o.tone});now+=1.5*dit+2.2*dit-3*dit}
      first=false;for(const c of w){const d=T.cwDurMs(c,o.wpm)-3*dit;now+=3*dit+d;ev.push({now:now+2.2*dit,text:c,wpm:o.wpm,tone:o.tone})}}
    now+=2.2*dit}
  return ev}
// sterownik jak cwRx w v1.js
function run(evs,prof={}){const out=[];let cur=null,last=null;
  const end=()=>{if(!cur)return;const w=cur.w;if(w&&w.from){if(!w.guess)T.cwProfAdd(prof,w.from,cur.tone,cur.wpm);last={k:"rx",from:w.from,to:w.to}}cur=null};
  const nw=e=>{end();cur={t:"",wpm:e.wpm,tone:e.tone,last:e.now,prev:last};out.push(cur)};
  const upd=b=>{let w=T.cwWho(b.t,MY);if(!w.from){const g=T.cwGuess(prof,b.prev,"",{tone:b.tone,wpm:b.wpm},MY);if(g)w={from:g,to:"",guess:true}}
    if(w.from&&!w.to&&b.prev)w.to=b.prev.k==="tx"?MY:(b.prev.from!==w.from?b.prev.from:"");b.w=w};
  for(const e of evs){if(!cur||T.cwNewTurn(cur,e))nw(e);if(/\S/.test(e.text))cur.last=e.now;cur.t+=e.text;
    const at=T.cwSplitAt(cur.t,MY);if(at>0){const tail=cur.t.slice(at);cur.t=cur.t.slice(0,at);upd(cur);nw(e);cur.t=tail}upd(cur)}
  end();return out.map(b=>({t:b.t.trim().replace(/\s+/g," "),from:b.w&&b.w.from,to:b.w&&b.w.to,g:!!(b.w&&b.w.guess)}))}

// 0) znak korespondenta zawsze osobno (Tomek 30.12)
for(const [t,c,want] of [["RK3QDE U5SHS","RK3Q","RK3Q DE U5SHS"],["CQRT27NY","RT27NY","CQ RT27NY"],["RT27NYRT27NY K","RT27NY","RT27NY RT27NY K"],["SQ9TNRK3QK","RK3Q","SQ9TN RK3Q K"],
  ["_RK3Q_ 5NN","RK3Q","_ RK3Q _ 5NN"],["RK3QD K","RK3Q","RK3QD K"],["RK3Q/P RK3Q?","RK3Q","RK3Q/P RK3Q?"],["CQ RK3Q  K ","RK3Q","CQ RK3Q  K "],["RK3QDE","","RK3QDE"]])
  ok(T.cwApart(t,c,MY)===want,"osobno: "+t+" → "+T.cwApart(t,c,MY));
// znak po znaku, jak z dekodera
{let t="";for(const c of "RK3QDE SQ9TNRK3QKN")t=T.cwApart(t+c,"RK3Q",MY);ok(t==="RK3Q DE SQ9TN RK3Q KN","na żywo: "+t)}
// 1) dwie stacje rozmawiają, szybkie przejścia (0,8 s), różne tempa i tony
let r=run(stream([
  {t:"CQ CQ DE SP9ABC SP9ABC K",wpm:18,tone:650},
  {t:"SP9ABC DE DL1XYZ DL1XYZ K",wpm:25,tone:700,pause:800},
  {t:"DL1XYZ DE SP9ABC GM UR RST 579 NAME JAN HW? DL1XYZ DE SP9ABC KN",wpm:18,tone:650,pause:900},
  {t:"R TNX JAN UR 599 NAME HANS 73 SK",wpm:25,tone:700,pause:900}]));
ok(r.length===4,"4 okienka: "+JSON.stringify(r));
ok(r[0]&&r[0].from==="SP9ABC"&&r[0].to==="CQ","CQ: "+JSON.stringify(r[0]));
ok(r[1]&&r[1].from==="DL1XYZ"&&r[1].to==="SP9ABC","odp: "+JSON.stringify(r[1]));
ok(r[2]&&r[2].from==="SP9ABC"&&r[2].to==="DL1XYZ","wymiana: "+JSON.stringify(r[2]));
ok(r[3]&&r[3].from==="DL1XYZ"&&r[3].g&&r[3].to==="SP9ABC","bez DE – zgadnięty z naprzemienności: "+JSON.stringify(r[3]));
// 2) bardzo szybkie przejście (bez przerwy, ten sam ton) – podział po „X DE Y” innej stacji
r=run(stream([{t:"CQ CQ DE SP9ABC K",wpm:20,tone:650},{t:"SP9ABC DE DL1XYZ K",wpm:20,tone:650,pause:150}]));
ok(r.length===2&&r[1].from==="DL1XYZ"&&r[1].t==="SP9ABC DE DL1XYZ K","DE-podział: "+JSON.stringify(r));
// 3) jedna stacja, wolno (12 WPM), zwykłe przerwy między wyrazami i „73 73” – nie dzielić
r=run(stream([{t:"SQ9TN DE DL1XYZ TNX FER QSO 73 73 GL ES CUL SQ9TN DE DL1XYZ SK",wpm:12,tone:600}]));
ok(r.length===1&&r[0].from==="DL1XYZ"&&r[0].to===MY,"jedna wypowiedź: "+JSON.stringify(r));
// 4) inny ton bez przerwy = inna stacja
r=run(stream([{t:"UR RST 599 BK",wpm:22,tone:600},{t:"R R TNX",wpm:22,tone:720,pause:200}]));
ok(r.length===2,"zmiana tonu: "+JSON.stringify(r));
// 5) profil: po wymianie DL1XYZ (700 Hz, 25 WPM) okienko bez znaku z tym tonem/tempem = DL1XYZ
const prof={};T.cwProfAdd(prof,"DL1XYZ",700,25);T.cwProfAdd(prof,"SP9ABC",650,18);
ok(T.cwGuess(prof,null,"",{tone:702,wpm:24},MY)==="DL1XYZ","profil DL1XYZ");
ok(T.cwGuess(prof,null,"",{tone:648,wpm:18},MY)==="SP9ABC","profil SP9ABC");
ok(T.cwGuess(prof,{k:"tx",to:"DL1XYZ"},"DL1XYZ",{tone:0,wpm:0},MY)==="DL1XYZ","po moim nadaniu – partner");
// 6) cwWho i podpisy
ok(JSON.stringify(T.cwWho("QRZ? DE SP9ABC K",MY))===JSON.stringify({from:"SP9ABC",to:"QRZ",cq:false}),"QRZ");
ok(T.cwWho("CQ TEST SP9ABC",MY).from==="SP9ABC","CQ bez DE");
ok(T.cwWhoLabel({from:"SP9ABC",to:"SQ9TN"})==="SP9ABC → SQ9TN"&&T.cwWhoLabel({from:"X1AB",to:"",guess:true})==="X1AB?","etykiety");
ok(T.cwSplitAt("SQ9TN DE DL1XYZ UR 599 SQ9TN DE DL1XYZ K",MY)===0,"ten sam nadawca – bez podziału");
console.log(fails?`cwturns: ${fails} błędów`:"cwturns: OK");if(fails)process.exit(1);
