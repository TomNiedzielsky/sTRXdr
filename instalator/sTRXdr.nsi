; sTRXdr – instalator (NSIS 3, Unicode). Program SQ9TN.
; Budowanie: makensis sTRXdr.nsi  (pliki z ../paczka/sTRXdr-inst). Bez wersji przenośnej i bez DLL FTDI.
Unicode true
!define APP "sTRXdr"
!define VER "3.4.1"
!define PUB "SQ9TN"
!define SRC "..\paczka\sTRXdr-inst"  ; bez DLL FTDI, bez PDF; z rtl\ (rtl_tcp, Zadig) i rsp\ (rsp_tcp)
!define UNK "Software\Microsoft\Windows\CurrentVersion\Uninstall\sTRXdr"
Name "${APP} ${VER}"
OutFile "..\paczka\sTRXdr-${VER}-setup.exe"
InstallDir "$PROGRAMFILES64\sTRXdr"
InstallDirRegKey HKLM "Software\sTRXdr" "InstallDir"
RequestExecutionLevel admin
SetCompressor /SOLID lzma
BrandingText "sTRXdr ${VER} – SQ9TN"
VIProductVersion "3.4.1.0"
VIAddVersionKey /LANG=1033 "ProductName" "sTRXdr"
VIAddVersionKey /LANG=1033 "CompanyName" "SQ9TN"
VIAddVersionKey /LANG=1033 "FileDescription" "sTRXdr – FT-710 / FTDX101D / IC-7300 console installer (SQ9TN)"
VIAddVersionKey /LANG=1033 "FileVersion" "${VER}"
VIAddVersionKey /LANG=1033 "ProductVersion" "${VER}"
VIAddVersionKey /LANG=1033 "OriginalFilename" "sTRXdr-${VER}-setup.exe"
VIAddVersionKey /LANG=1033 "LegalCopyright" "SQ9TN, GPL-3.0"

!include "MUI2.nsh"
!include "x64.nsh"
!include "LogicLib.nsh"
!include "WinVer.nsh"
!include "nsDialogs.nsh"
!include "FileFunc.nsh"
Var CoffeeCheck
Var OldVer        ; wersja już zainstalowana (aktualizacja) albo ""
Var ChkTot
Var ChkSwr
!define MUI_ICON "..\src\winres\sTRXdr.ico"
!define MUI_UNICON "..\src\winres\sTRXdr.ico"
!define MUI_WELCOMEFINISHPAGE_BITMAP "wizard.bmp"
!define MUI_UNWELCOMEFINISHPAGE_BITMAP "wizard.bmp"
!define MUI_HEADERIMAGE
!define MUI_HEADERIMAGE_BITMAP "header.bmp"
!define MUI_ABORTWARNING
!define MUI_LANGDLL_ALLLANGUAGES
!define MUI_LANGDLL_ALWAYSSHOW
!define MUI_LANGDLL_REGISTRY_ROOT HKLM
!define MUI_LANGDLL_REGISTRY_KEY "Software\sTRXdr"
!define MUI_LANGDLL_REGISTRY_VALUENAME "InstallerLanguage"

!define MUI_WELCOMEPAGE_TITLE "$(WelTitle)"
!define MUI_WELCOMEPAGE_TEXT "$(WelText)"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "${SRC}\LICENSE"
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
Page custom SafePage SafeLeave
Page custom DigiPage
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\sTRXdr.exe"
!define MUI_FINISHPAGE_RUN_TEXT "$(RunText)"
!define MUI_FINISHPAGE_LINK "powered by SQ9TN – qrz.com/db/SQ9TN"
!define MUI_FINISHPAGE_LINK_LOCATION "https://www.qrz.com/db/SQ9TN"
; trzecie pole (kawa) – poniżej instrukcji, domyślnie zaznaczone; język z okna wyboru na starcie
!define MUI_PAGE_CUSTOMFUNCTION_SHOW FinishShow
!define MUI_PAGE_CUSTOMFUNCTION_LEAVE FinishLeave
!insertmacro MUI_PAGE_FINISH
UninstPage custom un.WhyPage ; dobrowolny powód odinstalowania (powod.nsh)
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "Polish"
!insertmacro MUI_LANGUAGE "English"
!include "powod.nsh"

