// 1.0.8: przykładowa odebrana linia CW → każdy rozpoznany skrót ma niepustą podpowiedź (PL i ENG)
const {cwMark,cwTipText}=require("../web/cwtip.js");
const list=require("../web/cw-skroty.json"),dict={};for(const x of list)dict[String(x.abbr).toUpperCase()]=x;
let fails=0;const ok=(c,m)=>{if(!c){fails++;console.log("FAIL",m)}};
const line="CQ CQ DE SP9ABC SP9ABC K SP9ABC DE SQ9TN GM OM TNX FER CALL UR RST 5NN 5NN QTH KRAKOW NAME TOM HW CPY? BK";
for(const lang of ["pl","en"]){
  const html=cwMark(line,dict,lang,"SQ9TN",true);
  const tips=[...html.matchAll(/<abbr[^>]*data-tip="([^"]*)">([^<]+)<\/abbr>/g)];
  ok(tips.length>=15,lang+" za mało skrótów: "+tips.length);
  for(const [,t,w] of tips)ok(t.trim().length>w.length+3&&t.startsWith(w+" – "),`${lang} ${w}: "${t}"`);
  ok(html.includes('class="call" data-c="SP9ABC"'),lang+" znak SP9ABC");
  ok(!/<abbr[^>]*>SQ9TN</.test(html),lang+" własny znak");
}
ok(cwTipText("TNX",dict.TNX,"pl")==="TNX – dzięki (thanks)","PL format: "+cwTipText("TNX",dict.TNX,"pl"));
ok(cwTipText("TNX",dict.TNX,"en")==="TNX – thanks","EN format");
for(const w of "CQ DE TNX TU 73 88 RST 5NN QTH QRZ QSL QRM QRN QSB QRP OP NAME UR FB GM GA GE HR WX ANT RIG PWR BK KN SK AR AS BT K R ES HW CPY AGN PSE DR OM YL XYL CUL GL GB".split(" "))
  ok(new RegExp('<abbr[^>]*data-tip="'+w+' – ').test(cwMark(w,dict,"pl","SQ9TN",true)),"brak podpowiedzi: "+w);
{const h=cwMark("UR RST 579 NAME IS GINO QTH NAPOLI QSL? KN",dict,"pl","SQ9TN",true);
 ok(/class="w-rst"[^>]*>579/.test(h)&&/class="w-name">GINO/.test(h)&&/class="w-ps"[^>]*>KN/.test(h)&&/class="w-q"[^>]*>QTH/.test(h),"kolory: "+h)}
if(fails){console.log(fails+" błędów");process.exit(1)}console.log("cwtip OK");
