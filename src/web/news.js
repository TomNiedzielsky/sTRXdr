// SPDX-License-Identifier: GPL-3.0-only
// Nowości i kontakt na górze okna powitalnego wersji (web/thanks.js). JEDYNE miejsce do zmiany przed każdym wydaniem:
// v = wersja publiczna (X.Y albo X.Y.Z), której dotyczą punkty; n = krótkie punkty (tyle samo w każdym języku); h = nagłówek ({v} = numer), c = zachęta do napisania.
// Pilnuje tego testdata/thanks_test.js (wersja z main.go, komplet języków).
"use strict";
window.NEWS={v:"3.6.5",mail:"sq9tn.cq@gmail.com",t:{
pl:{h:"Co nowego w sTRXdr {v}",c:"Chcesz, żeby pojawiła się jakaś funkcja, albo masz problem z konfiguracją programu? Napisz do mnie:",n:[
"FT8/FT4: długa lista DX nie urywa nadawania",
"Hamlib: NB, DNR, AMP, ATT, AGC, SPLIT działają",
"Można ukryć widmo i wodospad",
"Polowanie: zalicza dawne wyprawy",
"Płynny znacznik VFO na wodospadzie",
"Z 3.6: kula DX, Polowanie 🎯, log na QRZ"]},
en:{h:"What's new in sTRXdr {v}",c:"Would you like to see a new feature, or do you have trouble setting up the program? Write to me:",n:[
"FT8/FT4: a long DX list no longer cuts TX",
"Hamlib: NB, DNR, AMP, ATT, AGC, SPLIT now work",
"You can hide the spectrum and waterfall",
"Hunt: past expeditions now count",
"Smooth VFO marker on the waterfall",
"From 3.6: DX globe, Hunt 🎯, QRZ log"]},
de:{h:"Neu in sTRXdr {v}",c:"Wünschst du dir eine Funktion oder hast du Probleme beim Einrichten des Programms? Schreib mir:",n:[
"FT8/FT4: lange DX-Liste unterbricht TX nicht mehr",
"Hamlib: NB, DNR, AMP, ATT, AGC, SPLIT funktionieren",
"Spektrum und Wasserfall ausblendbar",
"Jagd: frühere Expeditionen zählen",
"Flüssiger VFO-Marker im Wasserfall",
"Aus 3.6: DX-Globus, Jagd 🎯, QRZ-Log"]},
ar:{h:"الجديد في sTRXdr {v}",c:"هل ترغب في إضافة ميزة ما، أو تواجه مشكلة في إعداد البرنامج؟ اكتب إليّ:",n:[
"FT8/FT4: قائمة DX الطويلة لا تقطع الإرسال",
"Hamlib: تعمل NB وDNR وAMP وATT وAGC وSPLIT",
"يمكن إخفاء الطيف والشلال",
"الصيد: تُحتسب البعثات السابقة",
"مؤشر VFO يتحرك بسلاسة على الشلال",
"من 3.6: كرة DX والصيد 🎯 وسجل QRZ"]},
ru:{h:"Что нового в sTRXdr {v}",c:"Хотите новую функцию или не получается настроить программу? Напишите мне:",n:[
"FT8/FT4: длинный список DX не обрывает передачу",
"Hamlib: NB, DNR, AMP, ATT, AGC, SPLIT работают",
"Можно скрыть спектр и водопад",
"Охота: прошлые экспедиции засчитываются",
"Плавный маркер VFO на водопаде",
"Из 3.6: глобус DX, Охота 🎯, журнал QRZ"]},
it:{h:"Novità di sTRXdr {v}",c:"Vorresti una nuova funzione o hai problemi con la configurazione del programma? Scrivimi:",n:[
"FT8/FT4: una lista DX lunga non interrompe il TX",
"Hamlib: NB, DNR, AMP, ATT, AGC, SPLIT funzionano",
"Si possono nascondere spettro e waterfall",
"Caccia: contano le spedizioni passate",
"Marcatore VFO fluido sul waterfall",
"Dalla 3.6: globo DX, Caccia 🎯, log QRZ"]},
fr:{h:"Nouveautés de sTRXdr {v}",c:"Vous souhaitez une nouvelle fonction ou vous avez du mal à configurer le programme ? Écrivez-moi :",n:[
"FT8/FT4 : une longue liste DX ne coupe plus le TX",
"Hamlib : NB, DNR, AMP, ATT, AGC, SPLIT fonctionnent",
"Spectre et cascade masquables",
"Chasse : les anciennes expéditions comptent",
"Marqueur VFO fluide sur la cascade",
"De la 3.6 : globe DX, Chasse 🎯, log QRZ"]},
es:{h:"Novedades de sTRXdr {v}",c:"¿Quieres que añada alguna función o tienes problemas para configurar el programa? Escríbeme:",n:[
"FT8/FT4: una lista DX larga ya no corta el TX",
"Hamlib: NB, DNR, AMP, ATT, AGC, SPLIT funcionan",
"Se pueden ocultar espectro y cascada",
"Caza: cuentan las expediciones pasadas",
"Marcador VFO fluido en la cascada",
"De la 3.6: globo DX, Caza 🎯, log QRZ"]},
pt:{h:"Novidades do sTRXdr {v}",c:"Gostaria de ver uma nova função ou tem problemas a configurar o programa? Escreva-me:",n:[
"FT8/FT4: uma lista DX longa já não corta o TX",
"Hamlib: NB, DNR, AMP, ATT, AGC, SPLIT funcionam",
"Pode ocultar espectro e cascata",
"Caça: contam as expedições passadas",
"Marcador VFO fluido na cascata",
"Da 3.6: globo DX, Caça 🎯, log QRZ"]}}};
