// SPDX-License-Identifier: GPL-3.0-only
// 2.0.1: filtr "śmieci" PSK31 – linie z losowych znaków (szum zdekodowany jako varicode) są szare/ukrywane.
(function(g){
const OKCH=/^[A-Za-z0-9 .,\/?'\-:=+@()!*"#&;%]$/;
const CALL=/^\d?[A-Z]{1,2}\d{1,2}[A-Z]{1,4}(\/[A-Z0-9]{1,4})?$/i;
const SHORT=new Set(["DE","K","KN","R","SK","TU","OM","ES","HW","FB","RX","TX","73","88","QTH","RST","UR","PSE","AGN","BK","CQ","QSL","NAME","NAME?","TNX","GL","GM","GA","GE","CUL","PWR","ANT","WX","HI","IS","MY","IN","IT","TO","ME","BE","ON","OF","I","A","AM","AS","AT","BY","IF","NO","OR","SO","UP","US","WE","UT"]);
// true = linia wygląda na losowe znaki (szum)
function pskGarbage(line){
  const s=String(line||"").replace(/[\r\n]+/g," ").trim();
  if(!s)return false;
  if(s.length<3)return !/^\d+$/.test(s)&&!SHORT.has(s.toUpperCase());
  let bad=0;for(const ch of s)if(!OKCH.test(ch))bad++;
  if(bad/s.length>0.12)return true;
  const pun=s.replace(/[A-Za-z0-9 ]/g,"").length;
  if(pun/s.length>0.3)return true;
  // same e/t/i/spacje (typowy zdekodowany szum): bez cyfr i bez żadnego sensownego słowa
  if(/^[eEtTiI ]+$/.test(s)&&!/\b(IT|TI|TIE|TEE|IE)\b/i.test(s))return true;
  const words=s.split(/\s+/).filter(Boolean);
  let good=0,badw=0;
  for(const w0 of words){const w=w0.replace(/^[^A-Za-z0-9]+|[^A-Za-z0-9?\/]+$/g,"");if(!w){badw++;continue}
    if(CALL.test(w)||SHORT.has(w.toUpperCase())||/^\d+$/.test(w)){good++;continue}
    const letters=w.replace(/[^A-Za-z]/g,"");
    const vow=/[AEIOUYaeiouy]/.test(letters);
    // zmiany wielkości liter w środku słowa (aBxQ) = losowe
    let alt=0;for(let i=1;i<letters.length;i++){const a=letters[i-1],b=letters[i];if((a===a.toLowerCase())!==(b===b.toLowerCase())&&!(i===1))alt++}
    const mixedDigit=/[A-Za-z]/.test(w)&&/\d/.test(w)&&!CALL.test(w);
    if(alt>=3)badw+=2;else if((!vow&&letters.length>=3)||alt>=2||mixedDigit)badw++;else good++}
  return badw>good;
}
// 2.0.4: czy z tekstu robić dymek – min. 3 znaki, choć jedno „słowo” (2+ litery/cyfry), tylko drukowalne ASCII, nie śmieci
function pskSensible(t){const s=String(t||"").trim();if(/[^\x20-\x7e]/.test(s))return false;
  return s.replace(/\s/g,"").length>=3&&/[A-Za-z0-9]{2,}/.test(s)&&!pskGarbage(s)}
g.pskGarbage=pskGarbage;g.pskSensible=pskSensible;
if(typeof module!=="undefined")module.exports={pskGarbage,pskSensible};
})(typeof window!=="undefined"?window:globalThis);