LangString WelTitle ${LANG_POLISH} "Instalacja sTRXdr ${VER}"
LangString WelTitle ${LANG_ENGLISH} "sTRXdr ${VER} setup"
LangString WelText ${LANG_POLISH} "sTRXdr – konsola do transceiverów Yaesu FT-710, Yaesu FTDX101D i Icom IC-7300: widmo i wodospad, audio z filtrami DSP (NR AI), CAT, CW (czat), FT8, PSK31, SSTV, log i zawody, praca zdalna z telefonu i drugiego komputera.$\r$\n$\r$\nProgram SQ9TN (Tomasz Niedzielski).$\r$\nKontakt: sq9tn.cq@gmail.com$\r$\n$\r$\nRadio wybierasz w programie: przy pierwszym uruchomieniu otworzą się Ustawienia → Radio. Aktualizacja nadpisuje poprzednią wersję i zachowuje ustawienia. Dołączone są rtl_tcp (RTL-SDR Blog, obsługa V4), Zadig i rsp_tcp (SDRplay RSP; SDRplay API instalujesz osobno). Biblioteki FTDI (tylko widmo FT-710) wskazujesz w programie. Windows 10 / 11, 64-bit.$\r$\n$\r$\nZamknij sTRXdr przed instalacją."
LangString WelText ${LANG_ENGLISH} "sTRXdr – a console for the Yaesu FT-710, Yaesu FTDX101D and Icom IC-7300: spectrum and waterfall, audio with DSP filters (AI NR), CAT, CW (chat), FT8, PSK31, SSTV, log and contests, remote operation from a phone and a second computer.$\r$\n$\r$\nA program by SQ9TN (Tomasz Niedzielski).$\r$\nContact: sq9tn.cq@gmail.com$\r$\n$\r$\nYou choose the radio in the program: Settings → Radio opens on the first start. An update replaces the previous version and keeps the settings. rtl_tcp (RTL-SDR Blog, V4 support), Zadig and rsp_tcp (SDRplay RSP; install the SDRplay API separately) are bundled. FTDI libraries (FT-710 spectrum only) are picked in the program. Windows 10 / 11, 64-bit.$\r$\n$\r$\nClose sTRXdr before installing."
LangString DllTitle ${LANG_POLISH} "Sterowniki FTDI (widmo FT-710)"
LangString DllTitle ${LANG_ENGLISH} "FTDI drivers (FT-710 spectrum)"
LangString DllSub ${LANG_POLISH} "Widmo FT-710 (układ FT4222H) wymaga dwóch bibliotek FTDI. Nie są w instalatorze (licencja FTDI)."
LangString DllSub ${LANG_ENGLISH} "The FT-710 spectrum (FT4222H chip) needs two FTDI libraries. They are not in this installer (FTDI licence)."
LangString DllInfo ${LANG_POLISH} "1) D2XX: pobierz ze strony poniżej (instalator „CDM… setup executable”). Instaluje ftd2xx.dll w Windows.$\r$\n2) LibFT4222: pobierz zip (link poniżej: LibFT4222-v1.4.8.zip) i rozpakuj. Z folderu$\r$\n   LibFT4222-v1.4.8\imports\LibFT4222\dll\amd64 skopiuj LibFT4222-64.dll$\r$\n   do C:\Program Files\sTRXdr — albo wskaż ten plik poniżej, instalator sam go tam skopiuje.$\r$\nPotem kliknij „Sprawdź ponownie”."
LangString DllInfo ${LANG_ENGLISH} "1) D2XX: download from the link below (“CDM… setup executable”). It installs ftd2xx.dll into Windows.$\r$\n2) LibFT4222: download the zip (link below: LibFT4222-v1.4.8.zip) and unpack it. From$\r$\n   LibFT4222-v1.4.8\imports\LibFT4222\dll\amd64 copy LibFT4222-64.dll$\r$\n   to C:\Program Files\sTRXdr — or pick that file below and the installer copies it there.$\r$\nThen click “Check again”."
LangString DllOk ${LANG_POLISH} "jest"
LangString DllOk ${LANG_ENGLISH} "found"
LangString DllPick ${LANG_POLISH} "wskazany plik"
LangString DllPick ${LANG_ENGLISH} "picked file"
LangString DllMiss ${LANG_POLISH} "BRAK"
LangString DllMiss ${LANG_ENGLISH} "MISSING"
LangString DllBrowse ${LANG_POLISH} "Wskaż plik…"
LangString DllBrowse ${LANG_ENGLISH} "Pick file…"
LangString DllAgain ${LANG_POLISH} "Sprawdź ponownie"
LangString DllAgain ${LANG_ENGLISH} "Check again"
LangString DllLinkD ${LANG_POLISH} "Pobierz sterownik D2XX (ftdichip.com)"
LangString DllLinkD ${LANG_ENGLISH} "Download the D2XX driver (ftdichip.com)"
LangString DllLinkL ${LANG_POLISH} "Pobierz LibFT4222-v1.4.8.zip (bezpośrednio)"
LangString DllLinkL ${LANG_ENGLISH} "Download LibFT4222-v1.4.8.zip (direct)"
LangString DllBlock ${LANG_POLISH} "Brakuje sterowników FTDI. Bez nich widmo z radia FT-710 nie zadziała (CAT, audio i pozostałe źródła widma działają). Możesz je doinstalować później.$\r$\n$\r$\nKontynuować instalację bez nich?"
LangString DllBlock ${LANG_ENGLISH} "FTDI drivers are missing. Without them the FT-710 built-in spectrum will not work (CAT, audio and the other spectrum sources do). You can install them later.$\r$\n$\r$\nContinue setup without them?"
LangString RadTitle ${LANG_POLISH} "Radio domyślne"
LangString RadTitle ${LANG_ENGLISH} "Default radio"
LangString RadSub ${LANG_POLISH} "Program uruchomi się z tym radiem. Zmienisz je w programie: Ustawienia → Radio."
LangString RadSub ${LANG_ENGLISH} "The program starts with this radio. Change it in the program: Settings → Radio."
LangString RadFt710 ${LANG_POLISH} "Yaesu FT-710 (CAT USB, widmo z radia – FTDI FT4222H)"
LangString RadFt710 ${LANG_ENGLISH} "Yaesu FT-710 (CAT USB, radio spectrum – FTDI FT4222H)"
LangString RadFtdx ${LANG_POLISH} "Yaesu FTDX101D (CAT USB; widmo: SDR zewnętrzny albo przemiatanie S-metrem)"
LangString RadFtdx ${LANG_ENGLISH} "Yaesu FTDX101D (CAT USB; spectrum: external SDR or S-meter sweep)"
LangString RadIc ${LANG_POLISH} "Icom IC-7300 (CI-V USB, adres 94h, widmo z radia przez CI-V)"
LangString RadIc ${LANG_ENGLISH} "Icom IC-7300 (CI-V USB, address 94h, radio spectrum via CI-V)"
LangString RadNote ${LANG_POLISH} "Sterownik USB radia: Silicon Labs CP210x (strona Yaesu / Icom). Ustawienia s710dr (jeśli są) zostaną zaimportowane przy pierwszym uruchomieniu."
LangString RadNote ${LANG_ENGLISH} "Radio USB driver: Silicon Labs CP210x (Yaesu / Icom website). s710dr settings (if any) are imported on first start."
LangString SafeTitle ${LANG_POLISH} "Bezpieczeństwo nadawania"
LangString SafeTitle ${LANG_ENGLISH} "Transmit safety"
LangString SafeSub ${LANG_POLISH} "Zaznacz oba pola, aby kontynuować."
LangString SafeSub ${LANG_ENGLISH} "Tick both boxes to continue."
LangString SafeTot ${LANG_POLISH} "Ustawię w radiu TOT (Time-Out Timer, menu radia) – radio samo przerwie zbyt długie nadawanie, niezależnie od programu."
LangString SafeTot ${LANG_ENGLISH} "I will set the TOT (Time-Out Timer, radio menu) – the radio itself stops too long transmissions, independent of the program."
LangString SafeSwr ${LANG_POLISH} "Przed nadawaniem z programu sprawdzę antenę i SWR. Program przerywa TX przy wysokim SWR, ale nie zastępuje mojej kontroli."
LangString SafeSwr ${LANG_ENGLISH} "Before transmitting from the program I will check the antenna and SWR. The program stops TX on high SWR but does not replace my own checks."
LangString DigiTitle ${LANG_POLISH} "Emisje cyfrowe i nadzór operatora"
LangString DigiTitle ${LANG_ENGLISH} "Digital modes and operator supervision"
LangString DigiSub ${LANG_POLISH} "FT8, PSK31, SSTV"
LangString DigiSub ${LANG_ENGLISH} "FT8, PSK31, SSTV"
LangString DigiAud ${LANG_POLISH} "Karta dźwiękowa radia (USB Audio CODEC) – Panel sterowania → Dźwięk, dla wejścia i wyjścia:$\r$\n• Właściwości → Ulepszenia: wyłącz wszystkie ulepszenia dźwięku,$\r$\n• Zaawansowane: 16 bitów, 48000 Hz,$\r$\n• zakładka Komunikacja: „Nic nie rób”.$\r$\nW programie jako wyjście nadawania (TX) wybierz wprost urządzenie karty radia, nie „Komunikacja – …”."
LangString DigiAud ${LANG_ENGLISH} "Radio sound card (USB Audio CODEC) – Control Panel → Sound, for input and output:$\r$\n• Properties → Enhancements: disable all sound enhancements,$\r$\n• Advanced: 16 bit, 48000 Hz,$\r$\n• Communications tab: “Do nothing”.$\r$\nIn the program pick the radio sound card device itself as the TX output, not “Communications – …”."
LangString DigiOp ${LANG_POLISH} "Nie zostawiaj stacji na automatycznym nadawaniu (FT8 i inne emisje cyfrowe) bez nadzoru operatora."
LangString DigiOp ${LANG_ENGLISH} "Do not leave the station transmitting automatically (FT8 and other digital modes) without operator supervision."
LangString Upg ${LANG_POLISH} "Znaleziono sTRXdr $OldVer – zostanie zaktualizowany do ${VER}. Ustawienia zostaną zachowane, a ich kopia zapisana w %APPDATA%\sTRXdr\backup."
LangString Upg ${LANG_ENGLISH} "sTRXdr $OldVer found – it will be updated to ${VER}. Settings are kept and a copy is saved in %APPDATA%\sTRXdr\backup."
LangString RunText ${LANG_POLISH} "Uruchom sTRXdr (kreator pierwszego uruchomienia)"
LangString RunText ${LANG_ENGLISH} "Run sTRXdr (first-run wizard)"
LangString ReadText ${LANG_POLISH} "Otwórz instrukcję (PDF)"
LangString ReadText ${LANG_ENGLISH} "Open the manual (PDF)"
LangString CoffeeText ${LANG_POLISH} "Kup kawę autorowi"
LangString CoffeeText ${LANG_ENGLISH} "Buy the author a coffee"
LangString SecMain ${LANG_POLISH} "sTRXdr (program)"
LangString SecMain ${LANG_ENGLISH} "sTRXdr (program)"
LangString SecDesk ${LANG_POLISH} "Skrót na pulpicie"
LangString SecDesk ${LANG_ENGLISH} "Desktop shortcut"
LangString SecMenu ${LANG_POLISH} "Skróty w menu Start"
LangString SecMenu ${LANG_ENGLISH} "Start menu shortcuts"
LangString OldWin ${LANG_POLISH} "sTRXdr wymaga Windows 10 lub 11 (64-bit)."
LangString OldWin ${LANG_ENGLISH} "sTRXdr requires Windows 10 or 11 (64-bit)."
LangString KeepData ${LANG_POLISH} "Usunąć także ustawienia, log łączności i nagrania (%APPDATA%\sTRXdr)?$\r$\n$\r$\nNie = zostaw (zalecane, np. przy aktualizacji)."
LangString KeepData ${LANG_ENGLISH} "Also delete settings, the QSO log and recordings (%APPDATA%\sTRXdr)?$\r$\n$\r$\nNo = keep them (recommended, e.g. when updating)."
LangString ManName ${LANG_POLISH} "Instrukcja sTRXdr"
LangString ManName ${LANG_ENGLISH} "sTRXdr manual"
LangString ProcWaitFail ${LANG_POLISH} "sTRXdr nadal działa i nie da się go zamknąć. Zamknij program (przycisk Zakończ) albo zrestartuj komputer i uruchom instalator ponownie."
LangString ProcWaitFail ${LANG_ENGLISH} "sTRXdr is still running and could not be closed. Close the program (Quit) or restart the computer and run the installer again."

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "$(OldWin)"
    Abort
  ${EndIf}
  ${IfNot} ${AtLeastWin10}
    MessageBox MB_ICONSTOP "$(OldWin)"
    Abort
  ${EndIf}
  SetRegView 64
  !insertmacro MUI_LANGDLL_DISPLAY
  ReadRegStr $OldVer HKLM "${UNK}" "DisplayVersion"
  ${If} $OldVer != ""
    MessageBox MB_ICONINFORMATION|MB_OK "$(Upg)" /SD IDOK
  ${EndIf}
