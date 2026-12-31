// SPDX-License-Identifier: GPL-3.0-only
// Wodospad FT8/FT4 na miejscu dużego wodospadu (prośba Tomka 31.12; wcześniej próbowaliśmy osobnego okna): ⇤ w nagłówku listy przenosi
// płótno #ft8Wf z zakładki do #wfWrap – górny wykres zostaje, a w zakładce miejsce po wodospadzie zajmuje lista łączności.
// Duży wodospad jest tylko zasłonięty; wraca po ponownym kliknięciu, po wyłączeniu modułu i gdy widmo jest ukryte lub odczepione.
// Widmo 3D jest na ten czas wyłączone (body.ftBig w spec3d.js) i wraca razem z wodospadem.
// Wybór pamięta P.ftBig: przy następnym włączeniu FT8/FT4 wodospad sam wchodzi na to miejsce. Test: testdata/ftbig_test.js.
"use strict";
// ftBigOn: want = wybór użytkownika, act = moduł włączony, peek = kliknięte przy wyłączonym module i widać zakładkę FT8/FT4,
// gone = widma nie ma w głównym oknie
function ftBigOn(want,act,peek,gone){return !!want&&!!(act||peek)&&!gone}
if(typeof module!=="undefined")module.exports={ftBigOn};
else{
  Object.assign(T.pl,{ftBigT:"Wodospad FT8/FT4 na miejscu dużego wodospadu: widać dłuższy czas, a tutaj mieści się więcej łączności. Górny wykres zostaje. Ponowne kliknięcie przywraca."});
  Object.assign(T.en,{ftBigT:"FT8/FT4 waterfall in place of the big waterfall: a longer time is visible, and more messages fit here. The top graph stays. Click again to restore."});
  const b=$("ftBigB"),x=document.createElement("button"),cv=$("ft8Wf"),cl=document.body.classList;let on=false,peek=false;
  const act=()=>typeof v1!=="undefined"&&isFT(v1.active);
  x.className="btn sm";x.id="ftBigX";x.textContent="⇥";x.dataset.ti="ftBigT";
  const show=()=>{if(act()||!wfVis(["ft8","ft4"]))peek=false;
    const gone=cl.contains("specOut")||cl.contains("specHid"),v=ftBigOn(P.ftBig,act(),peek,gone);
    b.style.display=gone?"none":"";b.classList.toggle("on",v);if(v===on)return;on=v;
    cl.toggle("ftBig",v);
    if(v)$("wfWrap").append(cv,x);else{b.parentElement.before(cv);x.remove()}
    if(window.S3D){if(!v)S3D.clear();S3D.apply()}}; // 3D na ten czas wyłączone; po powrocie zaczyna od nowa (bez dziury w czasie)
  b.onclick=x.onclick=e=>{e.currentTarget.blur();P.ftBig=!on;peek=!on&&!act();save();show()};
  if(MODV)b.style.display="none";else{setInterval(show,250);show()}
}
