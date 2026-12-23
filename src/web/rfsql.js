// SPDX-License-Identifier: GPL-3.0-only
// RF GAIN / SQL radia (3.2.0) – 19.12 (decyzja Tomka): JEDEN suwak „RF/SQL” na całą szerokość w panelu Odbiornik.
// W wielu radiach to jedna gałka (FT-710: menu RF/SQL VR = RF / SQL / SQL tylko w FM), a programu nie obchodzi menu:
// suwak idzie za tym, co ostatnio zmieniło się w radiu (RG0 albo SQ0 z odpytywania), i ustawia to samo. Na start RF.
// Do radia kanon FT-710: RG0 000–255, SQ0 000–100 (sterownik przelicza na zakres radia). Pokazuje się, gdy radio poda wartość.
// Wspólne z afgain.js (ładowany wcześniej): rfPct, rfRaw, lvl3, rfVis.
"use strict";
if(typeof T!=="undefined"){
  Object.assign(T.pl,{rsqT:"Gałka RF/SQL radia: suwak idzie za tym, czym kręcisz w radiu (RF Gain albo SQL – zależnie od menu radia), i ustawia to samo."});
  Object.assign(T.en,{rsqT:"Radio RF/SQL knob: the slider follows what you turn on the radio (RF Gain or SQL – depending on the radio menu) and sets the same."});
  Object.assign(T.pl,{"arfT": "Auto RF Gain: kliknij na wolnej częstotliwości (sam szum). Program skręca RF Gain, aż S-metr w spoczynku zacznie rosnąć (do ok. 20 s). Ponowne kliknięcie przywraca poprzednie ustawienie.", "arf_ok": "Auto RF Gain ustawione:", "arf_err_st": "Auto RF Gain działa w SSB, CW i AM na odbiorniku MAIN – bez nadawania, włączonego modułu emisji i sweepu.", "arf_err_sql": "Auto RF Gain: najpierw ustaw SQL na 0.", "arf_err_sig": "Auto RF Gain: słychać silny sygnał – kliknij na wolnej częstotliwości.", "arf_err_flat": "Auto RF Gain: S-metr nie reaguje na RF Gain – wraca poprzednie ustawienie.", "arf_err_stop": "Auto RF Gain przerwane."});
  Object.assign(T.en,{"arfT": "Auto RF Gain: click on a clear frequency (noise only). The program lowers RF Gain until the resting S-meter starts to rise (up to about 20 s). Click again to restore the previous setting.", "arf_ok": "Auto RF Gain set:", "arf_err_st": "Auto RF Gain works in SSB, CW and AM on the MAIN receiver – not while transmitting, with a mode module on or during a sweep.", "arf_err_sql": "Auto RF Gain: set SQL to 0 first.", "arf_err_sig": "Auto RF Gain: strong signal present – click on a clear frequency.", "arf_err_flat": "Auto RF Gain: the S-meter does not react to RF Gain – previous setting restored.", "arf_err_stop": "Auto RF Gain interrupted."});
}
// rsqPick: która gałka jest „w ręku” – poprzednie i obecne odczyty {rg, sq} (NaN = brak), last = "RG" | "SQ"
function rsqPick(prev,cur,last){
  const ch=k=>!isNaN(cur[k])&&!isNaN(prev[k])&&cur[k]!==prev[k];
  if(ch("sq")&&!ch("rg"))return "SQ";
  if(ch("rg"))return "RG";
  if(isNaN(cur.rg)&&!isNaN(cur.sq))return "SQ"; // radio bez RF GAIN
  return last||"RG";
}
let rsqLast="RG",rsqPrev={rg:NaN,sq:NaN};
if(typeof slider==="function")
  slider("xRsq",v=>rsqLast==="SQ"?"SQ0"+lvl3(Math.min(Math.max(v,0),100))+";":"RG0"+lvl3(rfRaw(v))+";");
// Auto RF Gain (23.12): podpis suwaka jest przyciskiem – klik ustawia RF do poziomu szumu, ponowny przywraca (autorf.go).
// arfLabel: stan z programu (brak = wyłączone, busy = mierzy) → napis i podświetlenie
const arfLabel=a=>a?{t:a.busy?"AUTO…":"AUTO",on:true}:{t:"RF/SQL",on:false};
function arfShow(a){const b=document.getElementById("rsqLbl"),l=arfLabel(a);if(b){b.textContent=l.t;b.classList.toggle("on",l.on)}}
if(typeof slider==="function")$("rsqLbl").onclick=()=>{if(!canTune()){showToast(L().cat_needed,true);return}send({cmd:"autoRF"})};
// rfsqlUpd: odpowiedzi radia (x.RG0 = "RG0nnn", x.SQ0 = "SQ0nnn") → jeden suwak (%)
function rfsqlUpd(x,setR,arf){
  const cur={rg:parseInt((x.RG0||"").slice(3),10),sq:parseInt((x.SQ0||"").slice(3),10)};
  rsqLast=rsqPick(rsqPrev,cur,rsqLast);rsqPrev=cur;
  rfVis("rxRS",!isNaN(cur.rg)||!isNaN(cur.sq));
  arfShow(arf);
  const v=rsqLast==="SQ"?cur.sq:(isNaN(cur.rg)?NaN:rfPct(cur.rg));
  if(!isNaN(v))setR("xRsq",v);
}
if(typeof module!=="undefined")module.exports={rsqPick,rfsqlUpd,arfLabel};