FunctionEnd

; ---------- 2.0.0: dwa wymagane potwierdzenia (TOT, SWR); przy aktualizacji pomijane, jeśli już były ----------
Function SafePage
  ReadRegStr $0 HKLM "Software\sTRXdr" "SafetyAck"
  ${If} $OldVer != ""
  ${AndIf} $0 == "1"
    Abort
  ${EndIf}
  !insertmacro MUI_HEADER_TEXT "$(SafeTitle)" "$(SafeSub)"
  nsDialogs::Create 1018
  Pop $0
  ${NSD_CreateCheckbox} 0 10u 100% 30u "$(SafeTot)"
  Pop $ChkTot
  ${NSD_OnClick} $ChkTot SafeUpd
  ${NSD_CreateCheckbox} 0 50u 100% 30u "$(SafeSwr)"
  Pop $ChkSwr
  ${NSD_OnClick} $ChkSwr SafeUpd
  GetDlgItem $0 $HWNDPARENT 1
  EnableWindow $0 0
  nsDialogs::Show
FunctionEnd
; ---------- 3.0.3 (t993u, t1029u/t1030u): informacja – ustawienia dźwięku dla emisji cyfrowych, nadzór operatora ----------
Function DigiPage
  !insertmacro MUI_HEADER_TEXT "$(DigiTitle)" "$(DigiSub)"
  nsDialogs::Create 1018
  Pop $0
  ${NSD_CreateLabel} 0 0 100% 84u "$(DigiAud)"
  Pop $0
  ${NSD_CreateLabel} 0 94u 100% 24u "$(DigiOp)"
  Pop $0
  CreateFont $1 "$(^Font)" "$(^FontSize)" 700
  SendMessage $0 ${WM_SETFONT} $1 0
  nsDialogs::Show
