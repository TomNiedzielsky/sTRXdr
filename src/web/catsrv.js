// SPDX-License-Identifier: GPL-3.0-only
// 3.2.0: serwer CAT (catsrv.go) – włącznik i port na dole zakładki Ustawienia → CAT, stan (działa / połączone
// programy / błąd portu). Inne programy (JTDX, WSJT-X, Log4OM) wybierają radio „Hamlib NET rigctl”, 127.0.0.1:4532.
(function(){
Object.assign(T.pl,{csH:"Serwer CAT dla innych programów",csOn:"Włącz serwer CAT (Hamlib NET rigctl)",csPort:"Port TCP",
  csHint:"JTDX, WSJT-X, Log4OM i inne: radio „Hamlib NET rigctl”, adres 127.0.0.1:4532, PTT: CAT. Program steruje radiem przez sTRXdr – widmo zostaje. Nadawanie musi być włączone w Ustawienia → Nadawanie. Tylko ten komputer.",
  csRun:"Działa: 127.0.0.1:{p} · połączone programy: {n}",csErr:"Nie mogę otworzyć portu {p} (zajęty przez inny program, np. rigctld): {e}"});
Object.assign(T.en,{csH:"CAT server for other programs",csOn:"Enable CAT server (Hamlib NET rigctl)",csPort:"TCP port",
  csHint:"JTDX, WSJT-X, Log4OM and others: radio “Hamlib NET rigctl”, address 127.0.0.1:4532, PTT: CAT. The program controls the radio through sTRXdr – the spectrum stays. Transmit must be enabled in Settings → Transmit. This computer only.",
  csRun:"Running: 127.0.0.1:{p} · connected programs: {n}",csErr:"Cannot open port {p} (used by another program, e.g. rigctld): {e}"});
const on=$("csOn"),port=$("csPort"),st=$("csSt");
const send1=()=>{const p=parseInt(port.value,10);send({cmd:"catSrvCfg",catSrv:{on:on.checked,port:p>0&&p<65536?p:4532}})};
on.onchange=send1;port.onchange=send1;
const om=window.onMsg;window.onMsg=m=>{om&&om(m);if(m.type!=="config"||!m.config||!m.config.catSrv)return;const c=m.config.catSrv;
  on.checked=!!c.on;if(document.activeElement!==port)port.value=c.port||4532;if(!c.on)st.textContent=""};
const os=window.onStatus;window.onStatus=m=>{os&&os(m);const c=m.catSrv;
  st.textContent=!c?"":c.err?lx("csErr").replace("{p}",c.port).replace("{e}",c.err):lx("csRun").replace("{p}",c.port).replace("{n}",c.clients);
  st.classList.toggle("bad",!!(c&&c.err))};
})();
