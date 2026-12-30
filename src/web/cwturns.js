// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: czat CW – podział odbioru na wypowiedzi (jedna wypowiedź = jedno okienko) i rozpoznanie, kto nadaje do kogo.
// Nowe okienko: przerwa dopasowana do tempa, K/KN/BK/SK… na końcu + krótka przerwa, inny ton, inne tempo, w tekście
// „X DE Y” od innej stacji. Nadawca: z „X DE Y”/„CQ … Y”, a gdy go brak – zgadywany z naprzemienności rozmowy
// i z „profilu” stacji (ton i tempo, które zapamiętujemy dla każdego znaku). Wszystko lokalnie, bez internetu.
const cwIsCall=typeof isCall==="function"?isCall:require("./cwqso.js").isCall;
const CW_OVER=/(^|\s)(K|KN|BK|SK|AR|EE|TU|73|E E)\s*$/;
const CW_CALL="[A-Z0-9]{1,4}\\/?[A-Z0-9]*[0-9][A-Z0-9\\/]*";

// długość znaków w kropkach (kropka 1, kreska 3, przerwa w znaku 1) – do liczenia samej ciszy
const CW_CODE={A:".-",B:"-...",C:"-.-.",D:"-..",E:".",F:"..-.",G:"--.",H:"....",I:"..",J:".---",K:"-.-",L:".-..",M:"--",N:"-.",
  O:"---",P:".--.",Q:"--.-",R:".-.",S:"...",T:"-",U:"..-",V:"...-",W:".--",X:"-..-",Y:"-.--",Z:"--..",0:"-----",1:".----",2:"..---",3:"...--",
  4:"....-",5:".....",6:"-....",7:"--...",8:"---..",9:"----.","/":"-..-.","?":"..--..",".":".-.-.-",",":"--..--","=":"-...-","+":".-.-."};
const CW_LEN=(()=>{const m=CW_CODE,o={};
  for(const k in m){let n=m[k].length-1;for(const c of m[k])n+=c==="-"?3:1;o[k]=n}return o})();
// cwApart: znak korespondenta zawsze osobno („RK3QDE” → „RK3Q DE”); zmienia tylko odstępy. Inny, dłuższy znak („RK3QD”) zostaje cały.
const CW_BY=/^(CQ|DE|K|KN|BK|SK|AR|TU|UR|ES|5NN|599|73)$/;
function cwApart(t,call,my){if(!call||call.length<4)return t;
  const cut=w=>{const i=w.indexOf(call);if(i<0||w===call)return w;const a=w.slice(0,i),b=w.slice(i+call.length);
    if(cwIsCall(w)&&![a,b].some(x=>CW_BY.test(x)||(my&&x===my)))return w;
    return [a,call,b&&cut(b)].filter(Boolean).join(" ")};
  return t.replace(/[A-Z0-9_\/?]+/g,w=>/[\/?]/.test(w)?w:cut(w))}
// cwDurMs: czas nadawania tekstu (znaki + przerwy 3 między znakami; dekoder wypisuje znak ~2,2 kropki po końcu)
function cwDurMs(t,wpm){const dit=1200/Math.max(5,wpm||20);let u=0;for(const c of (t||"").toUpperCase())u+=c===" "?0:(CW_LEN[c]||7)+3;return u*dit}

// cwNewTurn: czy nowy tekst zaczyna nową wypowiedź. cur = bieżące okienko {t,wpm,tone,last},
// ev = {now,wpm,tone,text}. Liczy się sama cisza = odstęp od poprzedniej porcji minus czas nadawania nowej.
// Zwraca powód ("" = ta sama wypowiedź).
function cwNewTurn(cur,ev){
  if(!cur)return "start";
  if(ev.text!=null&&!/\S/.test(ev.text))return ""; // sama spacja nie zaczyna wypowiedzi
  const wpm=cur.wpm||ev.wpm||20,dit=1200/Math.max(5,wpm),gap=ev.now-cur.last,t=(cur.t||"").trim();
  const quiet=gap-cwDurMs(ev.text,wpm);
  if(gap>6000)return "cisza";
  if(quiet>=Math.max(900,12*dit))return "przerwa";          // przerwa między wyrazami = 7 kropek
  if(quiet>=Math.max(500,9*dit)&&CW_OVER.test(t))return "koniec"; // K/KN/BK/SK/73… i chwila ciszy
  if(cur.tone>0&&ev.tone>0&&Math.abs(ev.tone-cur.tone)>=50&&quiet>=4*dit)return "ton";
  if(cur.wpm>0&&ev.wpm>0&&quiet>=5*dit&&Math.abs(ev.wpm-cur.wpm)/cur.wpm>0.3)return "tempo";
  return ""}