FunctionEnd
Function SafeUpd
  Pop $0
  ${NSD_GetState} $ChkTot $1
  ${NSD_GetState} $ChkSwr $2
  GetDlgItem $0 $HWNDPARENT 1
  ${If} $1 == ${BST_CHECKED}
  ${AndIf} $2 == ${BST_CHECKED}
    EnableWindow $0 1
  ${Else}
    EnableWindow $0 0
  ${EndIf}
FunctionEnd
Function SafeLeave
  ${NSD_GetState} $ChkTot $1
  ${NSD_GetState} $ChkSwr $2
  ${If} $1 != ${BST_CHECKED}
  ${OrIf} $2 != ${BST_CHECKED}
    Abort
  ${EndIf}
FunctionEnd

Function FinishShow
  ; 110u = pod polem „uruchom” (90u), nad linkiem 175u (2.0.0: bez instrukcji PDF)
  ${NSD_CreateCheckbox} 120u 110u 195u 12u "$(CoffeeText)"
  Pop $CoffeeCheck
  SetCtlColors $CoffeeCheck "${MUI_TEXTCOLOR}" "${MUI_BGCOLOR}"
  SendMessage $CoffeeCheck ${BM_SETCHECK} ${BST_CHECKED} 0
  System::Call 'UXTHEME::SetWindowTheme(p$CoffeeCheck,w" ",w" ")'
