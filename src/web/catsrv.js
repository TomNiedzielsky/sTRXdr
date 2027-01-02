// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: serwer CAT (catsrv.go) – włącznik i port na dole zakładki Ustawienia → CAT, stan (działa / połączone
// programy / błąd portu). Pod nim tak samo port dla HRD Logbook (hrdsrv.go), 127.0.0.1:7809.
// Inne programy (JTDX, WSJT-X, Log4OM) wybierają radio „Hamlib NET rigctl”, 127.0.0.1:4532.
(function(){
Object.assign(T.pl,{csH:"Serwer CAT dla innych programów",csOn:"Włącz serwer CAT (Hamlib NET rigctl)",csPort:"Port TCP",
  csHint:"JTDX, WSJT-X, Log4OM i inne: radio „Hamlib NET rigctl”, adres 127.0.0.1:4532, PTT: CAT. Program steruje radiem przez sTRXdr – widmo zostaje. Nadawanie musi być włączone w Ustawienia → Nadawanie. Tylko ten komputer.",
  csRun:"Działa: 127.0.0.1:{p} · połączone programy: {n}",csErr:"Nie mogę otworzyć portu {p} (zajęty przez inny program, np. rigctld): {e}",
  csNoCat:"radio NIE jest połączone: kliknij „Połącz CAT” u góry"});
Object.assign(T.en,{csH:"CAT server for other programs",csOn:"Enable CAT server (Hamlib NET rigctl)",csPort:"TCP port",
  csHint:"JTDX, WSJT-X, Log4OM and others: radio “Hamlib NET rigctl”, address 127.0.0.1:4532, PTT: CAT. The program controls the radio through sTRXdr – the spectrum stays. Transmit must be enabled in Settings → Transmit. This computer only.",
  csRun:"Running: 127.0.0.1:{p} · connected programs: {n}",csErr:"Cannot open port {p} (used by another program, e.g. rigctld): {e}",
  csNoCat:"the radio is NOT connected: click “Connect CAT” at the top"});
Object.assign(T.pl,{hrdH:"Ham Radio Deluxe Logbook",hrdOn:"Włącz port dla HRD Logbook",
  hrdHint:"Zamknij HRD Rig Control i uruchom HRD Logbook (adres localhost, port 7809). Logbook pokaże częstotliwość i emisję, a klik w spot przestroi radio. Przez ten port nie da się nadawać. Tylko ten komputer.",
  hrdErr:"Nie mogę otworzyć portu {p} (zamknij HRD Rig Control): {e}"});
Object.assign(T.en,{hrdH:"Ham Radio Deluxe Logbook",hrdOn:"Enable the port for HRD Logbook",
  hrdHint:"Close HRD Rig Control and start HRD Logbook (address localhost, port 7809). Logbook shows the frequency and mode, and a clicked spot tunes the radio. This port cannot transmit. This computer only.",
  hrdErr:"Cannot open port {p} (close HRD Rig Control): {e}"});
// jeden serwer: początek nazw pól, polecenie, klucz w ustawieniach i w stanie, domyślny port
[["cs","catSrvCfg","catSrv",4532],["hrd","hrdCfg","hrd",7809]].forEach(([id,cmd,key,def])=>{
const on=$(id+"On"),port=$(id+"Port"),st=$(id+"St");
const send1=()=>{const p=parseInt(port.value,10);send({cmd,catSrv:{on:on.checked,port:p>0&&p<65536?p:def}})};
on.onchange=send1;port.onchange=send1;
const om=window.onMsg;window.onMsg=m=>{om&&om(m);const c=m.type==="config"&&m.config&&m.config[key];if(!c)return;
  on.checked=!!c.on;if(document.activeElement!==port)port.value=c.port||def;if(!c.on)st.textContent=""};
const os=window.onStatus;window.onStatus=m=>{os&&os(m);const c=m[key],cat=m.cat&&m.cat.connected; // bez radia inny program dostaje częstotliwość 0 i wygląda na niepołączony (Scott 2.01.2027)
  st.textContent=!c?"":c.err?lx(id+"Err").replace("{p}",c.port).replace("{e}",c.err):lx("csRun").replace("{p}",c.port).replace("{n}",c.clients)+(cat?"":" · "+lx("csNoCat"));
  st.classList.toggle("bad",!!(c&&(c.err||!cat)))};
});
})();