const cwW=t=>(t||"").toUpperCase().replace(/[^A-Z0-9\/? ]+/g," ").split(/\s+/).filter(Boolean);

// cwWho: kto nadaje (from) i do kogo (to: znak, "CQ" albo "QRZ") – z samej treści; puste, gdy nie wiadomo.
function cwWho(t,my){
  const w=cwW(t);let from="",to="",cq=false;
  for(let i=0;i+1<w.length;i++)if(w[i]==="DE"&&cwIsCall(w[i+1])){
    from=w[i+1];const p=w[i-1]||"";to=p==="CQ"?"CQ":/^QRZ\??$/.test(p)?"QRZ":cwIsCall(p)?p:to}
  const ci=w.lastIndexOf("CQ");
  if(ci>=0){cq=true;if(!from)for(let i=ci+1;i<w.length;i++){if(w[i]==="CQ"||w[i]==="DE"||w[i]==="TEST")continue;if(cwIsCall(w[i]))from=w[i];break}
    if(!to&&from&&w.indexOf(from)>ci)to="CQ"}
  if(from&&from===to)to="";
  return {from,to,cq}}

// cwSplitAt: gdzie w tekście okienka zaczyna się wypowiedź innej stacji („X DE Y”, Y ≠ dotychczasowy nadawca).
// Zwraca indeks znaku (0 = nie dzielić). Znak Y musi być już cały (po nim spacja).
function cwSplitAt(t,my){
  const re=new RegExp("(?:^|\\s)((?:"+CW_CALL+"|CQ|QRZ\\??)\\s+DE\\s+("+CW_CALL+"))(?=\\s)","g");let m,first="";
  while((m=re.exec(t))){const y=m[2];if(!cwIsCall(y))continue;
    const at=m.index+m[0].indexOf(m[1]);
    if(!first){first=y;const head=t.slice(0,at).trim();
      // przed pierwszym „X DE Y” była już cała wypowiedź kogoś innego (kończy się K/KN…) – dzielimy tutaj
      if(head&&CW_OVER.test(head)&&cwWho(head,my).from!==y)return at;continue}
    if(y!==first)return at}
  return 0}

// profile stacji: ton i tempo (średnia krocząca); prof = {CALL:{tone,wpm,n}}
function cwProfAdd(prof,call,tone,wpm){if(!call)return;const p=prof[call]||(prof[call]={tone:0,wpm:0,n:0});
  const a=p.n?0.3:1;if(tone>0)p.tone=p.tone?p.tone+a*(tone-p.tone):tone;if(wpm>0)p.wpm=p.wpm?p.wpm+a*(wpm-p.wpm):wpm;p.n++}

// cwGuess: nadawca okienka bez „DE”. prev = poprzednia wypowiedź {k:"rx"|"tx",from,to}, partner = wybrany partner,
// ev = {tone,wpm}. Naprzemienność: po „A → B” zwykle odpowiada B; po moim nadaniu – mój partner. Do tego profil.
function cwGuess(prof,prev,partner,ev,my){
  const sc={},add=(c,v)=>{if(c&&c!==my&&c!=="CQ"&&c!=="QRZ")sc[c]=(sc[c]||0)+v};
  if(prev){if(prev.k==="tx")add(partner||prev.to,3);else if(prev.to)add(prev.to,2.5)}
  if(partner)add(partner,0.5);
  for(const c in prof){const p=prof[c];let v=0;
    if(p.tone>0&&ev.tone>0){const d=Math.abs(p.tone-ev.tone);v+=d<25?2:d<50?1:d>120?-1.5:0}
    if(p.wpm>0&&ev.wpm>0){const r=Math.abs(p.wpm-ev.wpm)/p.wpm;v+=r<0.12?1:r>0.35?-1:0}
    if(v)add(c,v)}
  let best="",bv=0;for(const c in sc)if(sc[c]>bv){best=c;bv=sc[c]}
  return bv>=2?best:""}

// cwWhoLabel: podpis okienka, np. „SP9ABC → SQ9TN”, „SP9ABC · CQ”, „SP9ABC?” (zgadnięty)
function cwWhoLabel(w,lang){if(!w||!w.from)return "";const g=w.guess?"?":"";
  if(w.to==="CQ")return `${w.from}${g} · CQ`;if(w.to==="QRZ")return `${w.from}${g} · QRZ?`;
  return w.to?`${w.from}${g} → ${w.to}`:`${w.from}${g}`}

// kolor stacji (stały dla znaku): odcień z prostego skrótu znaku
function cwHue(call){let h=0;for(const ch of call||"")h=(h*31+ch.charCodeAt(0))%360;return h}

if(typeof module!=="undefined")module.exports={CW_CODE,cwApart,cwDurMs,cwNewTurn,cwWho,cwSplitAt,cwProfAdd,cwGuess,cwWhoLabel,cwHue};