FunctionEnd

Function FinishLeave
  ${NSD_GetState} $CoffeeCheck $0
  ${If} $0 == ${BST_CHECKED}
    ; po polsku buycoffee.to (BLIK, przelew), inne języki buymeacoffee.com (karta)
    ${If} $LANGUAGE == ${LANG_POLISH}
      ExecShell "open" "https://buycoffee.to/sq9tn"
    ${Else}
      ExecShell "open" "https://buymeacoffee.com/strxdr"
    ${EndIf}
  ${EndIf}
FunctionEnd



; Zamyka sTRXdr.exe i czeka, aż proces zniknie (do 15 s), plus krótka pauza na zwolnienie COM/FTDI.
; Jeśli proces nie zejdzie – komunikat i Abort (instalacja / odinstalowanie się nie zaczyna).
Function CloseApp
  nsExec::Exec 'taskkill /IM sTRXdr.exe /F'
  Pop $R7
  StrCpy $R8 0
  close_loop:
    nsExec::Exec 'cmd /c tasklist /FI "IMAGENAME eq sTRXdr.exe" /NH | find /I "sTRXdr.exe"'
    Pop $R9
    ${If} $R9 != 0
      Goto close_gone
    ${EndIf}
    IntOp $R8 $R8 + 1
    ${If} $R8 >= 30
      MessageBox MB_ICONSTOP "$(ProcWaitFail)"
      Abort
    ${EndIf}
    Sleep 500
    Goto close_loop
  close_gone:
  Sleep 1000
