// SPDX-License-Identifier: GPL-3.0-only
// 2.2.1 (t646u): Wersja → „Sprawdź aktualizacje”: jeden klik – sprawdzenie latest.json na https://strxdr.netlify.app,
// przy nowszej wersji od razu pobranie instalatora (pasek postępu), uruchomienie go i zamknięcie programu (updater.go).
(function(){
Object.assign(T.pl,{updBtn:"Sprawdź aktualizacje",updChk:"Sprawdzam…",updLatest:"Masz najnowszą wersję ({v}).",updNew:"Nowa wersja {v} – pobieram instalator…",
  updDl:"Pobieranie",updRun:"Uruchamianie instalatora… program za chwilę się zamknie.",updGone:"Program zamknięty – dokończ instalację w oknie instalatora.",
  updE_tx:"Radio nadaje – zakończ nadawanie i spróbuj ponownie.",updE_net:"Brak połączenia ze stroną programu (strxdr.netlify.app).",updE_bad:"Zły plik informacji o wersji na stronie programu.",updE_trust:"Niezaufany adres instalatora – aktualizacja przerwana.",updE_busy:"Pobieranie już trwa.",updE_dl:"Nie udało się pobrać instalatora.",updE_run:"Nie udało się uruchomić instalatora – program działa dalej.",updErr:"Aktualizacja nieudana:",updLocal:"Aktualizację można uruchomić tylko na komputerze z programem.",updNotes:"Zmiany:",
  updT:"Sprawdza stronę strxdr.netlify.app; gdy jest nowsza wersja, pobiera instalator, uruchamia go i zamyka program (nie w trakcie nadawania)."});
Object.assign(T.en,{updBtn:"Check for updates",updChk:"Checking…",updLatest:"You have the latest version ({v}).",updNew:"New version {v} – downloading the installer…",
  updDl:"Downloading",updRun:"Starting the installer… the program will close in a moment.",updGone:"Program closed – finish the installation in the installer window.",
  updE_tx:"The radio is transmitting – stop transmitting and try again.",updE_net:"No connection to the program website (strxdr.netlify.app).",updE_bad:"Invalid version file on the program website.",updE_trust:"Untrusted installer address – update stopped.",updE_busy:"Download already in progress.",updE_dl:"Could not download the installer.",updE_run:"Could not start the installer – the program keeps running.",updErr:"Update failed:",updLocal:"The update can only be started on the computer running the program.",updNotes:"Changes:",
  updT:"Checks strxdr.netlify.app; when a newer version exists it downloads the installer, starts it and closes the program (not while transmitting)."});
Object.assign(T.pl,{updAutoL:"Sprawdzaj przy starcie",updAsk:"Jest wersja {v} – zainstalować?",updYes:"Tak",updLater:"Później",updSkip:"Pomiń tę wersję"});
Object.assign(T.en,{updAutoL:"Check at startup",updAsk:"Version {v} is available – install?",updYes:"Yes",updLater:"Later",updSkip:"Skip this version"});
const U={poll:0,launching:false};
const say=(t,bad)=>{$("updSt").textContent=t;$("updSt").classList.toggle("bad",!!bad)};
function show(s){$("updBtn").disabled=!!s.busy;
  if(s.notes&&s.latest&&s.latest!==s.current){$("updNotes").hidden=false;$("updNotes").textContent=lx("updNotes")+" "+s.notes}
  const p=$("updProg");p.hidden=!(s.busy&&s.phase==="downloading");
  if(!p.hidden){const pc=s.total>0?Math.round(100*s.done/s.total):0;$("updProgI").style.width=pc+"%";$("updProgT").textContent=lx("updDl")+" "+pc+"% ("+(s.done/1048576).toFixed(1)+" MB)"}
  if(s.phase==="launching"){U.launching=true;say(lx("updRun"))}
  else if(s.err)say(errText(s),true)}
// błąd z kodem serwera (updater.go) po polsku/angielsku; numer HTTP jako szczegół
function errText(s){const k="updE_"+(s.code||""),h=/HTTP \d+/.exec(s.err||"");return (typeof L()[k]==="string"?lx(k):lx("updErr")+" "+s.err)+(h?" ("+h[0]+")":"")}
async function poll(){clearTimeout(U.poll);let s;
  try{s=await (await fetch("/api/update/status",{cache:"no-store"})).json()}catch(e){if(U.launching){say(lx("updGone"));$("updProg").hidden=true}else U.poll=setTimeout(poll,1000);return}
  show(s);if(s.busy||s.phase)U.poll=setTimeout(poll,500)}
async function run(q){say(lx("updChk"));$("updNotes").hidden=true;
  let s;try{const r=await fetch("/api/update/install"+q,{method:"POST"});if(r.status===403){say(lx("updLocal"),true);return}s=await r.json()}catch(e){say(lx("updErr")+" "+e.message,true);return}
  if(s.err){show(s);return}
  if(!s.newer){say(lx("updLatest").replace("{v}",s.current||""));return}
  say(lx("updNew").replace("{v}",s.latest));show(s);poll()}
$("updBtn").onclick=()=>run("");window.Upd={run,say,errText}; // Upd: wspólne z wersją z poprawkami (updfix.js)
// 3.0.3 (t994u/t995u): ciche sprawdzenie kilka sekund po starcie (offline / zdalnie = bez komunikatu); „Tak” = ta sama
// ścieżka co „Sprawdź aktualizacje” (pobranie, instalator, zamknięcie; nadawanie blokuje)
$("updAuto").checked=P.updAuto!==false;$("updAuto").onchange=()=>{P.updAuto=$("updAuto").checked;save()};
setTimeout(async()=>{if(P.updAuto===false)return;let s;try{const r=await fetch("/api/update/check",{method:"POST"});if(!r.ok)return;s=await r.json()}catch(e){return}
  if(s.err||!s.newer)return;
  UpdAsk.ask(s.latest,{ask:lx("updAsk"),yes:lx("updYes"),later:lx("updLater"),skip:lx("updSkip")},()=>{$("modal").classList.add("on");const b=document.querySelector('#setTabs [data-v="ver"]');if(b)b.click();$("updBtn").click()})},5000);
})();
if(typeof applyLang==="function")applyLang();
