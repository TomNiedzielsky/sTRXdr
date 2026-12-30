// SPDX-License-Identifier: GPL-3.0-only
// Nazwy i grupy krajów DXCC dla okna „Polowanie” (web/huntwin.js). Klucz = prefiks z cty.dat (jak w hunt.go).
// „ES” = kraj o kodzie ISO (nazwę w języku programu daje przeglądarka); „IC>ES” = nazwa z kodu IC, grupa Hiszpania;
// „ES:Baleary” = część Hiszpanii z polską nazwą (w innych językach nazwa angielska z cty.dat); „:Nazwa” = bez grupy.
// Test: testdata/hunt_test.js.
"use strict";
const HUNT_DX={"1A":":Zakon Maltański","1S":":Wyspy Spratly","3A":"MC","3B6":"MU:Agalega i St. Brandon","3B8":"MU","3B9":"MU:Rodrigues","3C":"GQ","3C0":"GQ:Annobón","3D2":"FJ","3D2/c":"FJ:Rafa Conway","3D2/r":"FJ:Rotuma","3DA":"SZ","3V":"TN","3W":"VN","3X":"GN","3Y/b":"BV>NO","3Y/p":"NO:Wyspa Piotra I",
"4J":"AZ","4L":"GE","4O":"ME","4S":"LK","4U1I":":ITU, Genewa","4U1U":":ONZ, Nowy Jork","4W":"TL","4X":"IL","5A":"LY","5B":"CY","5H":"TZ","5N":"NG","5R":"MG","5T":"MR","5U":"NE","5V":"TG","5W":"WS","5X":"UG","5Z":"KE","6W":"SN","6Y":"JM","7O":"YE","7P":"LS","7Q":"MW","7X":"DZ","8P":"BB","8Q":"MV","8R":"GY",
"9A":"HR","9G":"GH","9H":"MT","9J":"ZM","9K":"KW","9L":"SL","9M2":"MY:Malezja Zachodnia","9M6":"MY:Malezja Wschodnia","9N":"NP","9Q":"CD","9U":"BI","9V":"SG","9X":"RW","9Y":"TT","A2":"BW","A3":"TO","A4":"OM","A5":"BT","A6":"AE","A7":"QA","A9":"BH","AP":"PK","BS7":"CN:Rafa Scarborough","BV":"TW","BV9P":"TW:Wyspa Pratas","BY":"CN",
"C2":"NR","C3":"AD","C5":"GM","C6":"BS","C9":"MZ","CE":"CL","CE0X":"CL:San Félix i San Ambrosio","CE0Y":"CL:Wyspa Wielkanocna","CE0Z":"CL:Juan Fernández","CE9":"AQ","CM":"CU","CN":"MA","CP":"BO","CT":"PT","CT3":"PT:Madera","CU":"PT:Azory","CX":"UY","CY0":"CA:Wyspa Sable","CY9":"CA:Wyspa St. Paul","D2":"AO","D4":"CV","D6":"KM","DL":"DE","DU":"PH",
"E3":"ER","E4":"PS","E5/n":"CK:Wyspy Cooka Północne","E5/s":"CK:Wyspy Cooka Południowe","E6":"NU","E7":"BA","EA":"ES","EA6":"ES:Baleary","EA8":"IC>ES","EA9":"EA>ES","EI":"IE","EK":"AM","EL":"LR","EP":"IR","ER":"MD","ES":"EE","ET":"ET","EU":"BY","EX":"KG","EY":"TJ","EZ":"TM",
"F":"FR","FG":"GP>FR","FH":"YT>FR","FJ":"BL>FR","FK":"NC>FR","FK/c":"FR:Wyspy Chesterfield","FM":"MQ>FR","FO":"PF>FR","FO/a":"FR:Wyspy Australne","FO/c":"FR:Clipperton","FO/m":"FR:Markizy","FP":"PM>FR","FR":"RE>FR","FS":"MF>FR","FT/g":"FR:Wyspy Glorioso","FT/j":"FR:Juan de Nova, Europa","FT/t":"FR:Tromelin","FT/w":"FR:Wyspy Crozeta","FT/x":"FR:Kerguelen","FT/z":"FR:Amsterdam i St. Paul","FW":"WF>FR","FY":"GF>FR","TK":"FR:Korsyka",
"G":"GB:Anglia","GD":"IM>GB","GI":"GB:Irlandia Północna","GJ":"JE>GB","GM":"GB:Szkocja","GU":"GG>GB","GW":"GB:Walia","H4":"SB","H40":"SB:Temotu","HA":"HU","HB":"CH","HB0":"LI","HC":"EC","HC8":"EC:Galapagos","HH":"HT","HI":"DO","HK":"CO","HK0/a":"CO:San Andrés i Providencia","HK0/m":"CO:Malpelo","HL":"KR","HP":"PA","HR":"HN","HS":"TH","HV":"VA","HZ":"SA","I":"IT","IS":"IT:Sardynia",
"J2":"DJ","J3":"GD","J5":"GW","J6":"LC","J7":"DM","J8":"VC","JA":"JP","JD/m":"JP:Minami Torishima","JD/o":"JP:Ogasawara","JT":"MN","JW":"NO:Svalbard","JX":"NO:Jan Mayen","JY":"JO",
"K":"US","KG4":"US:Guantánamo","KH0":"MP>US","KH1":"US:Baker i Howland","KH2":"GU>US","KH3":"US:Johnston","KH4":"US:Midway","KH5":"US:Palmyra i Jarvis","KH6":"US:Hawaje","KH7K":"US:Kure","KH8":"AS>US","KH8/s":"US:Wyspa Swains","KH9":"US:Wake","KL":"US:Alaska","KP1":"US:Navassa","KP2":"VI>US","KP4":"PR>US","KP5":"US:Desecheo",
"LA":"NO","LU":"AR","LX":"LU","LY":"LT","LZ":"BG","OA":"PE","OD":"LB","OE":"AT","OH":"FI","OH0":"AX>FI","OJ0":"FI:Market Reef","OK":"CZ","OM":"SK","ON":"BE","OX":"GL>DK","OY":"FO>DK","OZ":"DK","P2":"PG","P4":"AW>NL","P5":"KP","PA":"NL","PJ2":"CW>NL","PJ4":"NL:Bonaire","PJ5":"NL:Saba i St. Eustatius","PJ7":"SX>NL",
"PY":"BR","PY0F":"BR:Fernando de Noronha","PY0S":"BR:St. Peter i St. Paul","PY0T":"BR:Trindade i Martim Vaz","PZ":"SR","R1FJ":"RU:Ziemia Franciszka Józefa","S0":"EH","S2":"BD","S5":"SI","S7":"SC","S9":"ST","SM":"SE","SP":"PL","ST":"SD","SU":"EG","SV":"GR","SV/a":"GR:Góra Athos","SV5":"GR:Dodekanez","SV9":"GR:Kreta",
"T2":"TV","T30":"KI:Kiribati Zachodnie","T31":"KI:Kiribati Środkowe","T32":"KI:Kiribati Wschodnie","T33":"KI:Banaba","T5":"SO","T7":"SM","T8":"PW","TA":"TR","TF":"IS","TG":"GT","TI":"CR","TI9":"CR:Wyspa Kokosowa","TJ":"CM","TL":"CF","TN":"CG","TR":"GA","TT":"TD","TU":"CI","TY":"BJ","TZ":"ML","UA":"RU:Rosja europejska","UA2":"RU:Kaliningrad","UA9":"RU:Rosja azjatycka","UK":"UZ","UN":"KZ","UR":"UA",
"V2":"AG","V3":"BZ","V4":"KN","V5":"NA","V6":"FM","V7":"MH","V8":"BN","VE":"CA","VK":"AU","VK0H":"AU:Wyspa Heard","VK0M":"AU:Wyspa Macquarie","VK9C":"CC>AU","VK9L":"AU:Lord Howe","VK9M":"AU:Rafa Mellish","VK9N":"NF>AU","VK9W":"AU:Wyspa Willis","VK9X":"CX>AU",
"VP2E":"AI>GB","VP2M":"MS>GB","VP2V":"VG>GB","VP5":"TC>GB","VP6":"PN>GB","VP6/d":"GB:Wyspa Ducie","VP8":"FK>GB","VP8/g":"GB:Georgia Południowa","VP8/h":"GB:Szetlandy Południowe","VP8/o":"GB:Orkady Południowe","VP8/s":"GB:Sandwich Południowy","VP9":"BM>GB","VQ9":"GB:Wyspy Czagos","ZB":"GI>GB","ZC4":"GB:Bazy brytyjskie na Cyprze","ZD7":"GB:Święta Helena","ZD8":"AC>GB","ZD9":"GB:Tristan da Cunha i Gough","ZF":"KY>GB",
"VR":"HK>CN","XX9":"MO>CN","VU":"IN","VU4":"IN:Andamany i Nikobary","VU7":"IN:Lakszadiwy","XE":"MX","XF4":"MX:Revillagigedo","XT":"BF","XU":"KH","XW":"LA","XZ":"MM","YA":"AF","YB":"ID","YI":"IQ","YJ":"VU","YK":"SY","YL":"LV","YN":"NI","YO":"RO","YS":"SV","YU":"RS","YV":"VE","YV0":"VE:Wyspa Aves",
"Z2":"ZW","Z3":"MK","Z6":"XK","Z8":"SS","ZA":"AL","ZK3":"TK>NZ","ZL":"NZ","ZL7":"NZ:Wyspy Chatham","ZL8":"NZ:Wyspy Kermadec","ZL9":"NZ:Wyspy Subantarktyczne","ZP":"PY","ZS":"ZA","ZS8":"ZA:Wyspy Księcia Edwarda i Marion"};
// jeden kraj → {p, g: kod grupy ("" = osobno), name, en, iso}
function hdEntry(p,en,lang,reg){
  const v=HUNT_DX[p]||":",a=v.indexOf(":"),b=v.indexOf(">");
  if(a>=0)return {p,g:v.slice(0,a),name:lang==="pl"&&v.slice(a+1)||en,en,main:false};
  const own=b>=0?v.slice(0,b):v;return {p,g:b>=0?v.slice(b+1):v,name:reg(own)||en,en,main:b<0}}
