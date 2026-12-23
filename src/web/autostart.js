// SPDX-License-Identifier: GPL-3.0-only
// „Uruchamiaj razem z systemem” (autostart.go): przełącznik w Ustawienia → Wersja; stan zawsze z systemu, zdalnie ukryty.
Object.assign(T.pl,{asOpt:"Uruchamiaj razem z systemem",asT:"sTRXdr otworzy się sam po zalogowaniu do komputera",autostart_err:"Nie udało się zmienić uruchamiania z systemem"});
Object.assign(T.en,{asOpt:"Start with the system",asT:"sTRXdr opens by itself after you sign in to the computer",autostart_err:"Could not change starting with the system"});
$("asOpt").onchange=()=>send({cmd:"autostart",value:$("asOpt").checked?"on":"off"});
{const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type!=="config"||!m.config)return;const a=m.config.autostart;$("asRow").hidden=a===undefined;$("asOpt").checked=!!a}}
