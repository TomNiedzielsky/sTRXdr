// SPDX-License-Identifier: GPL-3.0-only
// Kopia ustawień programu (cfgcopy.go): „Zapisz na Pulpit” i „Wczytaj z pliku” na dole Ustawienia → Kopie. Wczytana kopia działa po ponownym uruchomieniu.
Object.assign(T.pl,{ccT:"Kopia ustawień programu",ccSave:"Zapisz na Pulpit",ccLoad:"Wczytaj z pliku",ccSaved:"Kopia ustawień zapisana:",ccH:"Radio, profile, wygląd, audio, pamięci i dane stacji w jednym pliku, np. na nowy komputer. Bez haseł, kodu PIN i bez zgody na nadawanie – te wpisujesz na każdym komputerze osobno. Log łączności ma własną kopię (zakładka LOG).",
  ccQ:"Wczytać kopię ustawień?",ccQD:"Zastąpi obecne ustawienia programu przy następnym uruchomieniu. Hasła i dostęp zdalny zostaną bez zmian. Obecne ustawienia zostaną zachowane w pliku sTRXdr-przed-wczytaniem.json.",ccDone:"Kopia przyjęta. Zamknij program i uruchom go ponownie."});
Object.assign(T.en,{ccT:"Program settings backup",ccSave:"Save to Desktop",ccLoad:"Load from file",ccSaved:"Settings backup saved:",ccH:"Radio, profiles, appearance, audio, memories and station data in one file, e.g. for a new computer. Without passwords, the PIN code and the transmit permission – enter those on each computer. The QSO log has its own backup (LOG tab).",
  ccQ:"Load the settings backup?",ccQD:"It replaces the current program settings at the next start. Passwords and remote access stay unchanged. The current settings are kept in sTRXdr-przed-wczytaniem.json.",ccDone:"Backup accepted. Close the program and start it again."});
{const box=document.querySelector("#sp-bk .form"),d=document.createElement("div");d.id="ccBox";
  d.innerHTML='<h4 data-i="ccT"></h4><div class="row"><button class="btn" id="ccSave" data-i="ccSave"></button> <button class="btn" id="ccLoad" data-i="ccLoad"></button><input type="file" id="ccFile" accept=".json" style="display:none"></div><p class="hint" data-i="ccH"></p>';
  box.appendChild(d);
  const post=async(u,body)=>{const r=await fetch("/api/cfgcopy/"+u,{method:"POST",body});if(!r.ok)throw new Error((await r.text()).trim());return r.json()};
  $("ccSave").onclick=async()=>{try{save();await new Promise(f=>setTimeout(f,1700));showToast(lx("ccSaved")+" "+(await post("zapisz")).plik)}catch(e){showToast(e.message,true)}}; // chwila, aż okno odeśle ostatnie zmiany do pliku
  $("ccLoad").onclick=()=>{$("ccFile").value="";$("ccFile").click()};
  $("ccFile").onchange=async e=>{const f=e.target.files[0];if(!f||!await confirmBox(lx("ccQ"),lx("ccQD")))return;
    try{await post("wczytaj",await f.text());showToast(lx("ccDone"))}catch(x){showToast(x.message,true)}}}
