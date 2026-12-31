// 3.2.0: zakładka FT4 – wybór, która zakładka trzyma wspólny panel FT8/FT4
const {ftPick,isFT}=require("../web/ft4tab.js");let fails=0;const ok=(c,m)=>{if(!c){fails++;console.log("FAIL",m)}};
const v=(a)=>m=>a.includes(m);
ok(ftPick(v(["ft4"]))==="ft4","widoczna FT4 → panel w FT4");
ok(ftPick(v(["ft8"]))==="ft8","widoczna FT8 → panel w FT8");
ok(ftPick(v([]))==="","żadna widoczna → bez przenoszenia");
ok(ftPick(v(["ft8","ft4"]))==="","obie (niemożliwe) → bez przenoszenia");
ok(isFT("ft4")&&isFT("ft8")&&!isFT("psk31")&&!isFT(""),"isFT");
const fs=require("fs"),h=fs.readFileSync(__dirname+"/../web/index.html","utf8");
ok(/<button data-v="ft8">FT8<\/button><button data-v="ft4">FT4<\/button>/.test(h),"FT4 w EMISJE obok FT8");
ok(h.includes('id="pane-ft4"')&&h.includes('src="ft4tab.js"'),"panel i skrypt FT4");
const v1=fs.readFileSync(__dirname+"/../web/v1.js","utf8");
ok(v1.includes('value:ftMode')&&!v1.includes('value:"ft8"})'),"Włącz moduł wysyła ft8 albo ft4");
// Zgłoszenie Tomka 20.12: w FT4 nie działał wodospad – rysował się tylko przy P.side==="ft8"
ok(/audioWf\(\$\("ft8Wf"\),\["ft8","ft4"\]/.test(v1),"wodospad FT8 też w zakładce FT4");
ok(/setInterval\(\(\)=>\{if\(side&&!wfVis\(side\)/.test(v1)&&!/if\(P\.side!==side/.test(v1),"wodospad wg widoczności panelu");
{const P={side:"ft4"},src=v1.match(/const wfVis=[^\n]*/)[0];
 const wfVis=new Function("P","paneVis",src+";return wfVis");
 const pv=m=>m==="ft4"; // FT4 widoczna (zakładka albo tablica)
 ok(wfVis(P,pv)(["ft8","ft4"]),"FT4 widoczna → rysuj");ok(!wfVis(P,m=>false)(["ft8","ft4"]),"niewidoczne → nie rysuj");
 ok(wfVis(P,undefined)("ft4")&&!wfVis(P,undefined)("ft8"),"bez paneVis → P.side");
 ok(wfVis(P,m=>m==="psk31")("psk31"),"PSK na tablicy → rysuj")}
console.log(fails?fails+" błędów":"OK");process.exit(fails?1:0);
