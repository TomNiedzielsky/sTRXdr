// SPDX-License-Identifier: GPL-3.0-only
// Nowości i kontakt na górze okna powitalnego wersji (web/thanks.js). JEDYNE miejsce do zmiany przed każdym wydaniem:
// v = wersja publiczna (X.Y albo X.Y.Z), której dotyczą punkty; n = krótkie punkty (tyle samo w każdym języku); h = nagłówek ({v} = numer), c = zachęta do napisania.
// Pilnuje tego testdata/thanks_test.js (wersja z main.go, komplet języków).
"use strict";
window.NEWS={v:"3.6.2",mail:"sq9tn.cq@gmail.com",t:{
pl:{h:"Co nowego w sTRXdr {v}",c:"Chcesz, żeby pojawiła się jakaś funkcja, albo masz problem z konfiguracją programu? Napisz do mnie:",n:[
"FT8 i FT4: długa lista DX nie zatrzymuje już okna i nie urywa nadawania",
"Inne radio (Hamlib): połączenie CAT nie znika już co kilka sekund",
"Nowa opcja „Ukryj widmo i wodospad” (Ustawienia → Wygląd): w tym miejscu ułożysz zakładki",
"Polowanie: dawne wyprawy (np. Bouvet, Navassa) zaliczają się same, bez ponownego wczytywania logu",
"Z wersji 3.6: kula DX, Polowanie 🎯, propagacja na przyciskach pasm, lepszy dekoder CW, log na QRZ"]},
en:{h:"What's new in sTRXdr {v}",c:"Would you like to see a new feature, or do you have trouble setting up the program? Write to me:",n:[
"FT8 and FT4: a long DX list no longer freezes the window and cuts transmission short",
"Other radio (Hamlib): the CAT connection no longer drops every few seconds",
"New option “Hide spectrum and waterfall” (Settings → Appearance): place tabs there instead",
"Hunt: past expeditions (e.g. Bouvet, Navassa) now count without loading your log again",
"From 3.6: DX globe, Hunt 🎯, propagation on the band buttons, a better CW decoder, QRZ log"]},
de:{h:"Neu in sTRXdr {v}",c:"Wünschst du dir eine Funktion oder hast du Probleme beim Einrichten des Programms? Schreib mir:",n:[
"FT8 und FT4: eine lange DX-Liste hält das Fenster nicht mehr an und bricht das Senden nicht ab",
"Anderes Funkgerät (Hamlib): die CAT-Verbindung verschwindet nicht mehr alle paar Sekunden",
"Neue Option „Spektrum und Wasserfall ausblenden“: an dieser Stelle lassen sich Registerkarten anordnen",
"Jagd: frühere Expeditionen (z. B. Bouvet, Navassa) zählen jetzt ohne erneutes Laden des Logs",
"Aus 3.6: DX-Globus, Jagd 🎯, Ausbreitung auf den Bandtasten, besserer CW-Decoder, QRZ-Log"]},
ar:{h:"الجديد في sTRXdr {v}",c:"هل ترغب في إضافة ميزة ما، أو تواجه مشكلة في إعداد البرنامج؟ اكتب إليّ:",n:[
"FT8 وFT4: قائمة DX الطويلة لم تعد توقف النافذة أو تقطع الإرسال",
"راديو آخر (Hamlib): اتصال CAT لم يعد ينقطع كل بضع ثوانٍ",
"خيار جديد «إخفاء الطيف والشلال»: يمكنك وضع التبويبات في هذا المكان",
"الصيد: تُحتسب البعثات السابقة (مثل Bouvet وNavassa) الآن دون إعادة تحميل السجل",
"من الإصدار 3.6: كرة DX والصيد 🎯 والانتشار على أزرار النطاقات ومفكك CW أفضل وسجل QRZ"]},
ru:{h:"Что нового в sTRXdr {v}",c:"Хотите новую функцию или не получается настроить программу? Напишите мне:",n:[
"FT8 и FT4: длинный список DX больше не останавливает окно и не обрывает передачу",
"Другое радио (Hamlib): связь CAT больше не пропадает каждые несколько секунд",
"Новая опция «Скрыть спектр и водопад»: на этом месте можно разместить вкладки",
"Охота: прошлые экспедиции (Bouvet, Navassa и др.) засчитываются без повторной загрузки журнала",
"Из 3.6: глобус DX, Охота 🎯, прохождение на кнопках диапазонов, лучший декодер CW, журнал QRZ"]},
it:{h:"Novità di sTRXdr {v}",c:"Vorresti una nuova funzione o hai problemi con la configurazione del programma? Scrivimi:",n:[
"FT8 e FT4: una lista DX lunga non blocca più la finestra e non interrompe la trasmissione",
"Altra radio (Hamlib): la connessione CAT non cade più ogni pochi secondi",
"Nuova opzione “Nascondi spettro e waterfall”: in quel posto puoi disporre le schede",
"Caccia: le spedizioni passate (es. Bouvet, Navassa) ora contano senza ricaricare il log",
"Dalla 3.6: globo DX, Caccia 🎯, propagazione sui pulsanti di banda, decoder CW migliore, log QRZ"]},
fr:{h:"Nouveautés de sTRXdr {v}",c:"Vous souhaitez une nouvelle fonction ou vous avez du mal à configurer le programme ? Écrivez-moi :",n:[
"FT8 et FT4 : une longue liste DX ne bloque plus la fenêtre et ne coupe plus l'émission",
"Autre radio (Hamlib) : la liaison CAT ne disparaît plus toutes les quelques secondes",
"Nouvelle option « Masquer le spectre et la cascade » : placez-y des onglets",
"Chasse : les anciennes expéditions (Bouvet, Navassa…) comptent désormais sans recharger le log",
"De la 3.6 : globe DX, Chasse 🎯, propagation sur les boutons de bande, meilleur décodeur CW, log QRZ"]},
es:{h:"Novedades de sTRXdr {v}",c:"¿Quieres que añada alguna función o tienes problemas para configurar el programa? Escríbeme:",n:[
"FT8 y FT4: una lista DX larga ya no detiene la ventana ni corta la transmisión",
"Otra radio (Hamlib): la conexión CAT ya no se pierde cada pocos segundos",
"Nueva opción «Ocultar espectro y cascada»: en ese lugar puedes colocar pestañas",
"Caza: las expediciones pasadas (p. ej. Bouvet, Navassa) ya cuentan sin volver a cargar el log",
"De la 3.6: globo DX, Caza 🎯, propagación en los botones de banda, mejor decodificador CW, log QRZ"]},
pt:{h:"Novidades do sTRXdr {v}",c:"Gostaria de ver uma nova função ou tem problemas a configurar o programa? Escreva-me:",n:[
"FT8 e FT4: uma lista DX longa já não bloqueia a janela nem corta a emissão",
"Outro rádio (Hamlib): a ligação CAT já não cai a cada poucos segundos",
"Nova opção “Ocultar espectro e cascata”: nesse lugar pode colocar separadores",
"Caça: as expedições passadas (ex.: Bouvet, Navassa) já contam sem voltar a carregar o log",
"Da 3.6: globo DX, Caça 🎯, propagação nos botões de banda, melhor descodificador CW, log QRZ"]}}};
