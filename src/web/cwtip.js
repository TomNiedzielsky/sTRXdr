// SPDX-License-Identifier: GPL-3.0-only
// 1.0.8: znakowanie skrótów CW w dymkach rozmowy i tekst podpowiedzi (wspólne dla programu i testu).
function cwEsc(t){return String(t).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]))}
// tekst podpowiedzi: PL „TNX – dzięki (thanks)”, ENG „TNX – thanks”
function cwTipText(w,x,lang){if(!x)return "";const pl=x.pl||x.en||"",en=x.en||x.pl||"";
  return lang==="pl"?`${w} – ${pl}${x.en&&x.en!==pl?" ("+x.en+")":""}`:`${w} – ${en}`}
// HTML dymka: znaki wywoławcze jako .call, skróty jako <abbr data-tip="…"> (gdy włączone tłumaczenie)
// 1.0.9: kolory jak w konsoli CW – znak (.call), imię (.w-name), raport (.w-rst), prosign (.w-ps), kod Q (.w-q)
const CW_PS=new Set(["K","KN","BK","SK","AR","AS","BT","KA","VA","SN","HH","EE"]);
function cwMark(t,dict,lang,my,abbrOn){let prev="",prev2="";return cwEsc(t).replace(/[A-Z0-9?\/]+/g,w=>{
  const p1=prev,p2=prev2;prev2=prev;prev=w;
  if(w!==my&&/^[A-Z0-9]{1,3}[0-9][A-Z0-9]{0,3}[A-Z](\/[A-Z0-9]+)?$/.test(w)&&!dict[w])return `<span class="call" data-c="${w}">${w}</span>`;
  if((p1==="NAME"||p1==="OP"||((p1==="IS"||p1==="HR")&&(p2==="NAME"||p2==="OP")))&&/^[A-Z]{2,12}$/.test(w)&&!dict[w])return `<span class="w-name">${w}</span>`;
  const cls=/^[1-5][1-9N][1-9N]$/.test(w)?"w-rst":CW_PS.has(w)?"w-ps":/^Q[A-Z]{2}\??$/.test(w)?"w-q":"";
  const a=abbrOn!==false&&(dict[w]||dict[w.replace(/\?$/,"")]);
  if(a)return `<abbr${cls?` class="${cls}"`:""} data-tip="${cwEsc(cwTipText(w,a,lang))}">${w}</abbr>`;
  return cls?`<span class="${cls}">${w}</span>`:w})}
if(typeof module!=="undefined")module.exports={cwMark,cwTipText};
