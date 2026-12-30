// SPDX-License-Identifier: GPL-3.0-only
// Ustawienia → Wersja → „Sprawdź wersję z poprawkami” (między wydaniami publicznymi; prośba Tomka 30.12): tylko po kliknięciu;
// najpierw numer i zmiany, dopiero po OK pobranie i instalacja (Upd.run z update.js, serwer: updfix.go). Obok wersja publiczna. Test: testdata/updfix_test.js.
"use strict";
Object.assign(T.pl,{ufBtn:"Sprawdź wersję z poprawkami",ufT:"Najnowsze poprawki, zanim trafią do wersji publicznej. Program sam tej wersji nie proponuje.",ufNone:"Nie ma teraz wersji z poprawkami.",ufOld:"Masz już najnowsze poprawki ({v}).",
  ufAsk:"Jest wersja {v} z najnowszymi poprawkami:\n\n{n}\n\nPobrać i zainstalować?",ufBack:"Wersja publiczna",ufBackT:"Otwiera stronę programu ze zwykłą wersją. Możesz ją zainstalować w każdej chwili; ustawienia zostają.",updE_netf:"Brak połączenia z GitHubem."});
Object.assign(T.en,{ufBtn:"Check for a version with fixes",ufT:"The latest fixes before they reach the public version. The program does not offer this version by itself.",ufNone:"There is no version with fixes right now.",ufOld:"You already have the latest fixes ({v}).",
  ufAsk:"Version {v} with the latest fixes is available:\n\n{n}\n\nDownload and install it?",ufBack:"Public version",ufBackT:"Opens the program website with the regular version. You can install it at any time; your settings stay.",updE_netf:"No connection to GitHub."});
$("ufBtn").onclick=async()=>{Upd.say(lx("updChk"));let s;
  try{const r=await fetch("/api/update/check?fix=1",{method:"POST"});if(r.status===403){Upd.say(lx("updLocal"),true);return}s=await r.json()}catch(e){Upd.say(lx("updErr")+" "+e.message,true);return}
  if(s.code==="nofix"){Upd.say(lx("ufNone"));return}
  if(s.err){Upd.say(Upd.errText(s),true);return}
  if(!s.newer){Upd.say(lx("ufOld").replace("{v}",s.current||""));return}
  Upd.say("");askYes(lx("ufAsk").replace("{v}",()=>s.latest).replace("{n}",()=>s.notes||"").replace(/\n{3,}/g,"\n\n"),()=>Upd.run("?fix=1"))};
if(typeof applyLang==="function")applyLang();
