// SPDX-License-Identifier: GPL-3.0-only
// Przycisk „Spot” przy logu (spotsend.go): wysyła do klastra znak z pola ZNAK i bieżącą częstotliwość. Zawsze pyta, bo spot widzi cały świat.
Object.assign(T.pl,{spB:"Spot",spTip:"Wyślij spot do klastra DX: znak z pola ZNAK i bieżąca częstotliwość (z pytaniem)",spNo:"Najpierw wpisz znak stacji.",spQ:"Wysłać spot do klastra? Zobaczą go stacje na całym świecie.\n{c}   {f} kHz\nKomentarz (może być pusty):",
  spot_ok:"Spot wysłany:",spot_err:"Spot nie wysłany:",spot_node:"Klaster odpowiedział:"});
Object.assign(T.en,{spB:"Spot",spTip:"Send a spot to the DX cluster: the call from the CALL field and the current frequency (asks first)",spNo:"Enter the station's callsign first.",spQ:"Send the spot to the cluster? Stations all over the world will see it.\n{c}   {f} kHz\nComment (may be empty):",
  spot_ok:"Spot sent:",spot_err:"Spot not sent:",spot_node:"The cluster replied:"});
if(!MODV){const b=document.createElement("button");b.className="btn";b.id="lgSpot";b.dataset.i="spB";b.dataset.ti="spTip";$("lgQrz").after(b);
  b.onclick=()=>{b.blur();const c=$("lgCall").value.trim().toUpperCase(),f=vfoHz(catState,0);
    if(!c){showToast(lx("spNo"),true);$("lgCall").focus();return}if(!f){showToast(lx("cat_needed"),true);return}
    askText(lx("spQ").replace("{c}",c).replace("{f}",(f/1000).toFixed(1)),spotNote(catState&&catState.md),t=>{if(t!==null)send({cmd:"spotSend",call:c,hz:f,value:t})})}}
// podpowiedź komentarza: emisja
function spotNote(md){return ({3:"CW",7:"CW",1:"SSB",2:"SSB",4:"FM",6:"RTTY",9:"RTTY"})[md]||""}
