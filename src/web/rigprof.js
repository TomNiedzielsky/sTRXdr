// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr 3.2.0: profile radiostacji – lista na dole Ustawienia → Radio (Przełącz / Zapisz jako / 🗑)
// i szybki wybór na górnym pasku obok CAT (widoczny dopiero przy 2+ profilach). Logika w rigprof.go.
(function(){
// rpLabel: tekst pozycji listy (nazwa · model · port)
function rpLabel(p){return [p.name,p.model,p.port].filter(Boolean).join(" · ")}
// rpQuick: szybki wybór na pasku tylko przy co najmniej dwóch profilach
function rpQuick(list){return Array.isArray(list)&&list.length>=2}
if(typeof module!=="undefined")module.exports={rpLabel,rpQuick};
if(typeof window==="undefined")return;

Object.assign(T.pl,{rpT:"Profile radiostacji",rpH:"Masz kilka radiostacji? Ustaw radio, port CAT i widmo, kliknij „Zapisz jako profil” i nadaj nazwę. Potem tak samo następne radio. Przełączasz z listy tutaj albo na górnym pasku obok CAT (pokazuje się przy dwóch profilach). Profil pamięta: radio, CI-V, widmo/SDR, Hamlib, port i prędkość CAT, port CW, RIG/ANT/PWR. Zmiany zrobione w profilu w użyciu zapisują się same przy przełączeniu.",
 rpUse:"Przełącz",rpSaveAs:"Zapisz jako profil",rpDel:"Usuń profil",rpNone:"— brak profili —",rpAsk:"Nazwa profilu (np. FT-710 dom):",rpDelQ:"Usunąć profil „{p}”? Ustawienia radia zostaną bez zmian.",
 rpSwQ:"Przełączyć na „{p}”? CAT połączy się z tym radiem.",rpQuickTip:"Profil radiostacji – wybierz, żeby przełączyć radio",
 rp_save_ok:"Profil zapisany:",rp_use_ok:"Profil radiostacji:",rp_del_ok:"Profil usunięty:",rp_name_err:"Podaj nazwę profilu",rp_max_err:"Najwyżej 20 profili",
 rp_none_err:"Nie ma takiego profilu:",rp_tx_err:"Nie przełączam radia w trakcie nadawania",rp_mode_err:"Najpierw wyłącz moduł:"});
Object.assign(T.en,{rpT:"Radio profiles",rpH:"Several transceivers? Set up the radio, CAT port and spectrum, click “Save as profile” and name it. Then do the same for the next radio. Switch from the list here or on the top bar next to CAT (shown with two profiles). A profile keeps: radio, CI-V, spectrum/SDR, Hamlib, CAT port and speed, CW port, RIG/ANT/PWR. Changes made in the profile in use are saved automatically when you switch.",
 rpUse:"Switch",rpSaveAs:"Save as profile",rpDel:"Delete profile",rpNone:"— no profiles —",rpAsk:"Profile name (e.g. FT-710 home):",rpDelQ:"Delete profile “{p}”? Radio settings stay as they are.",
 rpSwQ:"Switch to “{p}”? CAT will connect to this radio.",rpQuickTip:"Radio profile – choose to switch the radio",
 rp_save_ok:"Profile saved:",rp_use_ok:"Radio profile:",rp_del_ok:"Profile deleted:",rp_name_err:"Enter a profile name",rp_max_err:"At most 20 profiles",
 rp_none_err:"No such profile:",rp_tx_err:"Not switching the radio while transmitting",rp_mode_err:"Turn off the module first:"});
const D=()=>L(), fp=(k,n)=>D()[k].split("{p}").join(n);
let list=[],cur="";
const sel=$("rpList"),quick=$("rpQuick");
function fill(){
  sel.innerHTML="";quick.innerHTML="";
  if(!list.length){const o=document.createElement("option");o.value="";o.textContent=D().rpNone;sel.appendChild(o)}
  list.forEach(p=>{[sel,quick].forEach(s=>{const o=document.createElement("option");o.value=p.name;o.textContent=s===quick?p.name:rpLabel(p);s.appendChild(o)})});
  sel.value=list.some(p=>p.name===cur)?cur:(list[0]?list[0].name:"");quick.value=cur;
  if(quick.value!==cur){const o=document.createElement("option");o.value="";o.textContent="—";quick.prepend(o);quick.value=""}
  quick.style.display=rpQuick(list)?"":"none";$("rpUse").disabled=$("rpDel").disabled=!list.length;
}
function use(n){if(!n||n===cur)return fill();if(!confirm(fp("rpSwQ",n))){fill();return}send({cmd:"rigProf",op:"use",name:n})}
$("rpUse").onclick=()=>use(sel.value);
quick.onchange=()=>use(quick.value);
$("rpSave").onclick=()=>{const n=prompt(D().rpAsk,cur||"");if(n&&n.trim())send({cmd:"rigProf",op:"save",name:n.trim()})};
$("rpDel").onclick=()=>{const n=sel.value;if(n&&confirm(fp("rpDelQ",n)))send({cmd:"rigProf",op:"del",name:n})};
const onMsg0=window.onMsg;
window.onMsg=m=>{onMsg0&&onMsg0(m);if(m.type==="config"&&m.config&&m.config.rigProfs){list=m.config.rigProfs;cur=m.config.rigProf||"";fill()}};
(window.langHooks=window.langHooks||[]).push(fill);
fill();
})();
