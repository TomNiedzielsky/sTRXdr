; powod.nsh: dobrowolne pytanie o powód odinstalowania (26.12.2026, prośba Tomka). Dołączane w sTRXdr.nsi po językach.
; Domyślnie zaznaczone „Nie chcę podawać” = nic nie wychodzi z komputera. Odpowiedź idzie dopiero w trakcie odinstalowania
; (Anuluj = nic) na stronę programu: „bye:<powód>:<wersja>” (netlify/functions/hit.mts, lista BYE w netlify/lib/staty.mts).
; Ciche odinstalowanie (/S) nie pokazuje strony, więc nic nie wysyła. Bez internetu odinstalowanie trwa dalej.
Var UnWhy ; wybrany powód albo ""

LangString WhyTitle ${LANG_POLISH} "Dlaczego odinstalowujesz sTRXdr?"
LangString WhyTitle ${LANG_ENGLISH} "Why are you uninstalling sTRXdr?"
LangString WhySub ${LANG_POLISH} "Odpowiedź jest dobrowolna i pomaga ulepszać program."
LangString WhySub ${LANG_ENGLISH} "The answer is voluntary and helps improve the program."
LangString WhyNote ${LANG_POLISH} "Po wybraniu powodu wyślemy anonimowo na strxdr.netlify.app tylko: powód i wersję programu (strona dopisze datę i kraj). Bez znaku i bez zapisywania adresu IP."
LangString WhyNote ${LANG_ENGLISH} "If you pick a reason, only the reason and the program version are sent anonymously to strxdr.netlify.app (the site adds the date and country). No call sign, and the IP address is not stored."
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
  ${NSD_CreateRadioButton} 0 ${Y}u 100% 10u "$(${TEXT})"
  Pop $0
  nsDialogs::SetUserData $0 "${KEY}"
  ${NSD_OnClick} $0 un.WhyClick
!macroend

Function un.WhyPage
  StrCpy $UnWhy ""
  !insertmacro MUI_HEADER_TEXT "$(WhyTitle)" "$(WhySub)"
  nsDialogs::Create 1018
  Pop $0
  !insertmacro WhyOpt 0 Why_none ""
  ${NSD_Check} $0
  !insertmacro WhyOpt 10 Why_crash "crash"
  !insertmacro WhyOpt 20 Why_radio "radio"
  !insertmacro WhyOpt 30 Why_connect "connect"
  !insertmacro WhyOpt 40 Why_hard "hard"
  !insertmacro WhyOpt 50 Why_slow "slow"
  !insertmacro WhyOpt 60 Why_missing "missing"
  !insertmacro WhyOpt 70 Why_app "app"
  !insertmacro WhyOpt 80 Why_tried "tried"
  !insertmacro WhyOpt 90 Why_reinstall "reinstall"
  !insertmacro WhyOpt 100 Why_other "other"
  ${NSD_CreateLabel} 0 114u 100% 26u "$(WhyNote)"
  Pop $0
  nsDialogs::Show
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
