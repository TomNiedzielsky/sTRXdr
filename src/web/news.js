// SPDX-License-Identifier: GPL-3.0-only
// Nowości i kontakt na górze okna powitalnego wersji (web/thanks.js). JEDYNE miejsce do zmiany przed każdym wydaniem:
// v = wersja publiczna (X.Y albo X.Y.Z), której dotyczą punkty; n = krótkie punkty (tyle samo w każdym języku); h = nagłówek ({v} = numer), c = zachęta do napisania.
// Pilnuje tego testdata/thanks_test.js (wersja z main.go, komplet języków).
"use strict";
window.NEWS={v:"3.7.1",mail:"sq9tn.cq@gmail.com",t:{
pl:{h:"Co nowego w sTRXdr {v}",c:"Chcesz, żeby pojawiła się jakaś funkcja, albo masz problem z konfiguracją programu? Napisz do mnie:",n:[
"Kula LOG: Twoje łączności na Ziemi i film",
"Karta QSL z kulą: PDF, zdjęcie, mail",
"Wysyłanie logu do LoTW, eQSL i Club Log",
"Własna baza lokatorów",
"Ostrzeżenie o burzy (prognoza Open-Meteo, domyślnie włączone)",
"Własne skróty klawiszowe",
"AUTO przy ALC nie ścisza za mocno"]},
en:{h:"What's new in sTRXdr {v}",c:"Would you like to see a new feature, or do you have trouble setting up the program? Write to me:",n:[
"Log globe: your contacts on the Earth, with a film",
"QSL card with the globe: PDF, picture, e-mail",
"Sending the log to LoTW, eQSL and Club Log",
"Your own locator base",
"Storm warning (Open-Meteo forecast, on by default)",
"Your own keyboard shortcuts",
"ALC AUTO no longer lowers too far"]},
de:{h:"Neu in sTRXdr {v}",c:"Wünschst du dir eine Funktion oder hast du Probleme beim Einrichten des Programms? Schreib mir:",n:[
"Log-Globus: deine QSOs auf der Erde, mit Film",
"QSL-Karte mit Globus: PDF, Bild, E-Mail",
"Log an LoTW, eQSL und Club Log senden",
"Eigene Locator-Datenbank",
"Gewitterwarnung (Open-Meteo-Vorhersage, standardmäßig an)",
"Eigene Tastenkürzel",
"ALC-AUTO regelt nicht mehr zu weit herunter"]},
ar:{h:"الجديد في sTRXdr {v}",c:"هل ترغب في إضافة ميزة ما، أو تواجه مشكلة في إعداد البرنامج؟ اكتب إليّ:",n:[
"كرة السجل: اتصالاتك على الأرض مع فيلم",
"بطاقة QSL مع الكرة: PDF وصورة وبريد",
"إرسال السجل إلى LoTW وeQSL وClub Log",
"قاعدة محددات خاصة بك",
"تحذير من العواصف (توقعات Open-Meteo، مفعّل افتراضيًا)",
"اختصارات لوحة مفاتيح خاصة بك",
"AUTO مع ALC لم يعد يخفض أكثر من اللازم"]},
ru:{h:"Что нового в sTRXdr {v}",c:"Хотите новую функцию или не получается настроить программу? Напишите мне:",n:[
"Глобус журнала: ваши связи на Земле и фильм",
"QSL-карточка с глобусом: PDF, картинка, почта",
"Отправка журнала в LoTW, eQSL и Club Log",
"Своя база локаторов",
"Предупреждение о грозе (прогноз Open-Meteo, включено по умолчанию)",
"Свои горячие клавиши",
"AUTO по ALC больше не убавляет слишком сильно"]},
it:{h:"Novità di sTRXdr {v}",c:"Vorresti una nuova funzione o hai problemi con la configurazione del programma? Scrivimi:",n:[
"Globo LOG: i tuoi QSO sulla Terra, con filmato",
"Cartolina QSL con il globo: PDF, immagine, e-mail",
"Invio del log a LoTW, eQSL e Club Log",
"La tua base di locatori",
"Avviso temporali (previsioni Open-Meteo, attivo di default)",
"Scorciatoie da tastiera personali",
"AUTO con ALC non abbassa più troppo"]},
fr:{h:"Nouveautés de sTRXdr {v}",c:"Vous souhaitez une nouvelle fonction ou vous avez du mal à configurer le programme ? Écrivez-moi :",n:[
"Globe LOG : vos contacts sur la Terre, avec film",
"Carte QSL avec le globe : PDF, image, e-mail",
"Envoi du log vers LoTW, eQSL et Club Log",
"Votre propre base de locators",
"Alerte orage (prévisions Open-Meteo, activée par défaut)",
"Vos propres raccourcis clavier",
"AUTO avec ALC ne baisse plus trop"]},
es:{h:"Novedades de sTRXdr {v}",c:"¿Quieres que añada alguna función o tienes problemas para configurar el programa? Escríbeme:",n:[
"Globo LOG: tus contactos en la Tierra, con vídeo",
"Tarjeta QSL con el globo: PDF, imagen, correo",
"Envío del log a LoTW, eQSL y Club Log",
"Tu propia base de locators",
"Aviso de tormenta (previsión Open-Meteo, activado por defecto)",
"Atajos de teclado propios",
"AUTO con ALC ya no baja demasiado"]},
pt:{h:"Novidades do sTRXdr {v}",c:"Gostaria de ver uma nova função ou tem problemas a configurar o programa? Escreva-me:",n:[
"Globo LOG: os seus contactos na Terra, com filme",
"Cartão QSL com o globo: PDF, imagem, e-mail",
"Envio do log para LoTW, eQSL e Club Log",
"A sua própria base de locators",
"Aviso de trovoada (previsão Open-Meteo, ligado por predefinição)",
"Atalhos de teclado próprios",
"AUTO com ALC já não baixa demasiado"]}}};
