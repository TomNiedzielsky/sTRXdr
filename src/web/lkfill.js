// SPDX-License-Identifier: GPL-3.0-only
// 2.0.1: po wpisaniu znaku uzupełnij Imię i QTH z wyszukiwania (QRZ, a gdy brak – HamQTH) – tylko puste pola, nigdy nie nadpisuj.
(function(g){
const clean=s=>String(s==null?"":s).replace(/\s+/g," ").trim();
// st: {name,qth,nameAuto,qthAuto}; info: odpowiedź lookup; call: znak w polu. Zwraca nowy stan.
function lkAutofill(info,call,st){
  const r=Object.assign({},st);
  if(!info||!info.call||clean(info.call).toUpperCase()!==clean(call).toUpperCase())return r;
  if(!clean(r.name)&&clean(info.name)){r.name=clean(info.name);r.nameAuto=true}
  if(!clean(r.qth)&&clean(info.qth)){r.qth=clean(info.qth);r.qthAuto=true}
  return r}
// zmiana znaku: pola wypełnione automatycznie (a nie ręcznie) są czyszczone, ręcznie wpisanych nie ruszamy
function lkReset(st){const r=Object.assign({},st);if(r.nameAuto){r.name="";r.nameAuto=false}if(r.qthAuto){r.qth="";r.qthAuto=false}return r}
g.lkAutofill=lkAutofill;g.lkReset=lkReset;
if(typeof module!=="undefined")module.exports={lkAutofill,lkReset};
})(typeof window!=="undefined"?window:globalThis);
