; powod.nsh: dobrowolne pytanie o powód odinstalowania (26.12.2026, prośba Tomka). Dołączane w sTRXdr.nsi po językach.
; Domyślnie zaznaczone „Nie chcę podawać” = nic nie wychodzi z komputera. Odpowiedź idzie dopiero w trakcie odinstalowania
; (Anuluj = nic) na stronę programu: „bye:<powód>:<wersja>” (netlify/functions/hit.mts, lista BYE w netlify/lib/staty.mts).
; Ciche odinstalowanie (/S) nie pokazuje strony, więc nic nie wysyła. Bez internetu odinstalowanie trwa dalej.
!define WHYMAIL "sq9tn.cq@gmail.com"
Var UnWhy ; wybrany powód albo ""

LangString WhyTitle ${LANG_POLISH} "Dlaczego odinstalowujesz sTRXdr?"
LangString WhyTitle ${LANG_ENGLISH} "Why are you uninstalling sTRXdr?"
LangString WhySub ${LANG_POLISH} "Odpowiedź jest dobrowolna i pomaga ulepszać program."
LangString WhySub ${LANG_ENGLISH} "The answer is voluntary and helps improve the program."
LangString WhyNote ${LANG_POLISH} "Po wybraniu powodu wyślemy anonimowo na strxdr.netlify.app tylko: powód i wersję programu (strona dopisze datę i kraj). Bez znaku i bez zapisywania adresu IP."
LangString WhyNote ${LANG_ENGLISH} "If you pick a reason, only the reason and the program version are sent anonymously to strxdr.netlify.app (the site adds the date and country). No call sign, and the IP address is not stored."
; na samej górze: najpierw pomoc (30.12.2026, prośba Tomka); kliknięcie otwiera program pocztowy
LangString WhyHelp ${LANG_POLISH} "Coś nie działa? Napisz na ${WHYMAIL} – naprawimy usterkę."
LangString WhyHelp ${LANG_ENGLISH} "Something not working? Write to ${WHYMAIL} and we will fix it."
LangString Why_none ${LANG_POLISH} "Nie chcę podawać powodu"
LangString Why_none ${LANG_ENGLISH} "I prefer not to say"
LangString Why_crash ${LANG_POLISH} "Program się zawiesza lub działa niestabilnie"
LangString Why_crash ${LANG_ENGLISH} "It crashes or is unstable"
LangString Why_radio ${LANG_POLISH} "Nie obsługuje mojego radia"
LangString Why_radio ${LANG_ENGLISH} "My radio is not supported"
LangString Why_connect ${LANG_POLISH} "Nie udało się połączyć z radiem"
LangString Why_connect ${LANG_ENGLISH} "I could not connect to my radio"
LangString Why_hard ${LANG_POLISH} "Jest zbyt skomplikowany"
LangString Why_hard ${LANG_ENGLISH} "It is too complicated"
LangString Why_slow ${LANG_POLISH} "Za bardzo obciąża komputer"
LangString Why_slow ${LANG_ENGLISH} "It uses too much of my computer's power"
LangString Why_missing ${LANG_POLISH} "Brakuje funkcji, której potrzebuję"
LangString Why_missing ${LANG_ENGLISH} "A feature I need is missing"
LangString Why_app ${LANG_POLISH} "Wolę inny program"
LangString Why_app ${LANG_ENGLISH} "I prefer another program"
LangString Why_tried ${LANG_POLISH} "To była tylko próba"
LangString Why_tried ${LANG_ENGLISH} "I only wanted to try it"
LangString Why_reinstall ${LANG_POLISH} "Zainstaluję ponownie lub na innym komputerze"
LangString Why_reinstall ${LANG_ENGLISH} "I will reinstall it or use another computer"
LangString Why_other ${LANG_POLISH} "Inny powód"
LangString Why_other ${LANG_ENGLISH} "Other reason"

; jeden wiersz wyboru: położenie, tekst, powód
!macro WhyOpt Y TEXT KEY
  ${NSD_CreateRadioButton} 0 ${Y}u 100% 9u "$(${TEXT})"
  Pop $0
  nsDialogs::SetUserData $0 "${KEY}"
  ${NSD_OnClick} $0 un.WhyClick
!macroend

Function un.WhyPage
  StrCpy $UnWhy ""
  !insertmacro MUI_HEADER_TEXT "$(WhyTitle)" "$(WhySub)"
  nsDialogs::Create 1018
  Pop $0
  !insertmacro WhyOpt 14 Why_none ""
  ${NSD_Check} $0
  !insertmacro WhyOpt 23 Why_crash "crash"
  !insertmacro WhyOpt 32 Why_radio "radio"
  !insertmacro WhyOpt 41 Why_connect "connect"
  !insertmacro WhyOpt 50 Why_hard "hard"
  !insertmacro WhyOpt 59 Why_slow "slow"
  !insertmacro WhyOpt 68 Why_missing "missing"
  !insertmacro WhyOpt 77 Why_app "app"
  !insertmacro WhyOpt 86 Why_tried "tried"
  !insertmacro WhyOpt 95 Why_reinstall "reinstall"
  !insertmacro WhyOpt 104 Why_other "other"
  ${NSD_CreateLabel} 0 116u 100% 24u "$(WhyNote)"
  Pop $0
  ; tworzony na końcu, żeby po otwarciu okna zaznaczenie stało na powodach, a nie na adresie
  ${NSD_CreateLink} 0 0 100% 10u "$(WhyHelp)"
  Pop $0
  SetCtlColors $0 0000C0 transparent
  CreateFont $1 "$(^Font)" "$(^FontSize)" 700
  SendMessage $0 ${WM_SETFONT} $1 1
  ${NSD_OnClick} $0 un.WhyMail
  nsDialogs::Show
FunctionEnd

Function un.WhyMail
  Pop $0
  ExecShell "open" "mailto:${WHYMAIL}?subject=sTRXdr%20${VER}"
FunctionEnd

Function un.WhyClick
  Pop $0
  nsDialogs::GetUserData $0
  Pop $UnWhy
FunctionEnd

; curl.exe jest w Windows 10 (od 1803) i 11; bez niego albo bez sieci odpowiedź przepada. Najwyżej 5 s czekania.
Function un.WhySend
  ${If} $UnWhy != ""
    nsExec::Exec '"$SYSDIR\curl.exe" -q -s -m 5 -H "Content-Type: text/plain" -d "bye:$UnWhy:${VER}" https://strxdr.netlify.app/api/hit'
    Pop $0
  ${EndIf}
FunctionEnd
