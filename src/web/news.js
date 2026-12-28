// SPDX-License-Identifier: GPL-3.0-only
// Nowości i kontakt na górze okna powitalnego wersji (web/thanks.js). JEDYNE miejsce do zmiany przed każdym wydaniem:
// v = wersja publiczna (X.Y), której dotyczą punkty; n = krótkie punkty (tyle samo w każdym języku); h = nagłówek ({v} = numer), c = zachęta do napisania.
// Pilnuje tego testdata/thanks_test.js (wersja z main.go, komplet języków).
"use strict";
window.NEWS={v:"3.6",mail:"sq9tn.cq@gmail.com",t:{
pl:{h:"Co nowego w sTRXdr {v}",c:"Chcesz, żeby pojawiła się jakaś funkcja, albo masz problem z konfiguracją programu? Napisz do mnie:",n:[
"Kula DX (zakładka DX): kto kogo słyszy i które pasmo jest teraz najlepsze",
"Kolorowe kreski na przyciskach pasm pokazują propagację z Twojej okolicy",
"Przycisk „Spot” przy logu wysyła Twój spot do klastra DX (zawsze pyta)",
"SSTV: nowe tryby PD160, PD240 i PD290",
"Kopia ustawień programu w jednym pliku (Ustawienia → Kopie radia)",
"Bramka VAD w NR AI ma suwak „Czułość mowy”",
"Poprawki: „Łącz automatycznie przy starcie” zapisuje się od razu, emisja po kliknięciu spotu"]},
en:{h:"What's new in sTRXdr {v}",c:"Would you like to see a new feature, or do you have trouble setting up the program? Write to me:",n:[
"DX globe (DX tab): who hears whom and which band is best right now",
"Coloured bars on the band buttons show propagation from your area",
"The “Spot” button next to the log sends your spot to the DX cluster (always asks)",
"SSTV: new modes PD160, PD240 and PD290",
"Program settings backup in a single file (Settings → Radio backups)",
"The VAD gate in AI NR has a “Speech sensitivity” slider",
"Fixes: “Connect automatically at start” is saved right away, mode after clicking a spot"]},
de:{h:"Neu in sTRXdr {v}",c:"Wünschst du dir eine Funktion oder hast du Probleme beim Einrichten des Programms? Schreib mir:",n:[
"DX-Globus (Tab DX): wer wen hört und welches Band gerade am besten ist",
"Farbige Striche auf den Bandtasten zeigen die Ausbreitung aus deiner Umgebung",
"Die Taste „Spot“ neben dem Log sendet deinen Spot an den DX-Cluster (fragt immer nach)",
"SSTV: neue Modi PD160, PD240 und PD290",
"Sicherung der Programmeinstellungen in einer Datei",
"Das VAD-Gate in NR AI hat einen Regler „Sprachempfindlichkeit“",
"Korrekturen: automatische CAT-Verbindung beim Start wird sofort gespeichert, Betriebsart nach Klick auf einen Spot"]},
ar:{h:"الجديد في sTRXdr {v}",c:"هل ترغب في إضافة ميزة ما، أو تواجه مشكلة في إعداد البرنامج؟ اكتب إليّ:",n:[
"كرة DX الأرضية (تبويب DX): من يسمع من، وأي نطاق هو الأفضل الآن",
"خطوط ملوّنة على أزرار النطاقات تُظهر الانتشار من منطقتك",
"زر «Spot» بجانب السجل يرسل إشعارك إلى DX Cluster (يسأل دائمًا)",
"SSTV: أنماط جديدة PD160 وPD240 وPD290",
"نسخة احتياطية من إعدادات البرنامج في ملف واحد",
"بوابة VAD في NR AI لها منزلق «حساسية الكلام»",
"إصلاحات: يُحفظ خيار اتصال CAT التلقائي عند البدء فورًا، ونمط الإرسال بعد النقر على إشعار"]},
ru:{h:"Что нового в sTRXdr {v}",c:"Хотите новую функцию или не получается настроить программу? Напишите мне:",n:[
"Глобус DX (вкладка DX): кто кого слышит и какой диапазон сейчас лучший",
"Цветные полоски на кнопках диапазонов показывают прохождение из вашего района",
"Кнопка «Spot» рядом с журналом отправляет ваш спот в DX-кластер (всегда спрашивает)",
"SSTV: новые режимы PD160, PD240 и PD290",
"Копия настроек программы в одном файле",
"У VAD-гейта в NR AI есть ползунок «Чувствительность к речи»",
"Исправления: автоподключение CAT при запуске сохраняется сразу, вид модуляции после щелчка по споту"]},
it:{h:"Novità di sTRXdr {v}",c:"Vorresti una nuova funzione o hai problemi con la configurazione del programma? Scrivimi:",n:[
"Globo DX (scheda DX): chi sente chi e quale banda è la migliore adesso",
"Barre colorate sui pulsanti di banda mostrano la propagazione dalla tua zona",
"Il pulsante “Spot” accanto al log invia il tuo spot al DX cluster (chiede sempre conferma)",
"SSTV: nuovi modi PD160, PD240 e PD290",
"Copia delle impostazioni del programma in un solo file",
"Il gate VAD in NR AI ha il cursore “Sensibilità voce”",
"Correzioni: la connessione CAT automatica all'avvio si salva subito, modo dopo il clic su uno spot"]},
fr:{h:"Nouveautés de sTRXdr {v}",c:"Vous souhaitez une nouvelle fonction ou vous avez du mal à configurer le programme ? Écrivez-moi :",n:[
"Globe DX (onglet DX) : qui entend qui et quelle bande est la meilleure en ce moment",
"Des traits de couleur sur les boutons de bande montrent la propagation depuis votre région",
"Le bouton « Spot » à côté du log envoie votre spot au DX cluster (demande toujours confirmation)",
"SSTV : nouveaux modes PD160, PD240 et PD290",
"Copie des réglages du programme dans un seul fichier",
"La porte VAD de NR AI a un curseur « Sensibilité à la voix »",
"Corrections : la connexion CAT automatique au démarrage est enregistrée aussitôt, mode après un clic sur un spot"]},
es:{h:"Novedades de sTRXdr {v}",c:"¿Quieres que añada alguna función o tienes problemas para configurar el programa? Escríbeme:",n:[
"Globo DX (pestaña DX): quién oye a quién y qué banda es la mejor ahora",
"Barras de color en los botones de banda muestran la propagación desde tu zona",
"El botón “Spot” junto al log envía tu spot al DX cluster (siempre pregunta)",
"SSTV: nuevos modos PD160, PD240 y PD290",
"Copia de los ajustes del programa en un solo archivo",
"La puerta VAD de NR AI tiene el control “Sensibilidad a la voz”",
"Correcciones: la conexión CAT automática al inicio se guarda al momento, modo tras hacer clic en un spot"]},
pt:{h:"Novidades do sTRXdr {v}",c:"Gostaria de ver uma nova função ou tem problemas a configurar o programa? Escreva-me:",n:[
"Globo DX (separador DX): quem ouve quem e qual a melhor banda neste momento",
"Barras coloridas nos botões de banda mostram a propagação a partir da sua zona",
"O botão “Spot” junto ao log envia o seu spot para o DX cluster (pergunta sempre)",
"SSTV: novos modos PD160, PD240 e PD290",
"Cópia das definições do programa num único ficheiro",
"A porta VAD do NR AI tem o controlo “Sensibilidade à voz”",
"Correções: a ligação CAT automática ao iniciar é guardada de imediato, modo após clicar num spot"]}}};