FunctionEnd


; Zamyka sTRXdr.exe i czeka, aż proces zniknie (do 15 s), plus krótka pauza na zwolnienie COM/FTDI.
; Jeśli proces nie zejdzie – komunikat i Abort (instalacja / odinstalowanie się nie zaczyna).
Function un.CloseApp
  nsExec::Exec 'taskkill /IM sTRXdr.exe /F'
  Pop $R7
  StrCpy $R8 0
  un_close_loop:
    nsExec::Exec 'cmd /c tasklist /FI "IMAGENAME eq sTRXdr.exe" /NH | find /I "sTRXdr.exe"'
    Pop $R9
    ${If} $R9 != 0
      Goto un_close_gone
    ${EndIf}
    IntOp $R8 $R8 + 1
    ${If} $R8 >= 30
      MessageBox MB_ICONSTOP "$(ProcWaitFail)"
      Abort
    ${EndIf}
    Sleep 500
    Goto un_close_loop
  un_close_gone:
  Sleep 1000
FunctionEnd

Section "$(SecMain)" SEC_MAIN
  SectionIn RO
  Call CloseApp
  ; 2.0.0: kopia ustawień przed instalacją na starą wersję
  SetShellVarContext current
  ${If} ${FileExists} "$APPDATA\sTRXdr\sTRXdr.json"
    ${GetTime} "" "L" $0 $1 $2 $3 $4 $5 $6
    StrCpy $7 $OldVer
    ${If} $7 == ""
      StrCpy $7 "old"
    ${EndIf}
    CreateDirectory "$APPDATA\sTRXdr\backup"
    CopyFiles /SILENT "$APPDATA\sTRXdr\sTRXdr.json" "$APPDATA\sTRXdr\backup\sTRXdr-$7-$2$1$0-$4$5.json"
  ${EndIf}
  SetOutPath "$INSTDIR"
  File "${SRC}\sTRXdr.exe"
  File "${SRC}\LICENSE"
  Delete "$INSTDIR\FTDI-LICENCJA.txt"
  Delete "$INSTDIR\INSTRUKCJA-PL.pdf"
  Delete "$INSTDIR\INSTRUKCJA-EN.pdf"
  ; 2.0.0: dołączony rtl_tcp (RTL-SDR Blog V1.4.1, GPL-2.0) i Zadig 2.9 (GPL-3.0) – uruchamia je sTRXdr
  SetOutPath "$INSTDIR\rtl"
  File "${SRC}\rtl\rtl_tcp.exe"
  File "${SRC}\rtl\rtlsdr.dll"
  File "${SRC}\rtl\zadig.exe"
  ; 2.0.0: rsp_tcp V1.1.1 (RSPTCPServer, GPL-3.0) dla SDRplay RSP + libpthread (pthreads-win32, LGPL); bez sdrplay_api.dll
  SetOutPath "$INSTDIR\rsp"
  File "${SRC}\rsp\rsp_tcp.exe"
  File "${SRC}\rsp\libpthread.dll"
  SetOutPath "$INSTDIR\rsp\lite"
  File "${SRC}\rsp\lite\rsp_tcp.exe"
  File "${SRC}\rsp\lite\libpthread.dll"
  SetOutPath "$INSTDIR"
  WriteRegStr HKLM "Software\sTRXdr" "SafetyAck" "1"
  SetOutPath "$INSTDIR\licencje"
  File "${SRC}\licencje\*.txt"
  SetOutPath "$INSTDIR"
  ; język programu = język instalatora, tylko przy pierwszej instalacji
  ; (nie nadpisuj przy aktualizacji – użytkownik mógł już wybrać język w programie)
  IfFileExists "$APPDATA\sTRXdr\sTRXdr.json" skipLang
  IfFileExists "$INSTDIR\sTRXdr.json" skipLang
  ReadRegStr $0 HKCU "Software\sTRXdr" "Lang"
  ${If} $0 == ""
    ${If} $LANGUAGE == ${LANG_POLISH}
      WriteRegStr HKCU "Software\sTRXdr" "Lang" "pl"
    ${Else}
      WriteRegStr HKCU "Software\sTRXdr" "Lang" "en"
    ${EndIf}
  ${EndIf}
  skipLang:
  ; 2.0.0: instalator nie pyta o radio (wybór w programie: Ustawienia → Radio, otwierane przy pierwszym uruchomieniu)
  DeleteRegValue HKCU "Software\sTRXdr" "Radio"
  DeleteRegValue HKCU "Software\sTRXdr" "RadioStamp"
  WriteRegStr HKLM "Software\sTRXdr" "InstallDir" "$INSTDIR"
  WriteUninstaller "$INSTDIR\odinstaluj.exe"
  WriteRegStr HKLM "${UNK}" "DisplayName" "sTRXdr ${VER} (FT-710, FTDX101D, IC-7300)"
  WriteRegStr HKLM "${UNK}" "DisplayVersion" "${VER}"
  WriteRegStr HKLM "${UNK}" "Publisher" "SQ9TN"
  WriteRegStr HKLM "${UNK}" "URLInfoAbout" "https://www.qrz.com/db/SQ9TN"
  WriteRegStr HKLM "${UNK}" "HelpLink" "mailto:sq9tn.cq@gmail.com"
  WriteRegStr HKLM "${UNK}" "DisplayIcon" "$INSTDIR\sTRXdr.exe,0"
  WriteRegStr HKLM "${UNK}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${UNK}" "UninstallString" '"$INSTDIR\odinstaluj.exe"'
  WriteRegStr HKLM "${UNK}" "QuietUninstallString" '"$INSTDIR\odinstaluj.exe" /S'
  WriteRegDWORD HKLM "${UNK}" "NoModify" 1
  WriteRegDWORD HKLM "${UNK}" "NoRepair" 1
  WriteRegDWORD HKLM "${UNK}" "EstimatedSize" 30000
