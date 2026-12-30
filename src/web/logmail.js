// SPDX-License-Identifier: GPL-3.0-only
// „Spakuj dziennik do wysłania” (Ustawienia → Diagnostyka): program otwiera folder z zaznaczonym plikiem ZIP (openSelected
// w openfolder.go), a tu otwiera się wiadomość do autora i podpowiedź. Załącznika strona dodać nie może (mailto tego nie umie).
// Test: testdata/logmail_test.js.
"use strict";
Object.assign(T.pl,{"lmH":"Dziennik jest gotowy","lmT":"Otworzył się folder z zaznaczonym plikiem {f} i nowa wiadomość e-mail. Przeciągnij plik do wiadomości, opisz problem i kliknij Wyślij.","lmN":"Jeśli wiadomość się nie otworzyła, wyślij plik na adres:","lmC":"Kopiuj adres","lmO":"Otwórz wiadomość","lmS":"dziennik","lmB":"Opisz problem: co kliknąłeś i co się stało, o której godzinie.","lmA":"Dołącz plik"});
Object.assign(T.en,{"lmH":"The log is ready","lmT":"A folder with the file {f} selected and a new e-mail have opened. Drag the file into the message, describe the problem and click Send.","lmN":"If the message did not open, send the file to:","lmC":"Copy address","lmO":"Open message","lmS":"log","lmB":"Describe the problem: what you clicked, what happened and at what time.","lmA":"Attach the file"});
// logMailURL: adres mailto z tematem i treścią (m = odpowiedź programu: path, info)
function logMailURL(m){const f=m.path.split(/[\\/]/).pop();
  return "mailto:"+NEWS.mail+"?subject="+encodeURIComponent(m.info+" – "+lx("lmS"))+"&body="+encodeURIComponent([lx("lmB"),"","","",lx("lmA")+": "+f,m.info].join("\r\n"))}
function logMail(m){
  const old=document.getElementById("logMail");if(old)old.remove();
  const f=m.path.split(/[\\/]/).pop(),url=logMailURL(m),w=document.createElement("div");w.id="logMail";w.className="modal on";w.style.zIndex="90";
  w.innerHTML=`<div class="mbox" style="width:min(520px,92vw);height:auto;min-width:0;min-height:0;resize:none;display:block"><div class="mhead">${esc(lx("lmH"))}</div>`+
    `<p>${esc(lx("lmT")).replace("{f}",`<b dir="ltr" style="overflow-wrap:anywhere">${esc(f)}</b>`)}</p><p>${esc(lx("lmN"))} <b dir="ltr" style="user-select:text">${NEWS.mail}</b></p>`+
    `<div style="display:flex;flex-wrap:wrap;justify-content:flex-end;gap:8px;margin-top:10px"><button class="btn sm" data-a="copy">${esc(lx("lmC"))}</button><button class="btn sm" data-a="mail">${esc(lx("lmO"))}</button><button class="btn sm" data-a="ok">OK</button></div></div>`;
  w.addEventListener("click",e=>{const a=e.target.dataset.a;if(a==="ok")w.remove();else if(a==="mail")location.href=url;
    else if(a==="copy")navigator.clipboard.writeText(NEWS.mail).then(()=>{e.target.textContent=lx("copied")}).catch(()=>{})});
  document.body.appendChild(w);location.href=url;return w}
if(typeof module!=="undefined")module.exports={logMail,logMailURL};
