// SPDX-License-Identifier: GPL-3.0-only
// Ustawienia → Radio: widmo FTDX10 i FTDX101D z płytki na gnieździe ACC (accscope.go) – wybór płytki i portu.
(function(){
Object.assign(T.pl,{rdScA:"Płytka na gnieździe ACC (ESP32 / STM32 / RP2040)",accBoard:"Płytka i jej program",accPort:"Port USB płytki",accPick:"— wybierz port płytki —",
 scAcc:"Widmo z radia przez małą płytkę podłączoną do gniazda ACC z tyłu radia i do USB komputera. Tylko odbiór.",
 accH:"Jeśli płytka ma dwa gniazda USB, użyj tego z danymi (w ESP32-S3 opisane „USB”, nie „COM”). Uwaga: na pinie 8 gniazda ACC jest 13,8 V, a piny 9 i 10 włączają nadawanie – nie podłączaj ich. Kabel wykonujesz na własną odpowiedzialność; opis w instrukcji, rozdział 12.8."});
Object.assign(T.en,{rdScA:"Board on the ACC socket (ESP32 / STM32 / RP2040)",accBoard:"Board and its firmware",accPort:"USB port of the board",accPick:"— choose the board's port —",
 scAcc:"Spectrum from the radio through a small board connected to the ACC socket on the rear panel and to the computer's USB. Receive only.",
 accH:"If the board has two USB sockets, use the data one (marked “USB” on an ESP32-S3, not “COM”). Warning: pin 8 of the ACC socket carries 13.8 V, and pins 9 and 10 key the transmitter – do not connect them. You build the cable at your own risk; see chapter 12.8 of the manual."});
const RADIOS=["ftdx10","ftdx101d"];let ports=[],want="";
// accPorts: porty do wyboru – bez portów radia (CP210x = USB 10C4), zapisany port zostaje na liście także bez płytki
function accPorts(list,saved){const o=(list||[]).filter(p=>!/USB 10C4:/i.test(p.desc||""));
  if(saved&&!o.some(p=>p.name===saved))o.push({name:saved,desc:""});return o}
function draw(){const s=$("rdAccPort"),v=want;s.innerHTML="";const add=(val,t)=>{const o=document.createElement("option");o.value=val;o.textContent=t;s.appendChild(o)};
  add("",lx("accPick"));accPorts(ports,v).forEach(p=>add(p.name,p.name+(p.desc?" – "+p.desc:"")));s.value=v}
window.accUI={ok:id=>RADIOS.includes(id),ports:accPorts,
  fill(a){a=a||{};$("rdAccBoard").value=a.board||"mm5agm";want=a.port||"";draw()},
  get:()=>({board:$("rdAccBoard").value,port:$("rdAccPort").value}),
  setPorts(p){ports=p||[];draw()}};
$("rdAccPort").addEventListener("change",()=>{want=$("rdAccPort").value});
$("rdAccRef").onclick=()=>send({cmd:"ports"});
(window.langHooks=window.langHooks||[]).push(draw);
})();