// wszystkie kraje pogrupowane: [{g,name,rows:[…]}], alfabetycznie w języku programu; kraj główny pierwszy w grupie
function hdGroups(names,lang,reg){
  const m=new Map(),cmp=(a,b)=>a.localeCompare(b,lang);
  for(const p in names){const e=hdEntry(p,names[p],lang,reg),k=e.g||"-"+p;if(!m.has(k))m.set(k,{g:e.g,name:e.g?reg(e.g)||e.name:e.name,rows:[]});m.get(k).rows.push(e)}
  const out=[...m.values()];for(const g of out)g.rows.sort((a,b)=>b.main-a.main||cmp(a.name,b.name));
  return out.sort((a,b)=>cmp(a.name,b.name))}
const hdFold=s=>String(s).toLowerCase().replace(/ł/g,"l").normalize("NFD").replace(/[\u0300-\u036f]/g,"");
// szukanie: trafiona grupa = wszystkie jej części („hiszpania” → 4 pozycje), inaczej tylko trafione kraje; też prefiks i nazwa angielska
// „tylko brakujące”: chowamy kraj zrobiony w logu; zaznaczony ręcznie, bez łączności (wk), zostaje na liście z ✓, żeby klik dało się cofnąć (Tomek 30.12)
const hdMissing=(p,done,wk)=>!done.has(p)||!wk[p];
// czy dzwonek przy kraju świeci: włączony ręcznie albo przez „wszystkie brakujące” (jak wants w hunt.go)
const hdLit=(p,done,bell,on)=>bell.has(p)||!!on&&done.size>0&&!done.has(p);
function hdFind(groups,text,keep){
  const t=hdFold(text).trim(),out=[];
  for(const g of groups){const all=!t||hdFold(g.name).startsWith(t),rows=g.rows.filter(e=>keep(e)&&(all||hdFold(e.name).includes(t)||hdFold(e.en).includes(t)||hdFold(e.p).split("/")[0]===t));
    if(rows.length)out.push({...g,all:g.rows,rows})}
  return out}
if(typeof module!=="undefined")module.exports={HUNT_DX,hdMissing,hdLit,hdEntry,hdGroups,hdFind,hdFold};