SectionEnd

Section "$(SecDesk)" SEC_DESK
  SetShellVarContext all
  CreateShortcut "$DESKTOP\sTRXdr.lnk" "$INSTDIR\sTRXdr.exe" "" "$INSTDIR\sTRXdr.exe" 0
SectionEnd

Section "$(SecMenu)" SEC_MENU
  SectionIn RO
  SetShellVarContext all
  Delete "$SMPROGRAMS\sTRXdr\Instrukcja PL.lnk"
  Delete "$SMPROGRAMS\sTRXdr\Manual EN.lnk"
  CreateDirectory "$SMPROGRAMS\sTRXdr"
  CreateShortcut "$SMPROGRAMS\sTRXdr\sTRXdr.lnk" "$INSTDIR\sTRXdr.exe" "" "$INSTDIR\sTRXdr.exe" 0
  CreateShortcut "$SMPROGRAMS\sTRXdr\Odinstaluj sTRXdr.lnk" "$INSTDIR\odinstaluj.exe"
SectionEnd

Function un.onInit
  SetRegView 64
  !insertmacro MUI_UNGETLANGUAGE
FunctionEnd

Section "Uninstall"
  Call un.CloseApp
  Call un.WhySend
  SetShellVarContext all
  Delete "$DESKTOP\sTRXdr.lnk"
  RMDir /r "$SMPROGRAMS\sTRXdr"
  Delete "$INSTDIR\sTRXdr.exe"
  Delete "$INSTDIR\LibFT4222-64.dll"
  Delete "$INSTDIR\ftd2xx.dll"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\FTDI-LICENCJA.txt"
  Delete "$INSTDIR\INSTRUKCJA-PL.pdf"
  Delete "$INSTDIR\INSTRUKCJA-EN.pdf"
  RMDir /r "$INSTDIR\licencje"
  RMDir /r "$INSTDIR\rtl"
  RMDir /r "$INSTDIR\rsp"
  Delete "$INSTDIR\odinstaluj.exe"
  RMDir "$INSTDIR"
  SetShellVarContext current
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "sTRXdr" ; „Uruchamiaj razem z systemem” (src/autostart_windows.go)
  MessageBox MB_YESNO|MB_ICONQUESTION "$(KeepData)" /SD IDNO IDNO keep
    RMDir /r "$APPDATA\sTRXdr"
    DeleteRegKey HKCU "Software\sTRXdr"
  keep:
  DeleteRegKey HKLM "${UNK}"
  DeleteRegKey HKLM "Software\sTRXdr"
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
!insertmacro MUI_FUNCTION_DESCRIPTION_END
