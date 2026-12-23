// SPDX-License-Identifier: GPL-3.0-only
// Rotor (rotor.go): kierunek anteny, „Obróć”, obrót na korespondenta (krótka / długa droga) i STOP w dolnym pasku za „QRZ”,
// widoczne tylko po włączeniu w Ustawienia → CAT. Korespondent = znak z pola logu (wpisany albo kliknięty w Clusterze).
"use strict";
// rotDeg: wpisany kierunek → 0–359 albo null; rotLong: długa droga; rotText: stan → napis
const rotDeg=t=>{const s=String(t).trim().replace("°","");if(!/^\d{1,3}$/.test(s)||+s>360)return null;return +s%360};
const rotLong=az=>(az+180)%360;
const rotText=(r,no)=>!r.conn?no:r.az+"°"+(r.moving?" → "+r.goal+"°":"");
if(typeof module!=="undefined")module.exports={rotDeg,rotLong,rotText};
else (function(){
Object.assign(T.pl,{"rotL": "Rotor", "rotH": "Rotor antenowy (Hamlib rotctld)", "rotOn": "Pokaż rotor w dolnym pasku i połącz", "rotAddr": "Adres rotctld", "rotLim": "Granice obrotu (°) od – do", "rotHint": "Najpierw uruchom rotctld z pakietu Hamlib dla swojego sterownika. Granice wpisz takie, jakie ma rotor, np. 0–360, 0–450 albo -180–180. Program obraca antenę tylko po kliknięciu i nigdy przy nadawaniu.", "rotGo": "Obróć", "rotGoT": "Obróć antenę na wpisany kierunek", "rotAzT": "Kierunek w stopniach (0–359), Enter = obróć", "rotShort": "Obróć na korespondenta – krótka droga", "rotLong": "Obróć na korespondenta – długa droga", "rotStopT": "Zatrzymaj rotor", "rotNo": "brak połączenia", "rotOk": "Połączony", "rot_err_tx": "Rotor nie obraca się przy nadawaniu.", "rot_err_conn": "Rotor: brak połączenia z rotctld (Ustawienia → CAT).", "rot_err_lim": "Rotor: kierunek poza ustawionymi granicami.", "rot_err_set": "Rotor odrzucił polecenie:", "rot_err_stuck": "Rotor stoi przed celem – zatrzymany. Sprawdź antenę i sterownik.", "rot_err_stop": "Rotor: utracone połączenie – jeśli antena się obraca, zatrzymaj ją sterownikiem."});
Object.assign(T.en,{"rotL": "Rotator", "rotH": "Antenna rotator (Hamlib rotctld)", "rotOn": "Show the rotator in the bottom bar and connect", "rotAddr": "rotctld address", "rotLim": "Rotation limits (°) from – to", "rotHint": "First start rotctld from the Hamlib package for your controller. Enter the limits of your rotator, e.g. 0–360, 0–450 or -180–180. The program turns the antenna only after a click and never while transmitting.", "rotGo": "Turn", "rotGoT": "Turn the antenna to the entered bearing", "rotAzT": "Bearing in degrees (0–359), Enter = turn", "rotShort": "Turn to the station – short path", "rotLong": "Turn to the station – long path", "rotStopT": "Stop the rotator", "rotNo": "not connected", "rotOk": "Connected", "rot_err_tx": "The rotator does not turn while transmitting.", "rot_err_conn": "Rotator: no connection to rotctld (Settings → CAT).", "rot_err_lim": "Rotator: bearing outside the set limits.", "rot_err_set": "The rotator refused the command:", "rot_err_stuck": "The rotator stopped short of the target – halted. Check the antenna and controller.", "rot_err_stop": "Rotator: connection lost – if the antenna is turning, stop it with the controller."});
let key="",seen="",az=null; // korespondent, dla którego policzono azymut
const turn=n=>{if(n!=null)send({cmd:"rotorTurn",n})};
const link=window.rotLink={state:null,az:null,dx:null,min:0,max:360,turn}; // dla tarczy (rotdial.js)
const typed=()=>{const n=rotDeg($("rotAz").value);$("rotAz").classList.toggle("bad",n==null);turn(n)};
$("rotGo").onclick=typed;$("rotAz").addEventListener("keydown",e=>{if(e.key==="Enter"){e.preventDefault();e.stopPropagation();typed()}});
$("rotS").onclick=()=>turn(az);$("rotLg").onclick=()=>turn(az==null?null:rotLong(az));
$("rotStop").onclick=()=>send({cmd:"rotorStop"});
function showAz(a,near,dx){az=link.az=a;link.dx=dx||null;for(const [id,v] of [["rotS",a],["rotLg",a==null?null:rotLong(a)]]){const b=$(id);b.style.display=v==null?"none":"";b.textContent=v==null?"":(near?"~":"")+v+"°"+(id==="rotS"?" SP":" LP")}}
// znak ustalony dopiero, gdy nie zmienia się między dwoma stanami (0,5 s) – bez pytania po każdej literze
async function follow(){const c=($("lgCall").value||"").trim().toUpperCase(),g=c&&window.v1LkFields?v1LkFields(c).grid||"":"",k=c.length<3?"":c+"|"+g;
  if(k!==key)showAz(null);
  if(k!==seen||k===key){seen=k;if(!k)key="";return}
  key=k;try{const j=await(await fetch("/api/locate?call="+encodeURIComponent(c)+"&grid="+encodeURIComponent(g),{cache:"no-store"})).json();
    if(key===k)showAz(typeof j.az==="number"?j.az:null,j.dx&&j.dx.src==="cty",j.dx)}catch(e){}}
const os=window.onStatus;window.onStatus=m=>{os&&os(m);const r=m.rotor,st=$("rotSt");link.state=r||null;$("rotBox").style.display=r?"":"none";
  st.textContent=!r?"":r.conn?lx("rotOk")+": "+rotText(r,""):lx("rotNo")+(r.err?": "+r.err:"");st.classList.toggle("bad",!!r&&!r.conn);
  if(!r)return;$("rotNow").textContent=rotText(r,lx("rotNo"));$("rotStop").classList.toggle("on",r.moving);
  for(const id of ["rotGo","rotS","rotLg"])$(id).disabled=!r.conn;follow()};
{const f=window.onStatus;window.onStatus=m=>{f(m);window.rotDialDraw&&window.rotDialDraw()}}
// ustawienia
const cfg=()=>send({cmd:"rotorCfg",rotor:{on:$("rotOn").checked,addr:$("rotAddr").value,min:parseInt($("rotMin").value,10)||0,max:parseInt($("rotMax").value,10)||0}});
for(const id of ["rotOn","rotAddr","rotMin","rotMax"])$(id).onchange=cfg;
const om=window.onMsg;window.onMsg=m=>{om&&om(m);const c=m.type==="config"&&m.config&&m.config.rotor;if(!c)return;link.min=c.min;link.max=c.max;$("rotOn").checked=!!c.on;
  for(const [id,v] of [["rotAddr",c.addr],["rotMin",c.min],["rotMax",c.max]])if(document.activeElement!==$(id))$(id).value=v};
})();
