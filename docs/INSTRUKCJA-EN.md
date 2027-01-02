# sTRXdr 3.7.0 — user manual

**Console for Yaesu FT-710, FTDX101D, FTDX10, FTDX3000, FT-891 and Icom IC-7300, IC-7300MK2, IC-7610 transceivers (and others via Hamlib) · a program by SQ9TN**

Spectrum and waterfall (from the radio, an SDR or an S-meter sweep) with Peak Hold and colour palettes, a 3D spectrum, full CAT / CI-V control, receive with DSP filters, transmitting from the computer microphone, CW, FT8, FT4, PSK31, RTTY, SSTV, Winlink and FM 10 m modules, “who hears me” reports (PSK Reporter, RBN), an optional speech translator, a contest log, and operation over the internet (server at the radio, client: a second computer or a phone).

Items marked **“to be confirmed”** have to be checked on your radio — see the tester questionnaires (chapter 26). Contact the author: **sq9tn.cq@gmail.com** (also from the program: ⚙ Settings → Contact).

**New in version 3.7.5** (version with fixes; get it in ⚙ Settings → Version → **Check for a version with fixes**):

- **METEO** — weather maps and weather teletype from shortwave, with a timetable under the “i” button (17.8).
- **Log fields in the middle** — a handier bottom bar, good for contests; bring the old layout back in Settings → Appearance (14.3).
- **Ham Radio Deluxe Logbook** — when Logbook calls, the program connects the radio by itself (6.3).
- **Fixes** — LSB and USB match the band after a band click, non-English letters in the log from QRZ, the SWR sweep no longer leaves the radio at 5 W.

**New in version 3.7.2** (version with fixes; get it in ⚙ Settings → Version → **Check for a version with fixes**; not in 3.7.0 yet):

- **Sending the log to LoTW, eQSL and Club Log** — step by step, from creating an account (14.1).
- **QSL card with the globe** — for printing, e-mail or a messenger (13.11).
- **Log globe** — your contacts on the Earth, history playback and a video (13.10).
- **Ham Radio Deluxe Logbook** — can take the frequency and mode from sTRXdr (6.3).
- **AUTO and max ALC** — gentler level reduction and your own ALC limit (17.2).
- **Your own keyboard shortcuts** (22), **thunderstorm warning** (20.4), **your own locator base** (14.2); Hunt notifications wait until you close them (13.8).

**What is new in version 3.7.0** (details in the chapters in brackets):

- **Other radio (Hamlib)** — the buttons your radio knows now work: NB, DNR, DNF, AMP, ATT, AGC, WIDTH, SPLIT, VFO-B and bands; the others are greyed out. PO, ALC and COMP meters were added, and SWR also shows when you transmit with the radio's own microphone (4.6).
- **TX level** — a slider for FT8, FT4, PSK31, RTTY and SSTV. With **AUTO** on, the program lowers the sound by itself when ALC is too high (17.2).
- **FT8/FT4 waterfall in the large area** — the ⇤ button in the list header (17.2).
- **Waterfall** — smoother on Icom radios, and the VFO marker in FIX follows the knob smoothly. In FIX the picture stays still while transmitting. New options: the filter band on the waterfall and “Sharp waterfall” (12.5).
- **Hunting 🎯** — past expeditions also count when the log has no DXCC numbers. Load your log again after updating (13.8).
- **Version with fixes** — a button in Settings → Version for getting a fix before the public release (20).
- **Fixes** — the “Enable” button in PSKR works; an enlarged separate log window no longer returns to the program by itself; tabs shown in place of the hidden spectrum no longer cover Settings; the time in the QSO editor is always UTC in 24-hour format.

**What was new in version 3.6.1:**

- **FT8 and FT4** — a long DX spot list could freeze the window for a few seconds, and the program then cut the transmission. The list is now much lighter (24).
- **Other radio (Hamlib)** — the CAT connection no longer drops every few seconds when the radio does not know one of the readings (volume, RF, squelch) (4.6).
- **Hide spectrum and waterfall** — a new option for radios without a spectrum: place tabs there, and the program remembers the layout (12.5).
- **Hunting 🎯** — entities in your log are now also worked out from the DXCC number, so past expeditions such as Bouvet count. After updating, load the log again: download from QRZ or Import (13.8).
- **Fixes** — a module switched on right after the CAT connection no longer turns itself off; in the Hamlib profile the previous power and mode return when a module is switched off; uninstalling shows the author's address (3.2).

**What was new in version 3.6.0:**

- **DX globe** — a 3D globe in its own window shows who hears whom right now, the aurora, and day and night, and an advisor suggests the best band. Each station card has a “Tune to…” button (13.9).
- **Hunting 🎯** — enter the calls you are after, or switch on the bell next to missing DXCC entities (the program works out the ones you have from your log). You get an alert when the station appears in the Cluster; choose phone, CW or digital modes (13.8).
- **Propagation on the band buttons** — a coloured bar under each band shows the predicted conditions at your location (SFI, Kp, time of day) (9).
- **CW** — the decoder learns the sender’s speed and spacing, so strong stations show far fewer “_”. When a call sign is uncertain, the program suggests one from the cluster, and the partner’s call you clicked is always set apart from the rest of the text (17.1.2).
- **Faster tuning** — click a VFO digit and turn the wheel, or hold the mouse on the spectrum and move it sideways. There is also a new 5 kHz step (9).
- **QRZ log** — new QSOs can go to QRZ Logbook by themselves, and a button downloads your whole log into the program (needs an API key and a QRZ.com XML subscription). Export asks whether to save only the new QSOs (14).
- **Your own spot** — the “Spot” button next to the log sends the call and frequency to the DX cluster; the program always asks first (14).
- **Weather and tools** — the CW assistant can fetch the weather for your locator by itself, and Settings have a “Useful tools” tab (20).
- **VAD gate** — a **Speech sensitivity** slider (13.2.1).
- **Antenna heading** — the CALL field shows the distance and heading, also when the station gave no locator (then approximately, to the centre of the country) (14).
- **SSTV** — new modes PD160, PD240 and PD290 (17.4).
- **Program settings backup** — all settings in one file, for example before changing computers (without passwords and the PIN) (21).
- **Log by e-mail** — “Zip logs to send” opens the folder with the file and a new message to the author at once (24.3).
- **Windows** — the VFO-A ↔ VFO-B size slider also changes the width of the displays (12.5), and after each update the program shows a short list of what is new (4.2).
- **Watch** — the S-meter moves smoothly; install the new app (30.5).
- **Fixes** — JTDX and other programs work with the IC-7300 after sTRXdr is closed; when the radio is switched on, receive moves to its sound card by itself; chats stay put while you read older text; the DX list also works without a spectrum; settings you typed no longer vanish before saving (24).

**What is new in version 3.5.0:**

- **FTDX10 and FTDX101D spectrum from the radio** — through a small board (ESP32-S3, STM32 or RP2040) in the ACC socket, with a choice of four ready-made projects. Tested on a live FTDX10 with the DX10 Console board; the FTDX101D and the other boards await tests on a live radio (12.8).
- **Windows return the way you left them** — the main window remembers its size and place, the S-meter opens where it last stood, and a detached tab opens beside the panel and no longer snaps back by itself (12.7).
- **Phone** — tap the frequency to type it in; the PTT button is always fully on the screen, also in landscape, and on newer Android versions the system bars no longer cover it. Install the new app (APK) as well (19.4).
- **FM 10 m through repeaters** — also on Icom radios (IC-7300, IC-7300MK2, IC-7610) and in the “Other radio (Hamlib)” profile. A new feature, not yet tested on a real radio (17.5).
- **First start** — a new installation asks you to choose your radio and no longer requires FTDI drivers or the FT4222 library from people who do not have an FT-710 (4.2).
- **CAT connection** — mode, WIDTH and power changed right after connecting work at once (6.2).
- **AUDIO tab** — open in two windows shows the same settings in both (13.2).
- **New Year’s S-meter** — turns itself on until 15 January; click to change it (10).

**What is new in version 3.4.0:**

- **Stability on Windows** — the cause of the program closing at random with a COM port connected has been removed. The update is recommended for everyone.
- **Save CPU** — the spectrum, waterfall, 3D and S-meter are drawn about 30 times per second, so the program loads the computer much less. On from the start, can be switched off; **Glow** is now off by default (12.5).
- **SSTV** — detects the mode also without a header (switched on mid-image), has a manual mode choice, and sets the filter and sideband in the radio by itself (17.4).
- **PTT via the RTS or DTR line** — for radios in the Hamlib profile without PTT via CAT, e.g. IC-725. A new feature, not yet tested on a real radio — make the first test into a dummy load (4.6).
- **FT8 / FT4** — long and special-event calls (e.g. SN100PZK) are sent in full in CQ, in the call and at the end of the contact (17.2).
- **FTDX101** — WIDTH filter up to 4 kHz.
- **Windows** — the main window, the S-meter and detached modules return to their monitor; Settings can be moved and remember their place and size (12.7).

**What is new in version 3.3.5:**

- **Christmas S-meters** — a Christmas tree, a snowman, Santa's sleigh and New Year's Eve; they appear by themselves from 1 December to 15 January, then your own style returns (10).
- **Auto RF Gain** — a click on the **RF/SQL** label sets the RF gain to the noise level, another click restores the previous setting (11).
- **Antenna rotor** — turning the antenna through rotctld from the Hamlib package, with a dial and a map; off by default. A new feature, not yet tested on a real rotor — watch the antenna during the first tries (6.4).
- **CB channels** — the **CB ▾** list under the VFO-A bands (9).
- **Windows** — after a start they return to their monitor and size, also when they filled the whole monitor (12.7).
- **FT-710 spectrum** — no delay after the window has been minimised or covered.
- **Start with the system** — a switch in ⚙ Settings → Version (3.2).
- **Spectrum and audio presets** — the file is named the way you describe it; files from the folder also appear in the list next to **Load** (12.6, 13.2).
- **Log** — city and country under the entry (13.5).

**What is new in version 3.3.0:**

- **🎯 Hunting** — a notification on the computer, phone, watch and Android Auto when a call from your list or a missing DXCC entity appears in the Cluster (13.8).
- **Black box** — a new player under one large button: waveform, seeking, slower playback, loop, WAV export (15).
- **S-meter** — 10 new styles with a glass cover, and a separate S-meter window (⧉) with PO / SWR / ALC / COMP (11, 12.7).
- **3D spectrum** — a new depth grid that follows the perspective, no longer brightens while transmitting, AUTO-HOLD by default, ready-made 3D and audio presets (12.6, 13.2).
- **Winlink** — the radio sound card is picked from a list (17.7).
- **Firefox** — choosing the monitor and modulation sound card works in this browser too (29.1).

**What is new in version 3.2.0:**

- **FT4** — a new tab in MODES next to FT8: a faster mode (7.5 s periods) with the same automation as FT8 (CQ, Auto TX, sequence, log). Switching the module on retunes the radio to the FT4 frequency of the band and sets it up as for FT8 (17.8).
- **PSKR — who hears me** — a tab next to DX: stations around the world that receive your signal (PSK Reporter for FT8/FT4/PSK/RTTY, RBN for CW), with distance, report and a map (13.7).
- **CAT server** — sTRXdr together with JTDX, WSJT-X and Log4OM on one radio (6.3).
- **Black box** — the last 60 s of receive always at hand, playback, protected recordings with a description (15).
- **Audio presets and 3D spectrum presets in files** — export, import and a folder for swapping with friends; the program tells audio and spectrum files apart by itself (13.2, 12.6).
- **3D spectrum**: the S-meter line hides behind stronger bands, fixed S1…S9+60 scale, depth scale fixed / AUTO / AUTO-HOLD, a tidier 3D Adjustments window with a picture and presets, a short description of every option (12.6).
- **FT8**: a second decoding pass (subtracting decoded stations) — about 13% more decodes, weak stations next to strong ones; a correct SNR report also for strong signals (17.2).
- **CW**: a decoder more robust to noise and fading (QSB), correct word spacing with Farnsworth sending (stretched gaps); the chat splits text into turns and recognises who is sending (17.1).
- **RTTY**: better reception when one tone fades (ATC) (17.6).
- **Receiver**: **AF** (radio volume) and **RF/SQL** sliders that follow the radio knobs; a clear **MAIN | SUB** switch on the FTDX101D (11).
- **Spectrum HOLD**, **station profiles** (several radios), a **VFO-A ↔ VFO-B size** slider, fitting the window to smaller screens (12.4, 4.3, 12.5, 4.5).
- **Tab board** (after detaching the spectrum): also PSKR and FT4; AUDIO always in the first column (12.7).
- **No more “beta”**: the FTDX10, FTDX3000, FT-891, IC-7300MK2, IC-7610 radios, the Hamlib profile and the Linux and macOS versions are a full part of the program (4.6, 29, 31).
- **The PDF table of contents is clickable** — clicking a chapter jumps to its page; the PDF reader also shows chapter bookmarks on the left.

**What is new in version 3.1.0:**

- **3D spectrum** — the **3D** button next to CENTER/FIX: the waterfall as a landscape in depth, gluing of SSB station ribbons, VFO glass, S-meter scale in depth, the **⚙ 3D settings** window (12.6).
- **Detachable windows** — the spectrum and the DX, AUDIO, QMB and LOG tabs can be moved to a separate window (e.g. to a second monitor), the spectrum also to full screen; the program remembers where they were (12.7).
- **Yaesu FT-891** — a new model with CAT control; spectrum from an external SDR (4.6).
- **VAD gate AUTO** — the gate threshold and depth follow the band noise automatically, levels 10 / 15 / 20 / 30 / 40 dB (13.2.1).
- **Tab board** — while the spectrum is in a separate window, any tabs can be laid out side by side in its place: DX, AUDIO, TX, MODES, QMB, LOG (12.7).
- The **SWEEP** tab is gone from the right panel on the computer — the S-meter sweep is switched on in ⚙ Settings → Radio (12.3).
- **Icom**: the waterfall also works in the radio's SCROLL-C/SCROLL-F scope mode (e.g. IC-7300MK2); entering the radio MENU while the program is connected is no longer interrupted; connection hints for the IC-7300MK2.
- **Hamlib**: maximum power read from the radio; a message when the radio rejects PTT.

**What is new in version 3.0.5:**

- **Anonymous usage statistics** (once a day: random installation number, version, system, radio model; no call sign or personal data; can be turned off) (3.2).
- The **Display** tab is now part of the **Appearance** tab.
- **Set radio clock** button, the **peak** group (Peak Hold colour and style) in the bar above the spectrum, Peak Hold dots in the sweep spectrum.
- **Icom, 10 m FM through a repeater**: fixed transmit frequency offset.
- **macOS**: fixed microphone permission (Chrome no longer closes when transmitting).
- **Security**: updates only from the official sources with a file checksum check; protection against commands from foreign web pages in the browser; Android Auto accepts commands only from trusted apps.
- Downloads and manuals are now on **GitHub Releases** (the buttons on the program website work as before).

**What is new in version 3.0.2** (details in the chapters in brackets):

- **CW on FTDX101D and FTDX10** — sending from the CW module by keying DTR on the radio's second USB port (Standard COM, the **Port CW** field) (17.1.3).
- **macOS version (beta)**: one app for Mac computers with Intel and Apple M processors (31).
- **Linux version (beta)** (x86_64): a single AppImage file with the same features as Windows (29).
- **Phone — LEVEL tab**: large full-width “spectrum level” and “range” sliders, spectrum and waterfall each taking half of the height (19.4).
- **Phone — receive muted while transmitting**: during your own transmission the phone speaker goes silent, with no PTT delay (19.4, 30.3).
- **Android app** (phone): background listening with the screen off, PTT by holding the volume button, connection profiles, 8 tuning steps (30.1–30.3).
- **Android Auto**: listening and tuning from the car, no transmitting (30.4).
- **Wear OS**: crown or bezel as the VFO knob, S-meter, PTT by holding on the watch (30.5).
- **Volume boost** 0…+12 dB in the AUDIO panel (13.2) and **VAD lookahead** next to the gate and hangover (13.2.1).
- **One diagnostic log** `sTRXdr-diag.txt` — the only file to send to the author; on a hang the program records what happened itself (24.3).
- **FM 10 m**: fixed setting of the repeater frequency and the radio returning to its previous settings when you leave the module (17.5).
- **Project supporters** — a scrollable list of callsigns in ⚙ Settings → Version (20.2).
- **Yaesu power reset** after the computer has run for a long time without the radio switched on — a new troubleshooting entry (28.20).
- **Stability fixes**: hangs when disconnecting CAT, with PTT and when saving files, plus data races.

**What's new in 2.2.1 and 2.2.2** (details in the chapters in brackets):

- **Four new radios in beta:** Yaesu **FTDX10**, Yaesu **FTDX3000**, Icom **IC-7300MK2**, Icom **IC-7610**, plus the **"Other radio (Hamlib)"** profile for hundreds of other transceivers (4.6, 23).
- **RTTY** 45.45 Bd / 170 Hz in the MODES tab (17.6) and **Winlink** — e-mail via Pat + ardopcf or Telnet (17.7).
- **9 interface languages:** Polish, English, German, Arabic (right-to-left), Russian, Italian, French, Spanish, Portuguese (20.1).
- **Font colour** selectable from a palette in ⚙ Settings → Appearance (20.1).
- **Phone:** **SPAN** buttons under the spectrum plus **−** / **+** (19.4).
- **Auto-update** in the **Version** tab — "Check for updates" button (20.1).
- **Fast in-band SWR sweep** — one transmission, 41 points, about 7–10 s (20.1).
- **Speech translator** — 12 target languages (13.6); new entries in chapter 28 (Winlink, Hamlib, update).
- New program icon (window, taskbar, installer).

**What is new in version 2.2.0** (details in the chapters in brackets):

- **Warning about a wrong “Output to the radio”** — the field is now also visible in the Audio tab, and the program will not transmit FT8 / PSK31 to a sound card other than the radio’s (chapters 3.5 and 28.2).
- **Appearance and colour palettes** — waterfall background, accent colour, dark ↔ light slider, a “Reset appearance” button, coloured Peak Hold and peak dots above the spectrum (12.5).
- **CW** — retuning by the band plan is off by default; improved decoder with pre-roll and a weak-signal mode (17.1.6).
- **The radio returns to its own settings** (PROC etc.) after leaving a digital mode, even if you leave during transmission (28.9).
- **DSP filters and the VAD gate** — a short explanation (13.2.1).
- **Speech translator** (optional, local, off by default) — chapter 13.6.
- **Phone over Tailscale** — **Copy** buttons next to the Tailscale address and the program folder (19.3).
- **Troubleshooting** — a new, extended chapter 28 at the end of the manual: symptom → cause → how to fix, step by step.

<div class="toc" markdown="1">

**Table of contents**

1. What sTRXdr is
2. Requirements
3. Installation
4. Start order, choosing the radio and first start
5. Radio menu settings
6. Drivers and the CAT connection
7. Audio (from and to the radio)
8. Main window — overview
9. VFO-A, VFO-B, bands and tuning
10. S-meter and meters
11. Mode, filter, radio receiver and transmitter
12. Spectrum and waterfall
13. Side panel
14. Log at the bottom, station data, export
15. Bottom bar
16. Transmitting from the computer microphone — step by step
17. Modules — the MODES tab
18. Contests and Cabrillo
19. Operation over the internet: server and client
20. Settings — all tabs
21. Radio settings backups and restore
22. Keyboard shortcuts
23. Limitations of each radio
24. Symptom table and reporting problems
25. When Windows Defender blocks sTRXdr
26. Tester questionnaires
27. Program files, licences
28. Troubleshooting
29. The Linux version
30. Android apps: phone, Android Auto and Wear OS
31. The macOS version

</div>

---


## 1. What sTRXdr is

**sTRXdr** is a console for amateur transceivers that runs in a Chrome window. It supports **eight radios** directly, and other models through Hamlib:

| Radio | Control | Spectrum and waterfall |
|---|---|---|
| **Yaesu FT-710** | CAT over USB (38400, 2 stop bits) | from the radio (FT4222H chip, FTDI driver) or SDR / sweep |
| **Yaesu FTDX101D** | CAT over USB (38400, 1 stop bit) | **no spectrum over USB** — board on the ACC socket (12.8), external SDR (IF OUT / RX OUT) or S-meter sweep |
| **Icom IC-7300** | CI-V over USB (115200, address 94h) | from the radio over CI-V (command 27) or SDR / sweep |
| **Icom IC-7300MK2, IC-7610** | CI-V over USB (4.6) | from the radio over CI-V (command 27) or SDR / sweep |
| **Yaesu FTDX10** | CAT over USB (38400, 1 stop bit) | no spectrum over USB — board on the ACC socket (12.8), external SDR or S-meter sweep |
| **Yaesu FTDX3000, FT-891** | CAT over USB (4.6) | external SDR or S-meter sweep |
| **Other radio (Hamlib)** | through `rigctld` (4.6) | external SDR or S-meter sweep |

Common features: a large spectrum and waterfall with Peak Hold, a virtual VFO knob, receive with the program's DSP filters, transmitting from the computer microphone (PTT only by holding), the **CW (chat), FT8, FT4, PSK31, RTTY, SSTV, Winlink and FM 10 m** modules, a log with ADIF/Cabrillo export and QRZ, DX cluster with the DX globe and Hunting, “who hears me” reports (PSKR), and **operation over the internet** (server at the radio, client: a second computer or a phone).

The author only has the FT-710 at hand. The other radios were programmed from the official Yaesu and Icom manuals and user reports, so **some things have to be confirmed on your radio**. They are marked **“to be confirmed”** in this manual and have separate items in the tester questionnaire (chapter 26). The program runs on Windows 10 / 11 (64-bit) and also on Linux x86_64 (chapter 29) and on macOS (chapter 31); for remote operation there are apps for Android, Android Auto and Wear OS (chapter 30).

**What the program does not do:** no JS8, no control through the ACC cable / SCU-LAN10 (from ACC only the FTDX10 and FTDX101D spectrum is received: 12.8), it sends nothing to the DX cluster by itself (a spot goes out only after you click **Spot** and confirm: 14), and it transmits nothing without your consent in the settings.

**Differences from s710dr:** s710dr was an earlier program for the FT-710 only. sTRXdr adds radio selection, FT8 with the new Auto TX and watchdog behaviour, new modules (FT4, PSK31, RTTY, SSTV, Winlink, FM 10 m), SDR spectrum sources and sweep, and the **client / server** mode. Importing s710dr settings: chapter 4.4.

---

## 2. Requirements

- **Computer:** Windows 10 or 11, 64-bit, **or Linux x86_64** (chapter 29), **or macOS 13 or newer** on a Mac with an Intel or Apple M processor (chapter 31). **Chrome** (recommended), Chromium or Edge — the program opens in its own window without browser bars.
- **Radio** with a USB cable (ordinary USB A–B) connected to the computer. Radio USB driver: **Silicon Labs CP210x** (from the Yaesu / Icom website; chapter 6).
- **For the FT-710 spectrum:** the FTDI D2XX driver and the LibFT4222-64.dll library (chapter 3.3). Other radios need nothing extra for CAT and audio.
- **Internet** (optional): NTP time for FT8, DX cluster, PSK Reporter, the DX globe, QRZ / HamQTH, translation in the speech translator (13.6), and above all remote operation (Tailscale — chapter 19). The “No internet connections” switch (⚙ Settings → Phone / Internet) turns off all outgoing connections of the program.
- **Phone / tablet** (optional): Chrome (Android) or Safari (iPhone) or the **Android app** for Android 8.0 or newer (chapter 30); a Wear OS 3+ watch; the Tailscale app.
- The full radio manual (Operation Manual / CAT Manual / user manual) — for setting the radio menu.

---

## 3. Installation

The program is installed **only with the installer** `sTRXdr-3.7.0-setup.exe`. Download it from the program website **https://strxdr.netlify.app** (download button). Later versions can be installed with **Check for updates** in the **Version** tab (20.1).

### 3.1 Step by step

1. Run the installer with a double click. Windows may show **SmartScreen** (“Windows protected your PC”) — the program has no paid digital signature. Click **More info → Run anyway**. Accept the User Account Control (UAC) prompt — installing into `C:\Program Files` needs administrator rights. If Defender removes the file: chapter 25.
2. **Installer language:** Polski or English (the same choice sets the program language on first start).
3. **Welcome** page and **licence** (GPL-3.0) → Next.
4. **Components:** *sTRXdr (program)* (required), *Desktop shortcut*, *Start menu shortcuts* (required).
5. **Destination folder:** by default `C:\Program Files\sTRXdr`.
6. **Transmit safety:** the installer requires ticking **two boxes**: that you will set the radio **TOT** (Time-Out Timer, chapter 5), and that before transmitting from the program you will check the antenna and SWR. Until then Next is disabled. On an update the question appears only once.
7. **Digital modes:** short information about the radio sound card settings → Next.
8. **Install** → at the end you can start the program right away (first-run wizard). “Buy the author a coffee” is ticked by default: “Finish” opens the coffee page. You can untick it.

The installer does not ask about the radio or the FTDI drivers. You choose the radio in the program (4.2 and 4.3), and the FTDI drivers are needed only for the FT-710 spectrum (3.3).

### 3.2 Update and uninstall

- **Check at startup:** a few seconds after start the program quietly checks for a newer version (nothing happens without internet). If there is one it asks “Version X.Y.Z is available – install?”: **Yes** = download and install as with “Check for updates”, **Later** = ask at the next start, **Skip this version** = do not ask about it again. The **Check at startup** switch is in ⚙ Settings → **Version** (on by default). Updating is blocked while transmitting. The Android app asks the same way; **Yes** opens the download of the new APK.
- **Start with the system:** a switch in ⚙ Settings → **Version** (Windows, Linux and macOS; off by default). When on, sTRXdr opens by itself after you sign in to the computer. On Windows, uninstalling the program removes this setting. On a Mac, move sTRXdr to the Applications folder first, and turn the switch off before you delete the program. If you move the program elsewhere, turn it on again.
- **Remote station after a power cut:** for the station to come back by itself you need: the computer starting when power returns (BIOS), automatic sign-in to the system, *Start with the system*, **connect automatically on start** (⚙ Settings → CAT) and the radio switched on. The program keeps trying to connect CAT until it succeeds. Test this at home before you leave.
- **Anonymous statistics (since 3.0.5):** once a day the program sends to strxdr.netlify.app: a random installation number (not derived from anything on the computer), the program version, the system, the radio model and whether the previous run ended with a crash (and of which version). The country (e.g. PL) is determined by the website from the connection; **the IP address is not stored**. The program **does not send** the call sign, locator, log, passwords or any other personal data. This shows which radios and systems the program runs on and whether a new version crashes. Statistics are on by default; after an update the program tells you about them once (**Turn off** button). You can also turn them off in ⚙ Settings → **Version** → *Anonymous usage statistics*. Since 3.3.0 the program also reports a click on the coffee link: just the click and its place (window, button, phone), without the installation number; the same switch turns it off. From version 3.7.5 it also reports the use of the **Check for a version with fixes** button: the click, the consent to install, a successful installation and the number of that version, also without the installation number. In offline mode nothing is sent.
- **Update:** run the new installer. It detects the older version, **keeps your settings** and saves a copy of them in `%APPDATA%\sTRXdr\backup`.
- **Uninstall:** Windows Settings → Apps → sTRXdr, or the “Uninstall sTRXdr” shortcut in the Start menu (`odinstaluj.exe`). At the end it asks whether to remove the settings, QSO log and recordings too (`%APPDATA%\sTRXdr`). **No** = keep (recommended). Since 3.5.0 it starts with a voluntary question about the reason. Above it is the address sq9tn.cq@gmail.com (from version 3.6.1): if something does not work, just write and we will fix it. “I prefer not to say” is selected by default and then nothing is sent. If you pick a reason, only the reason and the program version go to strxdr.netlify.app, and the website adds the date and country; no installation number, no call sign, and the IP address is not stored. This choice is independent of the statistics switch.
- The program data live outside the installation folder, so uninstalling without removing data loses nothing.

### 3.3 FTDI drivers for the FT-710 spectrum

The built-in FT-710 spectrum (FT4222H chip) needs two libraries that the **installer does not contain** (FTDI licence):

1. **ftd2xx.dll** — install the D2XX driver from https://ftdichip.com/drivers/d2xx-drivers/ (the “CDM… setup executable”). It installs the library into Windows.

2. **LibFT4222-64.dll** — download the LibFT4222 for Windows zip (version 1.4.8), direct file:
   https://ftdichip.com/wp-content/uploads/2025/06/LibFT4222-v1.4.8.zip
   Official list (the **Downloads** tab → “LibFT4222 Windows Library”):
   https://ftdichip.com/products/ft4222h/#tab-downloads_tab
   Unpack the archive. From the folder `LibFT4222-v1.4.8\imports\LibFT4222\dll\amd64` copy `LibFT4222-64.dll` into the program folder **`C:\Program Files\sTRXdr`** (where `sTRXdr.exe` is). Or in the program: ⚙ Settings → Radio → **Pick the folder with FTDI libraries** — the program finds and checks the files itself.

You can add the libraries at any time. Without them only the built-in FT-710 spectrum does not work; CAT, audio and the other spectrum sources do. **Other radios (e.g. IC-7300, FTDX101D) do not need these libraries** — if the program asks for them, choose your radio in ⚙ Settings → Radio and click **Save and apply**.

No need to look for the program folder: the window asking for the library and ⚙ Settings → Radio (next to “Pick the folder with FTDI libraries”) have an **📁 Open program folder** button (3.2) — it opens the folder with `sTRXdr.exe`, where you paste the file.

### 3.4 Where things are

- Program: `C:\Program Files\sTRXdr` (`sTRXdr.exe`, `odinstaluj.exe`, licences).
- Data: `%APPDATA%\sTRXdr` (chapter 27), also your own locator base `sTRXdr-lokatory.txt` (14.2).
- The program window profile (Chrome): `%LOCALAPPDATA%\sTRXdr`; speech translator model (optional): `%LOCALAPPDATA%\sTRXdr\whisper` (13.6).

### 3.5 Quick start (a few minutes)

1. **Install** the program with the installer (chapter 3.1). During installation confirm that you will set the TOT in the radio and check the antenna.
2. **Set the radio menu** (chapter 5) and **switch the radio on**, only then start the program (4.1).
3. Start **sTRXdr** with its shortcut. The program opens in a **separate Chrome window** (“--app” mode, no browser bars) with its **own isolated profile** in `%LOCALAPPDATA%\sTRXdr` — it does not mix with your bookmarks and passwords. On the first start the wizard guides you (4.2).
4. ⚙ **Settings → CAT**: choose the **COM port** (Yaesu: *Enhanced COM Port*; IC-7300: CP210x) → **Connect CAT** (6.2).
5. ⚙ **Settings → Audio**: **input** = *Microphone (USB Audio CODEC)*, **Output to the radio** = *Speakers (USB Audio CODEC)*. The “Output to the radio” field is visible **both in the Audio tab and in the Transmit tab** — it is one and the same setting. Click **Start** in the AUDIO panel (chapter 7).
6. **Transmitting** (off by default): ⚙ Settings → Transmit → consent. Safety: **PTT works only while held** (release = receive), the **watchdog** stops transmitting when the window stops confirming “held”, and the **single-transmission time limit** (180 s by default) switches the transmitter off by itself (16.4).
7. Something does not work? Go to chapter **28 — Troubleshooting**.

### 3.6 Linux, macOS and the Android apps

On Linux you run the program from an AppImage file — chapter 29. On a Mac you unzip the file and drag the sTRXdr app to the Applications folder — chapter 31. The phone, Android Auto and Wear OS apps are downloaded as APK files from the program website and installed from outside the store — chapter 30.

---

## 4. Start order, choosing the radio and first start

### 4.1 Radio first, then the program

1. Connect the radio to the computer with the USB cable.
2. **Switch the radio on** and wait until it has started. Windows then creates the COM ports and the “USB Audio CODEC” sound card (chapters 6 and 7).
3. **Only then start sTRXdr.** The program picks the COM port automatically (if “connect automatically on start” is set in the CAT settings).
4. When you finish: close the program (**Quit** button), then switch the radio off.

If the program was started before the radio was switched on — click ⚙ Settings → CAT → **Connect CAT** (or restart the program). The wrong order breaks nothing, but CAT and audio need to see the ports that appear only after the radio is on.

Since version 3.6 the audio moves by itself: when you switch the radio on while the program is running, receive changes to the radio’s sound card (also after switching the radio off and on again).

### 4.2 First start (wizard)

![First-start wizard](zrzuty/en-kreator.png)

On first start a **wizard** opens (you can close it with ✕ and return to the settings later):
1. **Language** — Polski / English. The other languages (nine in total) can be chosen later from the list in the window header.
2. **Your station** — callsign, locator (e.g. JO90MT), name. Used in CW, FT8, the log and export.
3. **Radio audio** — input: *Microphone (USB Audio CODEC)* (this is receive from the radio), output: your speakers or headphones. The USB sound card has the same name in Yaesu and Icom radios (the FT-891 has none: 4.6).
4. **PC microphone** — the microphone for transmitting and the output to the radio, *Speakers (USB Audio CODEC)*. Transmitting itself is enabled separately (chapter 16) — it is off by default.
5. **Phone and remote access** — short information (chapter 19).
6. **Done** — tooltips appear when you hover over an element for 2 s.

The wizard **does not choose the radio**. When you close it, ⚙ Settings → **Radio** opens: choose your radio and click **Save and apply** (4.3). You see “Choose your radio” above the spectrum until then, and the program does not look for the FT-710 spectrum libraries. When you connect CAT to an FT-710, the program takes that radio as chosen.

**Not working? Check:** the wizard did not appear — it opens only on the first start; set the same things in ⚙ Settings → **Station & QRZ**, **Audio** and **Radio**.

**Program window:** sTRXdr opens in its own Chrome (or Edge) window without browser bars. **Closing the window or the “Quit” button ends the program**, including the browser processes and audio. Starting the shortcut again only shows the existing window.

**Welcome window** (since 3.6 in every new version): a short list of what is new, the author’s address and a request for support. **Yes** and **No** close it until the next version, **Later** shows it again at the next start.

### 4.3 Choosing the radio (Settings → Radio)

![Settings — Radio (FT-710)](zrzuty/en-ust-radio.png)

⚙ Settings → **Radio**:

1. **Radio:** Yaesu FT-710 / FTDX101D / FTDX10 / FTDX3000 / FT-891, Icom IC-7300 / IC-7300MK2 / IC-7610 or **Other radio (Hamlib)** (4.6).
2. *(Icom radios)* **CI-V address (hex):** IC-7300 = 94h, IC-7300MK2 = B6h, IC-7610 = 98h; the program fills it in when you change the radio (on the IC-7300: MENU → SET → Connectors → CI-V → CI-V Address). It must be the same in the radio and in the program.
3. *(FTDX101D only)* **VC TUNE:** the “Set VC TUNE on connect” field (VT command — experimental, **to be confirmed on the radio**) and separately MAIN / SUB. It works only if you have the VC-Tune installed.
4. **Spectrum and waterfall:** the spectrum source (chapter 12).
5. **Save and apply.** Changing the radio does not need a reinstall; the program switches. Module settings (FT8, PSK31, SSTV, CW) are remembered **separately for each radio**.

Functions the selected radio lacks are **hidden in the interface** (e.g. CONTOUR/APF on the IC-7300, the span control where the span is set on the radio). The differences are in chapter 23. Changing the radio sets the default port speed (table in 6.2), restores the **automatic COM port choice** (a different USB cable) and picks the spectrum source: built-in for a radio that sends its spectrum over USB, “no spectrum” for the others — then choose an SDR, the ACC board or the sweep (chapter 12).

![Settings — Radio (IC-7300)](zrzuty/en-ust-radio-ic7300.png)

**Several transceivers — profiles (3.2).** At the bottom of ⚙ Settings → Radio there is a **Radio profiles** section. Set up the first radio (radio, spectrum, port and speed in the CAT tab), click **Save as profile** and give it a name, e.g. “FT-710 home”. Then set up the second radio and save it as another profile. Switch with the **Switch** button or from the list on the **top bar next to “Connect CAT”** (the list appears once you have at least two profiles). The program asks for confirmation, disconnects CAT and connects to the chosen radio.

- A profile keeps: radio model, CI-V address, spectrum source and SDR settings, Hamlib settings, CAT port, speed and RTS, auto-connect, CW port and RIG/ANT/PWR from Station. Module settings (FT8, CW…) are already kept separately for each model.
- Changes made in the profile in use (e.g. a different port) are saved into it automatically when you switch to another profile.
- Switching is blocked while transmitting and while a module (FT8, CW…) is on — turn the module off first.
- The S-meter sweep must be turned on again after switching (it retunes the VFO, so it always needs consent).
- 🗑 deletes a profile; the current radio settings stay as they are. At most 20 profiles.

**Not working? Check:** switching is blocked — release PTT and turn the module off (FT8, CW…); no connection after switching — the second radio must be on and plugged in, and the profile must hold its port (⚙ → CAT, correct the port, **Connect CAT**).

### 4.4 Importing s710dr settings and running both programs

- **Import:** on the **first** start of sTRXdr (when it has no settings of its own yet) the program copies from `%APPDATA%\s710dr` the settings (`s710dr.json` → `sTRXdr.json`), the QSO log (`s710dr-log.json` → `sTRXdr-log.json`) and the keyer recordings. The s710dr files stay untouched. The import happens **once**; if sTRXdr already has its settings file, nothing is overwritten.
- **You can have both programs installed at the same time** (different folders, different data), but they **cannot run at the same time on the same radio COM port** — the second program cannot open a busy port (CAT will not connect). Close one before starting the other. The same applies to WSJT-X, loggers, HRD, OmniRig, wfview and other CAT programs.
- The FT-710 FT4222 spectrum can also be read by only one program at a time.

### 4.5 Window and scaling

Element size: ⚙ Settings → Appearance → **Interface scale** and **Side panel width** (also drag the vertical line between the spectrum and the panel; the horizontal line changes the spectrum/waterfall proportion). Everything is saved permanently.

### 4.6 The FTDX10, FTDX3000, FT-891, IC-7300MK2, IC-7610 radios and the "Other radio (Hamlib)" profile

**FTDX10, FTDX3000, FT-891, IC-7300MK2 and IC-7610** are fully supported since version 3.2.0 (earlier as beta): commands come from the manufacturer's official CAT / CI-V manuals. If anything behaves differently from the radio, please report it (24.2); fixes go into the next versions.

- **FTDX10** — test radio. It sends no spectrum over USB; get spectrum and waterfall through a **board on the ACC socket** (12.8), from an **external SDR** (e.g. after adding a hardware IF output), from the **S-meter sweep**, or run without spectrum. CAT: 38400, Enhanced COM.
- **FTDX3000** — CAT over USB (Enhanced COM); spectrum from an external SDR (the radio has IF / RX OUT) or the S-meter sweep.
- **FT-891** — CAT over USB (Enhanced COM; in the radio menu 05-06 CAT RATE = 38400, 05-08 CAT RTS = ENABLE): frequency, mode, power, PTT, meters, NB/DNR/DNF/NAR, AGC, IPO/AMP, ATT. The FT-891 has no USB sound card — for FT8/PSK/SSTV, audio goes through the DATA jack and a separate audio interface. No spectrum from the radio (external SDR or the S-meter sweep). Commands that work differently on the FT-891 than on the FT-710 (e.g. WIDTH, SHIFT, CLAR) are blocked.
- **IC-7300MK2** — CI-V, default address **B6h**; spectrum from the radio (CI-V 27). Connected over USB-C: there is no baud rate to set in the radio (the CI-V Baud Rate menu applies only to the REMOTE jack); leave 115200 in the program; port = the radio's CI-V port (USB A).
- **IC-7610** — CI-V, default address **98h**; spectrum from the radio (CI-V 27), ATT 6/12/18 dB.

**Other radio (Hamlib)** — for transceivers not on the list. ⚙ Settings → Radio → **Other radio (Hamlib)**:

1. **Download Hamlib** (one click, into `%LOCALAPPDATA%\sTRXdr\hamlib`) or point to a folder with your own `rigctld`.
2. Pick the **radio model** from the list (searchable) or type the Hamlib model number, set the **COM port** and **speed**.
3. **PTT (transmit)**: leave **via CAT**, and if the radio has no PTT via CAT (e.g. IC-725) choose **RTS** or **DTR**, as in WSJT-X. Empty port field = the same port as CAT; enter another one if PTT uses a separate port. Make the first test into a dummy load at low power. On Linux the system raises these lines for a fraction of a second when the port is opened, so the radio may briefly key when connecting.
4. Or use **external rigctld** mode: enter `host:port` (default 4532) of an already running `rigctld` (PTT via RTS/DTR is then set there: `-P RTS`).

Via Hamlib you always get: VFO-A frequency, mode, PTT (with watchdog and TX time limit), power and S-meter, plus the repeater shift and tone in the FM 10 m module (17.5) if the radio supports them.

**From version 3.7** the program asks Hamlib what the selected radio can do and enables: **NB**, **DNR** and **DNF** (with levels), **preamp (AMP)**, **ATT**, **AGC**, **WIDTH**, **SHIFT**, **MIC GAIN**, **PROC LEVEL**, **ATU** and **TUNE**, **SPLIT**, **VFO-B**, **A⇄B**, **A→B**, the band buttons and the PO / ALC / COMP meters while transmitting. Anything the radio lacks is greyed out or hidden — the FT-991A has almost everything, the IC-725 nothing from this list. Hamlib has no NAR button and no radio equaliser. CW text is not sent through Hamlib, because on many radios it cannot be stopped. You can also tune on **2 m and 70 cm** (e.g. FT-991A): click a frequency digit or change the band on the radio; there are no separate buttons for these bands. Users have confirmed it works with the FT-991A and FT-450D; on other models the buttons may behave differently — please report it (24.2).

 Hamlib **provides no radio spectrum** — choose an external SDR, the S-meter sweep or no spectrum. `rigctld` runs only with this profile and is closed together with the connection; FT-710, FTDX101D and IC-7300 work unchanged.

---

## 5. Radio menu settings

Before the first connection set the items below in the radio. **All paths and values come from the official manuals** (FT-710: Operation Manual and CAT Manual 2306-C; FTDX101D: Operation Manual and CAT Manual; IC-7300: Full Manual). An item marked **“to be confirmed”** is not unambiguous in the manual or has not been checked on a radio.

### 5.1 Yaesu FT-710

Menu: press **FUNC** → the settings screen.

| Where (FUNC → …) | Item | Set | Why |
|---|---|---|---|
| OPERATION SETTING → GENERAL | **SCU-LAN10** | **ON** | Spectrum over USB. After changing it, switch the radio off and on and replug USB. |
| OPERATION SETTING → GENERAL | **CAT-1 RATE** | 38400 | Must match the program. |
| OPERATION SETTING → GENERAL | **CAT-1 CAT-3 STOP BIT** | 2 bit | Must match the program. |
| OPERATION SETTING → GENERAL | **TX TIME OUT TIMER** | e.g. 3 min recommended | A hardware transmit limit, independent of the program. |
| RADIO SETTING → MODE SSB | **MOD SOURCE** | **AUTO** | With AUTO, transmitting via CAT takes audio from USB (the computer) and the mic PTT takes it from the radio microphone. Do not set USB (the radio microphone goes silent). |
| RADIO SETTING → MODE SSB | **USB MOD GAIN** | 50, then adjust | Modulation level from the computer (see ALC). |
| RADIO SETTING → MODE SSB | **USB OUT LEVEL** | 50, then adjust | Receive level on USB; the IN meter in the program about −30…−10 dBFS. |
| RADIO SETTING → MODE SSB | **RPTT SELECT** | OFF | RTS/DTR lines do not key the transmitter. |
| RADIO SETTING → MODE PSK/DATA | MOD SOURCE | set by the program (FT8/PSK31/SSTV settings: USB) | Restored when the module is switched off. |

- **COM port:** the FT-710 gives two ports: **Enhanced COM Port** (CAT-1) and the Standard COM Port. In the program choose **Enhanced**.
- **Firmware for the spectrum:** at least MAIN 01-11, DISPLAY 01-08, DSP 01-01, SDR 01-04.
- Close other programs that read the spectrum or hold the CAT-1 port (wfview, 710 Console, N1MM on CAT-1).

### 5.2 Yaesu FTDX101D

Menu: **FUNC** → choose the item. Paths from the FTDX101D Operation Manual (menu table).

| Where | Item | Set | Why |
|---|---|---|---|
| FUNC → OPERATION SETTING → GENERAL | **CAT RATE** | **38400** bps | Must match the program (choices 4800 / 9600 / 19200 / 38400). |
| FUNC → OPERATION SETTING → GENERAL | **CAT TIME OUT TIMER** | leave the factory value (to be confirmed) | The time after which the radio decides the computer is not answering. Values: 10 / 100 / 1000 / 3000 ms. |
| FUNC → OPERATION SETTING → GENERAL | **CAT RTS** | **ON** (factory setting) | With ON the radio answers only while the program holds the RTS line — for the FTDX101D the program does this by itself (the **RTS on** box in Settings → CAT). If the radio stays silent, set OFF here. |
| FUNC → OPERATION SETTING → GENERAL | **TX TIME OUT TIMER** | e.g. 3 min recommended | A hardware transmit limit (OFF / 1–30 min), independent of the program. Manual: FUNC → OPERATION SETTING → GENERAL → TX TIME OUT TIMER. |
| RADIO SETTING → MODE SSB | **SSB MOD SOURCE** | **REAR** (to be confirmed) | SSB transmit audio from the rear jack (USB), from the computer. With REAR **the front-panel microphone is disabled**. The FTDX101D has no AUTO setting like the FT-710. |
| RADIO SETTING → MODE SSB | **REAR SELECT** | **USB** | Selects the USB jack instead of RTTY/DATA (values: DATA / USB). |
| RADIO SETTING → MODE SSB | **RPTT SELECT** | **DAKY** (not RTS or DTR) | Manual values: DAKY / RTS / DTR. The program keys the transmitter with a CAT command, so the RTS/DTR lines of the USB port should not trigger transmit. |
| RADIO SETTING → MODE PSK/DATA | **DATA MOD SOURCE** / **REAR SELECT** | REAR / USB — set by the program for FT8, PSK31, SSTV | Restored when the module is switched off. Manual values: MIC/REAR and DATA/USB. |

- **COM ports:** like the FT-710, the FTDX101D shows **two** ports in Windows (Enhanced and Standard). In the program choose **Enhanced** (to be confirmed which of the two has the lower number — it depends on the computer; check in Device Manager).
- **Stop bits:** the program uses **1**. There is no stop-bit item in the FTDX101D menu.
- **Spectrum:** the FTDX101D does **not** send spectrum data over USB — chapter 12.3.
- **VC-Tune:** if you have the VC-Tune module installed, in the program ⚙ Settings → Radio you can set VC TUNE MAIN / SUB (VT command — experimental, to be confirmed).

### 5.3 Icom IC-7300

Menu: **MENU → SET → Connectors**. All items and values from the IC-7300 Full Manual (chapter “Connectors”).

| Where | Item | Set | Why |
|---|---|---|---|
| MENU → SET → Connectors → **CI-V** | **CI-V Address** | **94h** (default) | Same as the “CI-V address” field in the program (Settings → Radio). |
| MENU → SET → Connectors → CI-V | **CI-V Transceive** | **ON** (default) (to be confirmed whether the program also works with OFF) | The radio sends changes itself (the knob) — the program sees them at once. |
| MENU → SET → Connectors → CI-V | **CI-V USB Port** | **Unlink from [REMOTE]** (default) | The [USB] and [REMOTE] ports work independently. **Required for the spectrum in the program**; with “Link to [REMOTE]” the program shows a warning. |
| MENU → SET → Connectors → CI-V | **CI-V USB Baud Rate** | **115200** | Must be the same speed as in the program. The item works only with “Unlink from [REMOTE]”. (Manual options: 4800 / 9600 / 19200 / 38400 / 57600 / 115200 / Auto.) |
| MENU → SET → Connectors → CI-V | **CI-V USB Echo Back** | **OFF** (default) (to be confirmed whether the program works with ON) | Echoes commands back to the computer. The program should work normally either way — check and report in the questionnaire. |
| MENU → SET → Connectors | **USB SEND** | **OFF** (default) | The program keys the transmitter with a CI-V command, not with DTR/RTS lines. |
| MENU → SET → Connectors | **USB Keying (CW)** and **USB Keying (RTTY)** | **OFF** (default) | As above — do not key from RTS/DTR. |
| MENU → SET → Connectors | **USB Serial Function** | **CI-V** (default) | The [USB] port must output CI-V, not decoded RTTY. |
| MENU → SET → Connectors | **USB MOD Level** | 50% (default), then adjust | Modulation level from the computer over USB (see ALC). |
| MENU → SET → Connectors | **DATA MOD** | **USB** or MIC,USB (to be confirmed — the FT8/PSK31/SSTV modules set it themselves when switched on) | Modulation source when the DATA mode (USB-D) is on. |
| MENU → SET → Connectors | **DATA OFF MOD** | **MIC,USB** (to be confirmed for the PC microphone in SSB) | Modulation source in plain SSB. USB = the computer; MIC,USB = the radio microphone and the computer together. |
| MENU → SET → Function | **Time-Out Timer (CI-V)** | e.g. 3 / 5 min recommended | A hardware transmit limit (OFF / 3 / 5 / 10 / 20 / 30 min) for transmitting started by a CI-V command (i.e. from the program); independent of the program. |

- **COM port:** the IC-7300 shows **one** port in Windows, “Silicon Labs CP210x USB to UART Bridge” (COMx). Speed in the program **115200**, 1 stop bit.
- **CI-V Baud Rate** (the item without “USB”) applies to the [REMOTE] jack, not USB — for USB operation “CI-V USB Baud Rate” matters.
- Command 27 (spectrum) works only over USB with “Unlink from [REMOTE]” and 115200.

---

## 6. Drivers and the CAT connection

### 6.1 Radio USB driver (CP210x)

The Yaesu radios and the IC-7300 / IC-7610 contain a **Silicon Labs CP210x** bridge (USB ↔ UART), and all except the FT-891 also a “USB Audio CODEC” sound card. Audio (UAC) works without a driver, but the **COM ports need the CP210x driver**:

- Yaesu radios: from the Yaesu website (the download section of the radio) — “Virtual COM Port Driver”.
- Icom radios: from the Icom website (Downloads → your radio → USB driver).
- Install the driver **with USB unplugged** (manufacturer's instruction), then connect the radio and switch it on.
- Check: Windows Device Manager → **Ports (COM & LPT)**. Yaesu: “Silicon Labs Dual CP210x USB to UART Bridge: **Enhanced** COM Port” and “…: **Standard** COM Port”. IC-7300: “Silicon Labs CP210x USB to UART Bridge”. A yellow exclamation mark = missing / wrong driver.
- Do not change the speed by hand in Device Manager — the program sets it when connecting.

### 6.2 CAT connection in the program

⚙ Settings → **CAT**: choose the port (*Enhanced COM Port* for Yaesu, the CI-V port for Icom) or leave automatic, set the speed and stop bits from the table below, tick **connect automatically on start** → **Connect CAT**. The **↻** arrow refreshes the port list, and **Disconnect** frees the port for another program. The same **Connect CAT** button is also in the window header while the radio is not connected.

| Radio | Speed | Stop bits | Port |
|---|---|---|---|
| FT-710 | 38400 | 2 | Enhanced COM Port |
| FTDX101D | 38400 | 1 | Enhanced COM Port, RTS on |
| FTDX10, FTDX3000 | 38400 | 1 | Enhanced COM Port; CAT RTS = ENABLE in the radio |
| FT-891 | 38400 (menu 05-06) | 1 | Enhanced COM Port; 05-08 CAT RTS = ENABLE in the radio |
| IC-7300, IC-7610 | 115200 | 1 | CP210x |
| IC-7300MK2 | 115200 (not set in the radio) | 1 | the radio CI-V port (USB A) |
| Other radio (Hamlib) | per model | — | port and speed are set in Settings → Radio (4.6) |

After connecting, the program **saves a backup of the radio settings** (with a date) at every start (chapter 21). The program sends the radio only commands from the official manual of that radio (a whitelist). The DTR line is always off.

**Set radio clock** — a button in the same tab (shown when the radio supports it) copies the exact time from the computer to the radio.

**Not working? Check:** (1) the radio is on and the USB cable is plugged in; (2) press ↻ and pick the right port: Yaesu = **Enhanced**, not Standard; (3) the speed in the radio equals the one in the program; (4) the port is not taken by WSJT-X, a logger, OmniRig or wfview — close them; (5) the right radio is selected (⚙ → Radio); (6) Yaesu other than the FT-710: CAT RTS as in the table. More: chapter 28.

![Settings — CAT](zrzuty/en-ust-cat.png)

### 6.3 CAT server – sTRXdr together with JTDX, WSJT-X, Log4OM (3.2)

Only one program can open the radio's COM port. The CAT server lets you work in JTDX, WSJT-X, Log4OM and other programs **together with sTRXdr**: they control the radio through sTRXdr, and sTRXdr keeps showing the spectrum and waterfall.

1. sTRXdr: ⚙ Settings → **CAT** → at the bottom **Enable CAT server** (port 4532). Below it you will see “Running: 127.0.0.1:4532”.
2. Transmitting from another program: ⚙ Settings → **Transmit** → transmit enabled (the same protections as in sTRXdr: time limit, SWR guard).
3. In the other program (e.g. JTDX / WSJT-X → Settings → Radio): **Rig: Hamlib NET rigctl**, **Network Server: 127.0.0.1:4532**, **PTT Method: CAT**, Split: *Fake It* or *Rig*. Click **Test CAT**, then **Test PTT**.
4. Log4OM v2: CAT settings → **Hamlib**, radio *Hamlib NET rigctl*, address 127.0.0.1, port 4532.

Several programs can be connected at once (e.g. JTDX and Log4OM). The server passes only frequency, mode, split and PTT – it does not change other radio settings. The other program takes FT8 audio from the radio's sound card as before (USB Audio CODEC). The server works on this computer only (127.0.0.1). If you see “Cannot open port”, another program (e.g. rigctld) uses the port – close it or enter another port in both programs.

**Not working? Check:** the line under the switch must say it is running; sTRXdr must be started and connected to the radio; in the other program choose **Hamlib NET rigctl**, not your radio, and give it no COM port; Test PTT does not transmit — allow it in ⚙ → Transmit.

**IC-7300 and other programs after closing sTRXdr (3.6):** when closing, sTRXdr switches off the spectrum data in the radio, so JTDX and similar programs can connect to the radio’s port at once. In older versions JTDX could report a Hamlib error then; switching the radio off and on helped.

#### Ham Radio Deluxe (HRD) Logbook (from version 3.7.2)

HRD Logbook does not talk to the radio itself — it asks the HRD Rig Control program. sTRXdr can answer in place of Rig Control, so you log in HRD and keep the spectrum and waterfall in sTRXdr. No virtual COM ports are needed. Off by default.

1. Close **HRD Rig Control** (sTRXdr replaces it; two programs cannot use one port).
2. sTRXdr: connect the radio, then ⚙ Settings → **CAT** → at the bottom **Ham Radio Deluxe Logbook** → tick **Enable the port for HRD Logbook**. Below it you will see “Running: 127.0.0.1:7809”.
3. Start **HRD Logbook**. It should connect by itself. If not: in its Radio pane settings, **Connection** tab, enter Address `localhost`, Port `7809` and tick **Automatically connect**.

**What works:** HRD Logbook shows the frequency of both VFOs and the mode, and a spot clicked in its DX Cluster pane tunes the radio and sets the mode. **What is not there:** transmitting, antenna tuning or any other buttons — HRD cannot key the radio through this port. Works with HRD version 5 and 6, on the same computer only.

**Not working? Check:** (1) “Cannot open port 7809” — HRD Rig Control is still running; close it and tick the switch again; (2) “connected programs: 0” — check the address and port from step 3 in HRD Logbook; (3) frequency 0, or HRD looks as if it were not connected — sTRXdr is not connected to the radio. From version 3.7.5 it connects by itself when Logbook calls; if that fails, click **Connect CAT** at the top and read the message; to connect by itself every time, tick **Connect automatically on start** in ⚙ → CAT; (4) something else is missing — send the log (⚙ → Diagnostics); it lists the HRD requests sTRXdr does not know yet.

### 6.4 Antenna rotator (rotctld)

sTRXdr controls a rotator through **rotctld**, a program from the Hamlib package that knows most rotator controllers. Off by default.

1. Start rotctld for your controller, e.g. for a Yaesu GS-232B compatible one on COM5: `rotctld -m 603 -r COM5 -s 9600`. `rotctl -l` lists the models. To try it without a rotator: `rotctld -m 1` (simulated rotator).
2. sTRXdr: ⚙ Settings → **CAT** → **Antenna rotator** at the bottom: enter the address (default 127.0.0.1:4533) and the **rotation limits** of your rotator (e.g. 0–360, 0–450 or -180–180), then tick the switch. “Connected” and the antenna bearing appear below.
3. The rotator appears in the bottom bar after “QRZ”: current bearing, a field for degrees with **Turn**, and **STOP**.
4. Enter a call in the log or click a station in the Cluster: **SP** (short path) and **LP** (long path) buttons appear. “~” means the bearing is to the centre of the country because the station's locator is unknown. Your own locator must be set in Settings → Station.
5. **Dial with map:** click the underlined antenna bearing in the bottom bar. A world map centred on you opens, so a direction on the map is the antenna bearing, and the rim is 20,000 km away. Orange arrow = antenna, orange dashed = target, blue line and dot = the station (dotted = long path), red area = outside the rotator limits. **A click on the map turns the antenna there at once.** Drag the window by its header.

**Safety:** the antenna moves only after a click and only within the set limits. The program does not turn it while transmitting, and PTT during rotation stops the rotator. A rotator that stands still for 30 s short of its target is stopped. If the connection is lost, the program warns you – then stop the antenna with the controller. Over the internet, from another computer, turning works only when remote transmitting is allowed. **If you allow it, remember that the antenna must be supervised:** make sure nobody is near the mast and that someone on site can stop the rotator if something fails. The phone version has no rotator control. Make the first test with the antenna in sight.

**Not working? Check:** no connection — `rotctld` must be running first, and the address and port must match; the button does not turn the antenna — the bearing is outside the limits, you are transmitting, or the connection is lost; no **SP / LP** — enter your locator.

---

## 7. Audio (from and to the radio)

![Settings — Audio](zrzuty/en-ust-aud.png)

- **Receive:** ⚙ Settings → **Audio** → input **Microphone (USB Audio CODEC)** — this is the audio from the radio. Output: speakers or headphones. In the AUDIO panel → **Start**. The receive level on USB is set in the radio: FT-710 — **USB OUT LEVEL** (RADIO SETTING → MODE SSB); FTDX101D and IC-7300: the menu items for the USB audio/data output level (FTDX101D: SSB OUT LEVEL / DATA OUT LEVEL in the radio menu; IC-7300: “ACC/USB IF Output Level” in MENU → SET → Connectors) — to be confirmed which level changes the audio heard in the program. The IN meter in the program should show about −30…−10 dBFS.
- **Transmit:** *PC microphone* and **Output to the radio** = **Speakers (USB Audio CODEC)** (chapter 16). The “Output to the radio” field is visible **in both tabs: Audio and Transmit** (it is the same setting). If it points to a monitor, the computer speakers or headphones, the radio **transmits with no power (0 W)** — the program warns you and does not let FT8 / PSK31 transmit to the wrong card (28.2).
- Do not choose *Microphone (USB Audio CODEC)* as the PC microphone — that is receive from the radio, not your voice.
- Windows: *Settings → System → Sound* — turn off “enhancements” and exclusive access if the sound stutters; do not set the radio as the default device (system sounds would go on air while transmitting).
- **Digital modes (FT8, PSK31, SSTV) — the radio sound card (USB Audio CODEC):** Windows: *Control Panel → Sound*, for the radio card input and output: *Properties → Enhancements* — **disable all sound enhancements**; *Advanced* — **16 bit, 48000 Hz**; **Communications** tab — **“Do nothing”**. In the program pick **the radio sound card device itself** as the TX output, not a “Communications – …” entry. Linux: disable PulseAudio/PipeWire effects for the radio card (e.g. EasyEffects, noise reduction, echo-cancel) and set 48000 Hz without resampling (PipeWire: `default.clock.rate = 48000`). macOS: *Audio MIDI Setup* → USB Audio CODEC (input and output) **48000 Hz**, 16 bit. Enhancements and resampling distort the digital signal (e.g. PSK31 received as garbage). The same information is in the installer.
- **Mute while transmitting** and receive start on launch — in the same tab.

**Not working? Check:** no receive audio — click **Enable audio** in the header or **▶ Start RX** in the AUDIO tab; check that **Mute** is off, the input is the radio card and the output is your speakers; the **IN** bar does not move — raise the USB output level in the radio and check the Windows microphone permission (16.1); **IN** moves but you hear nothing — change the output and the volume.

---

## 8. Main window — overview

![Main window](zrzuty/en-glowne.png)

From the top:
1. **Header** — name and radio model, spectrum state, **CAT**, **DX**, **AUDIO**, 📱 number of connected phones, the active module (e.g. FT8), UTC and local clock, **Enable audio**, RADIO, the **language list** (nine), Dark/Light, your call, ⚙ Settings, **?** help with shortcuts, Quit. When CAT is not connected there is a **Connect CAT** button next to it, and with two or more profiles also a list of radios (4.3).
2. **Radio strip** — VFO-A, VFO-B, S-meter with meters, mode/filter/step and FINE/STD/FAST, radio receiver, transmitter.
3. **Spectrum and waterfall** with the spectrum control bar.
4. **Side panel** (right) — tabs DX, PSKR, AUDIO, TX, MODES (CW, FT8, FT4, PSK31, RTTY, SSTV, Winlink, FM 10 m), QMB, LOG.
5. **Log** (bottom, always visible) and the **bottom bar** with volume, black box, keyer, ATU, TUNE and PTT.

![Radio strip](zrzuty/en-gora.png)

**Size of elements:** ⚙ Settings → Appearance → **Interface scale** (enlarges/shrinks everything — fonts, buttons) and **Side panel width**. You can also drag the vertical line between the spectrum and the panel, and the horizontal line between the spectrum and the waterfall. Everything is saved permanently. On screens smaller than Full HD (e.g. a 1366×768 laptop) the program shrinks itself evenly so that everything fits in the window with the same layout as on a large screen; **Interface scale** still works as a manual correction (100% = automatic fit only). Pop-up windows (Settings, 3D adjustments, black box and others) can be moved by the title bar; resize the Settings window by its bottom-right corner — the program remembers its size and position.

---

## 9. VFO-A, VFO-B, bands and tuning

- **VFO-A** (orange) and **VFO-B** (blue) — each has its own **band buttons** 160…6 m and **11 m**. The band of each VFO is highlighted. Clicking a band under VFO-B tunes VFO-B. **Coloured bars on the band buttons** (3.6) show propagation from your locator: **green** – very good, **light green** – good, **yellow** – fair, **red** – poor. The estimate works like the one on the SQ9TN Super Cluster page: SFI and Kp from NOAA and day or night at your location. Station reports do not change it; the tooltip shows the number of phone reports from within 1500 km in the last 30 minutes. 6 m has no rating, because SFI and Kp are not enough there. 11 m uses the 10 m rating. Point at a band and wait a moment to see the details. Without a locator (Settings → Station) or without data there is no bar. It is a hint, not a guarantee. The selected band is then only highlighted. Turn the bars off in ⚙ Settings → Appearance → **Propagation on the band buttons**; the orange line under the selected band then returns.
- **11 m** — sets VFO-A to 27.555 MHz (the band is not in the radio from the factory, so the program sets the frequency directly). The program **does not block transmitting** on 11 m. If the radio refuses to transmit (TX outside its bands), a message appears: "The radio does not transmit on this frequency (TX refused by the radio)". Follow your country's regulations.
- **CB ▾** (below the VFO-A bands) — a list of the **40 CB channels** and the neighbouring ranges; the **★ standard CB band** is labelled and framed. The list ends below 28.000 MHz so it does not enter the 10 m band. Choose **Fives – worldwide** (channel 19 = 27.185 MHz) or **Zeros – Poland** (channel 19 = 27.180 MHz); the program remembers your choice. Clicking a channel tunes VFO-A and does not change the mode (AM/FM/SSB). Ranges are labelled by frequency because the letters A, B, C… mean different things on different CB radios. Follow your country's regulations.
- Under VFO-A: **IPO / AMP1 / AMP2** (preamp) and **ATT** (OFF / 6 / 12 / 18 dB; IC-7300: OFF / 20 dB; FT-891: OFF / ON).
- Under VFO-B: **A⇄B** (swap), **A→B** (copy), **SPLIT** (transmit on VFO-B).
- **Mouse tuning:** wheel over the spectrum, waterfall or VFO digits; dragging the VFO digits sideways tunes with **inertia** (a fast flick goes further, then smoothly slows down). Over VFO-A the wheel moves 10 steps at a time with **Shift** and 100 steps with **Ctrl**.
- **Tune by digit** (since 3.6): click a digit of the VFO-A or VFO-B frequency. The digit blinks, and the mouse wheel and the ↑ ↓ keys change just that digit (e.g. hundreds of kHz); ← → move to the neighbouring digit. The program does not leave the radio's range. To finish: Esc, a click elsewhere, a second click on the same digit, or 15 seconds without a change.
- **Click on the spectrum/waterfall** tunes to the clicked station (in SSB to the filter centre).
- **Split / pile-up helper:** **Ctrl+click** (or Alt+click) on the spectrum/waterfall where the DX listens / where a station answers → the program sets **VFO-B** to that frequency and turns **SPLIT** on, VFO-A stays on the DX frequency. A blue **"B"** line shows where you transmit.
- **Not working? Check:** the frequency does not change — **CAT** in the header must be green; the radio dial is locked (LOCK) or the radio is transmitting; a band button is greyed out — the radio does not know that band (Hamlib); jumps are too big — check **Step**.

---

## 10. S-meter and meters

- **Needle** — easy to read, moves smoothly (fast up, slower down, like a classic meter), the same in the program window, the remote panel and the phone; the S-meter reading arrives every 100 ms. Scale: 1, 3, 5, 7, 9, +10, +20, +60 dB. The reading (e.g. S7 or S9+20 dB) is in the top-left corner.
- **Bar** under the needle with a **dot** that stays at the highest reading for about 2 s and then slowly falls.
- **PO / SWR / ALC / COMP** below — bars with minimum and maximum labels (PO 0–100 W, SWR 1–3+, ALC 0–MAX, COMP 0–30 dB). Active while transmitting.

**S-meter look:** click the right half of the dial for the next style, the left half for the previous one; its name and number show for a moment. There are 20 styles. Version 3.3 adds 10 with a glass cover: Grand piano, Light bulb, Hi-fi blue, Magic eye, Nixie, Aviation, Porthole, Carbon, Glass tube and Porcelain (numbers 11–20). From 1 December to 15 January four festive ones appear by themselves: Christmas tree, Snowman, Santa's sleigh and New Year's Eve (21–24); then they go away. On the first start in that period the program switches to the Christmas tree by itself, and from 28 December to New Year's Eve; click to change it, and after the holidays your previous style returns. The style also works in the separate S-meter window (12.7).

The S-meter scale is approximate (radio RM reading: S9 ≈ 130, S9+60 ≈ 255). Compare with the radio — see chapter 24.

**Not working? Check:** the needle does not move — no CAT connection; the PO / SWR / ALC meters do not move — they work only while transmitting, and with Hamlib only on radios that report them; an empty SWR bar with “1.0” is correct (good antenna).

---

## 11. Mode, filter, radio receiver and transmitter

- **Mode:** LSB, USB, CW, AM, FM, DATA, RTTY. **Filter:** radio receiver bandwidth. **Step:** 10, 50, 100, 500 Hz, 1 kHz, 5 kHz (wheel and arrow keys; 5 kHz suits the CB channels on 11 m; a click on the spectrum is also rounded to this step). Directly under the step: **FINE / STD / FAST** (radio dial speed).
- **Receiver (radio)** — radio functions over CAT only: **AGC** (AUTO / FAST / MID / SLOW / OFF), **NB** with level, **DNR** (radio noise reduction) with level, **DNF** (radio auto notch), **NAR** (narrow filter). Since 3.2.0 the row order is: AGC, NB | DNR, **AF**, **RF/SQL**, and DNF | NAR at the bottom — buttons, sliders and values in even columns. **AF** is the radio volume (AF GAIN): the **AF** button mutes the receiver (volume 0, lit like an active NB), a second click restores the previous volume; on the FTDX101D there are two sliders side by side: **AF M** (MAIN) and **AF S** (SUB), independent of the MAIN/SUB button. **RF/SQL** is one slider for the radio RF/SQL knob: it follows what you turn on the radio (RF Gain or SQL — depending on the knob setting in the radio menu) and sets the same. **Auto RF Gain:** clicking the **RF/SQL** button on a clear frequency (noise only) lowers RF Gain until the resting S-meter starts to rise — it takes up to about 20 s, the button shows **AUTO…** and then lights as **AUTO**. A second click restores the previous setting. Turning the RF knob on the radio switches AUTO off and keeps your value; a band change, a digital mode, a mode module or a sweep switches it off and restores the previous one. It works in SSB, CW and AM on the MAIN receiver with SQL set to 0. The S-meter then does not show signals weaker than the set threshold. Every slider shows its value (%, level or dB). Turning the radio knob moves the slider (with a delay of about 2 s), the slider sets the radio. Volume is not part of the radio settings backup or the restore after FT8/CW. The slider appears when the radio reports its volume over CAT (Yaesu, Icom, Hamlib). Next to the filter width there are also **SHIFT** (moves the filter centre, −1200…+1200 Hz; not on Icom radios) and the **Translator** button (speech translator, 13.6).
- **SUB receiver (FTDX101D, IC-7610)** — next to the **VFO-A** label there is a **MAIN | SUB** switch. After clicking **SUB** the same controls (IPO/AMP, ATT, AGC, NB, DNR, mode, width, SHIFT, RF/SQL, S-meter) work on the SUB receiver — like the MAIN/SUB button on the radio. The SUB button then lights blue, the panel title reads **“Receiver (radio) · SUB”**, and IPO and ATT get a blue frame. On the FTDX101D AF gain has separate MAIN and SUB sliders; on the IC-7610 the single AF slider controls the selected receiver. The TX VFO does not change; the scope is always MAIN. On the IC-7610 the FM repeater shift is not available with SUB (MAIN only).
- **Transmitter:** **Power** (W) and the **MIC GAIN**, **PROC LEVEL** and **AMC LEVEL** sliders (0–100, as on the radio). ATU and TUNE are on the bottom bar.

The program's filters (AI NR, BPF, ANF…) are in the **AUDIO** tab — they do not duplicate the radio functions. **The availability of items depends on the radio** (e.g. no SHIFT, CONTOUR, APF, NAR and FAST/FINE on Icom radios) — table in chapter 23.

**Not working? Check:** a button is missing or grey — your radio lacks the function or cannot control it over CAT (chapter 23); a setting changes back by itself — a digital module is on and sets the radio its own way; on the FTDX101D and IC-7610 check that you control the right receiver (MAIN / SUB).

---

## 12. Spectrum and waterfall

Choose the spectrum source in ⚙ Settings → **Radio → Spectrum and waterfall**:

| Source | What it is | For whom |
|---|---|---|
| **Built into the radio** | the spectrum from the radio itself | FT-710 (FT4222 chip, USB) and the IC-7300, IC-7300MK2 and IC-7610 (CI-V, command 27) |
| **Board on the ACC socket** | the spectrum from the radio itself through a small ESP32 / STM32 / RP2040 board on USB (12.8) | FTDX10, FTDX101D |
| **External SDR (rtl_tcp)** | an SDR receiver connected to the computer; the program starts the needed server by itself (12.3) | any radio |
| **S-meter sweep** | the program retunes the radio step by step and reads the S-meter | any radio; always works, but **interrupts listening during a pass** |
| **No spectrum** | switched off | any radio |

### 12.1 FT-710

In the radio: SCU-LAN10 = ON, restart the radio, USB (chapter 5.1). In the computer: the FTDI libraries (chapter 3.3). The spectrum over USB needs firmware of at least MAIN 01-11, DISPLAY 01-08, DSP 01-01, SDR 01-04. If the program says “cannot see FT4222”: SCU-LAN10 = ON, restart the radio, replug USB, close wfview / 710 Console; a yellow exclamation mark at FT4222 in Device Manager → the D2XX driver.

### 12.2 IC-7300, IC-7300MK2 and IC-7610 (CI-V)

On the IC-7300 and IC-7610: **CI-V USB Port = Unlink from [REMOTE]** and **CI-V USB Baud Rate = 115200** (chapter 5.3); the IC-7300MK2 has no speed setting for USB. In the program: CAT 115200, your radio selected, spectrum source “Built into the radio”. Set **SPAN and CENTER / FIX** on the radio or with the buttons above the spectrum. The radio sends its picture over USB about 4 times a second, so the spectrum changes more slowly than on the radio screen — this is normal.

**Not working? Check:** no spectrum — (1) 115200 in the radio **and** in the program; (2) “Unlink from [REMOTE]”; (3) the right model in ⚙ → Radio; (4) wfview is not running at the same time; (5) switch the radio off and on, then **Connect CAT**.

### 12.3 FTDX101D — no spectrum over USB

The FTDX101D **does not send spectrum data over USB or CAT**. It provides them only on the ACC socket — you need a small board to receive them (chapter 12.8). Without it you have two ways:

**A. External SDR** — a real spectrum and waterfall, **step by step:**

1. **Hardware.** A USB SDR receiver: the simplest is the **RTL-SDR Blog V4** (receives HF without an upconverter) or the V3 (below 24 MHz it needs *direct sampling Q*), or an **SDRplay RSP1B** (with the rsp_tcp server). You need a USB cable, an antenna cable to the SDR socket and adapters (RCA ↔ SMA / BNC).
2. **Where you take the signal from the FTDX101D** (RCA jacks on the rear of the radio, Operation Manual p. 13):
   - **RX OUT (MAIN)** / **RX OUT (SUB)** — the RF signal from the antenna for an external receiver (“RF”);
   - **IF OUT (MAIN)** **9.005 MHz** / **IF OUT (SUB)** **8.900 MHz** — the first IF, per the manual **without the roofing filter** (wide band).
   **The levels and impedances of these outputs are not given in the manual — to be confirmed.** Start with the lowest SDR gain, check that it does not overload, and add an attenuator if needed. Do not connect the radio antenna socket to an SDR without protection against transmitting. An SDR connected to RX OUT must not receive transmitter power.
3. **SDR driver** (Windows) — the easiest way: pick the **SDR model** from the list in ⚙ Settings → Radio and the program shows the steps for exactly that model. In short:
   - RTL-SDR: install the **WinUSB** driver with **Zadig** (bundled; with a wrong driver the program opens the wizard by itself): Options → List All Devices → “Bulk-In, Interface (Interface 0)” → WinUSB → Replace Driver. Do not pick any other device.
   - SDRplay RSP: install **SDRplay API 3.15** from the maker’s website; Zadig is not needed.
4. **You do not start the server yourself.** sTRXdr includes it and starts it when you choose the SDR source; if something goes wrong it says what, and tries again every 10 s. Just close other programs that use the receiver (SDR#, SDR++, HDSDR, SDRuno).
5. **In the program:** ⚙ Settings → Radio → Spectrum → **External SDR (rtl_tcp)** and set:
   - **External rtl_tcp server** and **rtl_tcp server** (`127.0.0.1`, port `1234`) — leave as they are; tick and fill them in only to use your own server, e.g. on another computer;
   - **SDR input:** *RF (antenna / RX OUT) – SDR follows the VFO* (the SDR follows the radio frequency by itself) **or** *radio IF output* (the SDR stays on a fixed IF, by default **9 005 000 Hz** for MAIN; for SUB enter 8 900 000) — the **IF frequency** field;
   - **inverted spectrum** — tick if the spectrum is mirrored (with an IF it depends on the hardware; **to be confirmed on the radio**);
   - **Correction (Hz) / ppm** — SDR frequency calibration;
   - **Gain (dB, 0 = auto)** — start with auto, then manual if the spectrum is overloaded;
   - **Direct sampling:** OFF for the V4; **Q** for the RTL-SDR V3 below 24 MHz (e.g. with a 9 MHz IF);
   - **Sample rate / spectrum width:** e.g. 2 048 000 and 100 kHz (available 20 / 50 / 100 / 200 / 500 kHz).
   → **Save and apply.**
6. Check: the frequency on the spectrum must agree with the radio frequency, and a station's signal must sit exactly under the red cursor. If it is offset by a constant — **Correction (Hz)**; if mirrored — **inverted spectrum**.

**Not working? Check:** **Scan servers** and the restart button are under the model list. “Wrong driver” → Zadig; “receiver not found” → plug it straight into the computer, without a hub; “busy” → close other SDR programs; flat noise without stations → the cable and **Signal to SDR**; “SDRplay API missing” → install it and wait 10 s.

![Settings — Radio (FTDX101D, external SDR)](zrzuty/en-ust-radio-sdr.png)

**B. S-meter sweep** (no extra hardware):

- In ⚙ Settings → Radio → Spectrum choose **S-meter sweep** and save (the choice lasts until the end of the program session). The program retunes the radio at successive points, reads the S-meter and draws the spectrum; the waterfall scrolls smoothly (like from an SDR), drawn from the collected measurements, without interpolation.
- **Range = the visible part of the spectrum** (**FIX** mode; CENTER is then unavailable). Zooming the spectrum narrows the sweep range.
- **It measures in short gaps:** a batch of a few points, then back to your frequency and a pause (CAT busy at most about 2/3 of the time, your commands go first). During a measurement the audio is muted (also on the phone), and the radio always returns to your frequency.
- **Buttons above the spectrum** (only with the sweep): **Stop / Start** — stop with a frozen picture, the radio stays on your frequency; **Gate** — like a VAD: when there is a signal above the threshold on your frequency the sweep waits and you listen; it resumes after about 3 s of silence; **⚙** — a movable settings window (remembers its position, also on the phone): **Step** (Auto = about 75 points in the view, or 50 Hz … 10 kHz), **Speed** (point measurement time 40–200 ms), **Gate threshold** (in S units), **Averaging** (0 = none … 9), **Filter = step** (narrows the radio filter to the step during a measurement; off by default).
- **Clicking or tapping the spectrum** stops the sweep, keeps the frozen picture and tunes the radio to that frequency — you hear the station straight away. Resume: **Start**.
- **SWEEP tab** — only on the phone (m/ page and Android app): a **Start / Stop** button and the sweep range. The sweep runs in the program at the radio; the phone only switches it on and shows the spectrum from the computer. **Start** in the tab turns the sweep on even if another spectrum source was selected, and it stays selected in the settings (to go back: ⚙ Settings → Radio → *Spectrum and waterfall*). In the program window on the computer (since 3.1) there is no SWEEP tab: the sweep is switched on in the settings and controlled with the buttons above the spectrum.
- **Safety:** the sweep never retunes while transmitting, in CW, during the SWR sweep or in the FT8 / PSK31 / SSTV / FM modules. It is not a real-time spectrum. It works with any radio.

### 12.4 The spectrum control bar

The bar above the spectrum (from the left):
- **CENTER / FIX** — the radio spectrum mode. CENTER: VFO in the middle, the picture moves as you tune; FIX: a fixed piece of the band with the VFO line moving over it. CURSOR mode is not supported; the program switches the radio to CENTER.
- **HOLD** (next to CENTER/FIX) — the band slice stays still and the VFO line moves across it, like the radio's CURSOR mode; when it reaches the edge, the slice jumps (VFO back in the middle). The program sets a 2× wider span in the radio (e.g. you pick 50k → the radio gets 100k) and shows the selected span on screen; turning HOLD off returns the radio to the previous span. The radio stays in CENTER all the time (its screen shows the wider view with the VFO in the middle); clicking FIX turns HOLD off. Works with every spectrum source.
- **Span** — the width of the band piece on the screen, from 10 kHz to 1 MHz (less = bigger stations, more = wider view). It works for the FT-710 and Icom radios; on the FTDX101D and FTDX10 with an SDR or the ACC board it sets the radio span. The **SPAN** label shows how much you really see. **crop** (FT-710) — any width of 50–500 kHz typed in the field next to it.
- **− ×1 ×2 ×4 ×8 +** — zooms the picture in the program; the radio span does not change. **×1** returns to the full view.
- **Peak** (OFF / 2 s / 5 s / 10 s / ∞) — a trace of the highest signals; the time says how long they stay before falling (∞ = they never fall). **Reset** starts again. Trace colour and shape (line / dots): **peak** on the right; falling speed: ⚙ Settings → Appearance → **Decay**.
- **Averaging** (OFF, 2, 4, 8, 16, 32) — smooths the chart.
- **Levels** — **AUTO**: the program sets the brightness. The **Floor** slider (lower limit, noise) and the **Range** slider (upper limit, graph height) switch to **Manual**. Too much “snow” on the waterfall → **Floor** to the right; weak stations invisible → to the left.
- **Chart: line / bars** and chart **colour**, waterfall **Palette**, **Waterfall** ×1 / ×2 / ×3 (speed). **From version 3.7:** when the radio sends its picture slowly (Icom over USB: about 4 times a second), the waterfall scrolls smoothly instead of jumping, and in ⚙ Settings → Appearance you can turn on **Filter passband also on the waterfall** and **Sharp waterfall (no smoothing)**: the noise looks crisper and grainier, best at ×1 speed.

On the spectrum:

- **Red cursor** = the VFO frequency; the **lighter area at the cursor** = the band you are listening to (USB to the right, LSB to the left, CW on both sides). The coloured strip with labels = the IARU band plan (switch in ⚙ → Appearance).
- **A click** tunes the radio. **Hovering** shows the frequency and level.
- **Holding the left button and moving the mouse sideways** (3.6) = fast tuning: the farther, the faster; releasing the button stops it.
- **Dragging the spectrum with the mouse** = tuning together with the picture (turn on in ⚙ → Appearance; it then replaces hold-to-tune).

**Callsign colours on the graph** (cluster spots; clicking a call tunes the radio and puts it in the log):

| Call colour | Meaning |
|---|---|
| **amber** | an ordinary spot |
| **green** | a station from an **entity** you are hunting: with a bell 🔔 or missing from your log (13.8) |
| **red** | a station from **your list of calls** in Hunting (13.8); when both the call and the entity match, red wins |
| **dimmed** | an older spot — the older, the fainter; then it disappears (age: DX tab) |
| **highlighted** | the spot you are pointing at in the DX list |

**Not working? Check:** no spectrum at all — ⚙ → Radio → **Spectrum and waterfall** (the right source) and the section for your radio (12.1–12.3, 12.8); the picture is frozen — **RADIO** in the header and the CAT connection; all black or all white — **Levels → AUTO**; no callsigns — turn on a source in the DX tab and check “Age”; too many or too few colours — DX tab → 🎯 Hunting.

### 12.5 Appearance and colour palettes

⚙ Settings → **Appearance** lets you adjust the colours without any files and without risk — everything can be undone with one button.

- **Spectrum and waterfall background** — pick a background palette (darker, neutral, old-transceiver style). Dark is recommended for evening work, light for a bright room.
- **Accent colour** — the colour of buttons, indicators and highlights.
- **Dark ↔ light slider + base colour** — one slider sets the brightness of the whole interface from dark to light; the base colour gives it a tint. The slider range is limited so that text **stays readable**. It also applies to the S-meter dial.
- **Font colour** — the colour of the text in the whole window. The colour and shape of the peaks are set on the bar above the spectrum (12.4).
- **VFO-A ↔ VFO-B size** (3.2) — a slider for the proportions of the frequency displays: in the middle both have full (maximum) size, to the left VFO-B shrinks, to the right VFO-A shrinks. By default slightly to the left — as before. From version 3.6 the boxes change width together with the digits: one grows at the expense of the other, and in the middle they are equal. Double-click the slider to return to the default.
- **Glow** (at the bottom of the Appearance tab, **off by default**) — a soft glow around the spectrum lines. **Note: it can load the processor**, especially on a computer without a working graphics card (drawing there takes up to twice as much work). Better leave it off on a slower computer. If it was on in an older version, the program turns it off once; you can turn it back on.
- **Save CPU** (at the bottom of the Appearance tab, **on by default**) — the spectrum, waterfall, 3D and S-meter are drawn about 30 times per second, so the program loads the computer less and uses less power. Audio, radio control and transmitting work unchanged. Turn it off if you have a fast computer and want drawing as fast as your monitor refreshes (60 times per second or more). After updating from an older version the option is turned on once; then the program remembers your choice.
- **Show log fields in the centre** (from version 3.7.5, on by default) — a handier bottom bar, also for contests, described in 14.3.
- **Hide spectrum and waterfall** (from version 3.6.1, off by default) — for radios without a spectrum: place tabs (e.g. LOG and DX side by side) where the spectrum and waterfall were; the program remembers the layout. Bring the spectrum back with **Restore the spectrum** or by turning this option off.
- **Reset appearance** — a button that restores **all** colours and appearance settings to the factory ones (dark theme, default background, accent and Peak Hold). It does not touch the radio, audio or log settings. When you have “spoiled the colours” — this is the first step (28.11).
- The language and the **dark / light theme** are switched in the window header; the appearance is stored permanently with the settings.

**Other switches in the Appearance tab:**

| Option | What it does |
|---|---|
| **Interface scale** | makes everything bigger or smaller (70–160%) |
| **Side panel width** | room for the tabs; the spectrum takes the rest |
| **Tooltips after 2 s** | a description when the mouse rests on an element |
| **Drag the spectrum with the mouse** | dragging the picture tunes the radio (12.4) |
| **Decay** | how fast the peaks fall |
| **Show filter passband** / **also on the waterfall** | the lighter area you are listening to |
| **Sharp waterfall** | no picture smoothing |
| **Show log fields in the centre** | log fields together in the middle, recent contacts on the left |
| **Show IARU R1 band plan** | the CW / digital / phone strip above the spectrum |
| **Click sets filter centre (SSB)** | a click in the middle of a station lands on its voice |
| **Clicking a spot also sets the mode** | turn off to change only the frequency; on a change of band LSB/USB still follows the band (from version 3.7.5) |
| **Time format** | 24 h or AM/PM on the screen; the log is always UTC, 24 h |
| **Propagation on the band buttons** | coloured bars under the bands (9) |

**Not working? Check:** the picture stutters — turn **Glow** off, **Save CPU** on and 3D off; the window is too big or too small — **Interface scale** 100%; unreadable colours — **Reset appearance**; the spectrum disappeared — turn off **Hide spectrum and waterfall**.

### 12.6 3D spectrum

The **3D** button on the bar above the spectrum (next to CENTER/FIX) turns the waterfall into a spatial view of the band. **Signal strength = depth**: strong stations stand close, weak ones in the background. It looks best on **SSB (voice)**. You cannot break anything here: the 3D settings only change the picture, and **Reset** restores the default look.

![3D spectrum — what is what](zrzuty/en-3d.png)

| No. | What it is |
|---|---|
| **1** | The **3D** button — turns the view on and off. |
| **2** | **⚙ 3D** — the 3D spectrum adjustments window (appears when 3D is on). |
| **3** | Small spectrum graph with frequencies. A click on the graph or on the 3D picture tunes the radio as usual. |
| **4** | **Strong station** — a wide band close to you, hiding what is behind it. |
| **5** | **Weak station** — a narrower band far in the background. |
| **6** | **VFO pane** — where you listen: to the left of the frequency on **LSB**, to the right on **USB**. |
| **7** | **Depth grid** — back wall and floor; the lines run into the depth just like the signals (off by default). |
| **8** | **S-meter scale** S1…S9+60 in depth; the coloured line = what the radio's S-meter shows right now (off by default). |
| **9** | **DX Cluster call** next to its signal; a click tunes the radio to that station's frequency and mode. When the signal is not visible, the call sits at the very top. |

The newest signal is at the top, older ones slide down. A station's whole band lies at one depth, so you see at once who is stronger.

**Quick start**

1. Pick a band with several SSB stations, e.g. 40 or 80 m in the evening, and click **3D**.
2. Wait about 10 s — the program measures the strongest station (AUTO-HOLD), then the signals stay calmly in their places.
3. Click **⚙ 3D**, choose a preset from the list and press **Load**.
4. Set **Depth grid** to about 40 and **S-meter scale** to “on” — that shows the depth best.

**Built-in presets — start playing here**

![3D spectrum — built-in presets](zrzuty/en-3d-zestawy.png)

| Preset | What for |
|---|---|
| **Calm phone** | Everyday SSB listening: signals stay in place, speech gaps are joined. |
| **DX tunnel** | Strong perspective, grid and S scale: weak DX far down the tunnel, local stations right in front of you. |
| **Flight over the band** | 3D only, full height; station strength is also the height of the “mountains”. Spectacular when tuning slowly across the whole band. |
| **Busy band** | Contests, CW, FT8: quick response, every station separate. |
| **SQ9TN 19.12** | The author's own settings. |

A built-in preset does not change the VFO colour you have chosen.

**Also try:**

- **Ctrl + mouse drag** on the spectrum — look at the band from the side, from above or from below.
- **Top graph in 3D → hide** — 3D at full height, with the frequency above the VFO.
- **WATERFALL ×2 / ×3** on the bar above the spectrum — longer, clearer signals.
- **VFO – shape → passband** — a glass pane exactly as wide as the receiver filter.
- **RX passband effect** — fire, ice or sparks where you are listening.
- **Mountains** about 20–30 — signals get texture and height.
- **⧉** at the end of the bar — the spectrum in its own window or full screen on a second monitor (12.7).
- Sweep the VFO across the whole band and record the screen — such a film shows friends well what a band looks like.

**The 3D spectrum adjustments window (⚙ 3D)**

![3D spectrum adjustments](zrzuty/en-3d-okno.png)

- **The picture at the top** is a diagram of the scene. Drag the **dot** (vanishing point of the perspective; sideways = “fixed” mode, double-click = back to “follows VFO”), and set the depth with the **square** on the corner or the **mouse wheel**. The vertical line shows where the **VFO** is, not the centre of the spectrum — so in FIX and HOLD it may be off to one side.
- **Save** stores the settings under a name **inside the program** (the Presets list). It does not create a file in the folder. **⤒ Export** creates a **.sTRXdr file** under the name you type (an empty field = UTC date and time), which you can send to a friend; **📁** opens the `zestawy-widma` folder with these files, and **⤓ Import** loads a file from that folder. The program tells spectrum and audio files apart. Files from the folder are also in the **Presets** list (marked 📁).
- **Reset** returns to the defaults, **Copy settings** gives text to send to the author. 🗑 removes your own preset from the list.

**How to load a spectrum preset from a friend, step by step**

1. Save the **.sTRXdr** file from the message on your computer (e.g. in Downloads). Do not double-click it and do not change the end of its name.
2. In the program, turn on the **3D** button above the spectrum. **⚙ 3D** appears next to it — click it to open the “3D spectrum adjustments” window.
3. In the **Files** row click **📁**. The `zestawy-widma` folder opens. If you cannot see it, it may be behind the program window — check the taskbar.
4. Copy the file into this folder (Ctrl+C in Downloads, Ctrl+V here). It must be directly in the folder, not in a subfolder and not in a ZIP archive.
5. Go back to the program and click **⤓ Import** in the **Files** row. A list of files opens below the buttons.
6. **Click the preset name in that list.** “Preset loaded” appears and the picture changes at once.

Shorter: after copying the file, go back to the program — the new file selects itself in the **Presets** list, just click **Load**. In version 3.3.0 and older, **Load** does not see files from the folder; only **⤓ Import** works.

**If the file is not in the list:** check that its name ends with `.sTRXdr` (Windows may add `.txt`; in Explorer turn on View → Show → File name extensions) and that it is a **spectrum** preset. An **audio** preset is loaded in the AUDIO tab, in the “Audio preset” row, and has its own folder.

**Common questions**

- **Why is a strong station at the back?** Closer always means stronger. In AUTO-HOLD, however, the scale comes from the first 10 s, and a signal changes depth slowly so the picture does not float. If conditions have changed, switch **Depth scale** to **AUTO** for a few seconds and back to **AUTO-HOLD** — the program measures the band again. A new measurement also starts after a band change or a big retune; transmitting does not reset it.
- **How do the depth scales differ?** **AUTO-HOLD** (default): measures for 10 s, then keeps the scale. **AUTO**: the front = the strongest station at this moment, signals may move when someone stronger appears. **Fixed**: only the station's own strength counts; the **Depth range** slider sets how strong a station stands at the very front.
- **Too much noise or too few stations.** Move **Threshold – correction**: higher = cleaner, lower = more weak stations.
- **Signals look torn.** Increase **Join signals** and **Station memory**. On CW and FT8 do the opposite — reduce them or load “Busy band”.
- **The 3D button does not work.** 3D needs a graphics card with **WebGL2** (every modern computer has one). It is not available with the spectrum from the **S-meter sweep**.

**Every option of the window — in one sentence:**

| Option | What it does |
|---|---|
| **Depth** | How far into the distance the picture reaches — more = a stronger sense of space. |
| **Vanishing point – mode** (follows VFO / fixed) and **horizontal (%)** | Where the perspective lines meet horizontally: behind the VFO line or at a fixed place from the slider. |
| **Vanishing point – vertical (%)** | At what height the perspective meets; 0 = at the very top. |
| **Vanishing point with the mouse** | Ctrl + drag on the spectrum moves the vanishing point. |
| **Row height** | How fast the picture falls down — less = slower and a longer history on screen. |
| **Point size** | Thickness of the dots the bands are made of. |
| **Brightness** | Brightness of the whole 3D picture. |
| **Mountains** | Pulls bands up by signal strength and gives them a texture; 0 = off. |
| **Threshold – correction** | The noise limit: higher = less “clutter”, lower = weaker stations show (the program measures the noise by itself anyway). |
| **Depth scale** (AUTO-HOLD / Fixed / AUTO) | What a band's depth depends on: AUTO for 10 s and then a held measure (AUTO-HOLD, default), the station's own strength (Fixed), or the strongest station in the spectrum (AUTO). |
| **Depth range** | With the fixed scale: how strong a station (above noise) is already at the very front. |
| **Station memory** | How many rows a station keeps its depth when it goes quiet for a moment. |
| **Join signals** | Joins broken-up SSB speech into one continuous band; 0 = off. |
| **Depth grid** | A back wall and a floor made of lines at the frequencies labelled on the graph; the floor lines run into the depth towards the vanishing point, just like the signals. Nearer stations hide the grid; 0 = none. |
| **Graph height (%)** | Height of the small spectrum graph above the 3D picture. |
| **Top graph in 3D** | Show or hide the small graph — when hidden, 3D fills the whole height. |
| **Frequency above the VFO** | A frequency box above the VFO line when the top graph is hidden. |
| **VFO – colour / thickness / transparency** | Look of the VFO plane in depth. |
| **VFO – shape** | A thin line, a thick glass pane, or glass as wide as the receive passband (filter). |
| **S-meter scale** | An S1…S9+60 ruler on both sides of the picture — you see at once how strong a band is. |
| **S scale – line colour** | Colour of the line that shows the radio's current S-meter reading. |
| **S scale – line hiding** (on by default) | The S-meter line disappears only where a nearer (stronger) band covers it — the rest of the line stays visible. |
| **Cluster calls** | DX Cluster calls next to their bands; a click tunes the radio. |
| **RX passband effect** | A decorative effect (fire, ice, sparks) in the passband you are listening to. |
| **Presets / Files / Reset / Copy settings** | Saving and loading your own settings, swapping files with friends, back to defaults, settings text for the author. |


---

### 12.7 Detachable windows: spectrum and tabs on another monitor (3.1)

- **Spectrum:** the **⧉** button on the spectrum bar. Click it, or grab it and drag it out of the program window: the spectrum opens in a separate window you can move to another monitor. In the spectrum window: **⛶** full screen (Esc exits), **⤓** dock back.
- **Right-panel tabs:** DX, AUDIO, QMB and LOG have the same **⧉** button on the tab bar. After a click the window opens next to the panel. The **TX and MODES** tabs stay in the main window: they contain transmit buttons, and mode modules always run one at a time (to start another, turn the previous one off).
- **Magnet:** drag the window over its place in the program (the spectrum over the spectrum area, a tab over the right panel). The place lights up green. Hold the window still for half a second and the module returns to its place. Closing the window with its X button also brings it back. **From version 3.7** a much enlarged tab window (the log, for example) no longer jumps back into the panel by itself — use **⤓** or the X button.
- **Tab board:** while the spectrum is in a separate window, its place shows "Place tabs here" buttons. Tabs you click are laid out side by side in equal columns; **✕** returns a tab to the right panel. Nothing is placed automatically. All tabs can be chosen: AUDIO, DX, **PSKR**, **TX**, **MODES**, QMB, LOG. Columns follow the order of your clicks, but **AUDIO is always first** (3.2). The board is in the main window, so transmitting works as in the panel; at the top of the MODES column you pick the module (CW, FT8, FT4, PSK31…) — still only one module runs at a time.
- **Second monitor:** when Chrome asks for permission to manage windows on all your displays, choose **Allow**. Without it, windows return to the main screen after a restart. After allowing it, move the window to the second monitor once more. **Firefox** does not let the program open a window on the second monitor, or open windows at startup without permission for pop-ups — use Chrome when working with several monitors.
- **S-meter:** the **⧉** button next to the S-meter opens a large S-meter with the S bar and the PO, SWR, ALC and COMP meters in a separate window — for example on a second monitor, **⛶** = full screen. The window always keeps the proportions of the meter: when you change its width or height, the other one follows. The S-meter in the program stays in place. Clicking the dial changes its style, clicking ⧉ again closes the window.
- **Module windows do not play audio, use the microphone or transmit.** Audio stays in the main window, also when AUDIO is in a separate window (its sliders and meters work as usual). Settings changed in one window show up in the other at once.
- **Remembered layout:** the program remembers which windows were detached and where they were. On the next start it opens them in the same places (a maximised window fills its monitor again, including the main program window, which returns to the same place and size; full screen is not restored; use ⛶). The first time you detach on a computer with several monitors, Chrome may ask about **window management**: click "Allow" so windows also return to the second monitor. Closing the main window closes all module windows.

### 12.8 FTDX10 and FTDX101D — spectrum from the radio through a board on the ACC socket

These radios send no spectrum over USB, but they do provide it on the **ACC** socket (13-pin DIN on the rear panel). A small, inexpensive board receives these data and passes them to the computer over a second USB cable. The program only **reads** from the board; CAT, audio and transmitting still use the radio's normal USB cable.

**Which radios:** FTDX10 and FTDX101D (on the FTDX101D also the SUB receiver). The FT-710 does not need a board: it has no ACC socket and sends its spectrum over USB. Icom radios send the spectrum over USB (CI-V), and the FTDX3000 and FT-891 do not provide it at all.

**New feature:** tested on a live FTDX10 with the DX10 Console board; the FTDX101D and the other boards have so far been tested only on recordings from real radios. Feedback is welcome.

| Choose in the program | Board | Board firmware (author) |
|---|---|---|
| **ESP32-S3 – MM5AGM** | ESP32-S3 DevKitC-1 | github.com/mm5agm/Yaesu_ACC_Spectrum |
| **ESP32-S3 / STM32 – SLTPLAN** | ESP32-S3 or STM32F103 | github.com/SLTPLAN/FTDX10_WF_HUB |
| **ESP32-S3 – DX10 Console** | ESP32-S3-DevKitC-1 N16R8 (tested by its author on the FTDX10) | dx10console.pl/wodospad.html |
| **RP2040 – rysiekuk** | RP2040-Zero | github.com/rysiekuk/FTDX10_RP2040_SPI_USB |

1. **Board and cable.** The wiring diagram and the firmware are on the board author's page. Selecting a board in sTRXdr does not load any firmware onto it.
2. **Mind the ACC socket:** pin **8** carries **13.8 V**, and pins **9 and 10** key the transmitter — do not connect them. Connect the cable with the radio switched off. You do this at your own risk.
3. **USB.** Connect the board to the computer. If it has two USB sockets, use the data one (marked “USB” on an ESP32-S3, not “COM”).
4. **In the program:** ⚙ Settings → Radio → Radio = **FTDX10** or **FTDX101D**, Spectrum and waterfall = **Board on the ACC socket**, then **Board and its firmware** and **USB port of the board** (↻ refreshes the list) → **Save and apply**. The radio's own ports (CP210x) are not on the list and the program will not open them.
5. **Range:** use the SPAN and CENTER / FIX buttons in the program (over CAT) or set it on the radio. On the FTDX101D the **MAIN | SUB** switch shows the spectrum of the selected receiver, and SPAN and CENTER / FIX then set that receiver.

When there is no spectrum, the program says what to check: “the board sends nothing” — radio on, cable, USB socket; “data in another format” — the selected board or radio is not the one connected.

## 13. Side panel

### 13.1 DX (cluster)
![DX panel](zrzuty/en-bok-dx.png)

1. **Sources** — Telnet, DX Summit, HamQTH, Spothole (POTA/SOTA). Clicking a name turns the source on or off; green = working, the number = how many spots it gave.
2. **Mode** and **Band** — what to show; **in view** = only what the spectrum shows, **band** = the whole current band, **all** = all bands.
3. **needed only (not in log)** — hides stations you have already worked. **Age** — spots older than the chosen time disappear.
4. **The list:** frequency, call, UTC time, below it mode, comment and who spotted it. **Green call** = an entity you are hunting; **✓** = the station is already in your log; a faint row = an older spot.
5. **Clicking a spot** tunes the radio, sets the mode and **puts the call into the log** with a station data lookup.
6. **Map** — a world map with day and night and the line and distance to the selected station. **🌍 DX Globe** — 13.9. **🎯 Hunting** — 13.8.

The colour of a source shows its current state: green = working. If Telnet does not connect, choose another node in ⚙ Settings → **Cluster** (some networks block port 23). Since 3.6 the list also works without a spectrum: “in view” then means the whole band the radio is on. Clicking a spot sets the frequency first and the mode second, so a band button no longer recalls the wrong sideband.

**Not working? Check:** the list is empty — turn on at least one source, set **All** and **all**, untick “needed only”, raise **Age**; check the internet and that “No internet connections” is off (⚙ → Phone / Internet); Telnet does not work — enter your call in ⚙ → Station & QRZ.

### 13.2 AUDIO (receive + program DSP)
![AUDIO panel](zrzuty/en-bok-audio.png)

- **Start / Stop** receive, **Mute**, **Volume**.
- **Volume boost** (0…+12 dB, default 0) — extra gain inside the program when it is still too quiet after setting the volume on the computer and in the program. The boost has a soft limiter, so peaks do not clip hard; at 0 dB the sound is identical to no boost. A large boost also raises the noise, so increase it a little at a time.
- Meters **IN, OUT, NR, AGC, VAD**.
- **Analyser** of the audio spectrum 0–4 kHz in micro-bars (23 Hz resolution) with the filter shape overlaid. **Drag a filter edge** with the mouse (smoothly), **click** a spike (whistle) to place a notch.
- **AI NR** (RNNoise neural network): *Strength / mix*, *Passes* 1× / 2×, *VAD gate*, *Speech sensitivity*, *VAD hangover*, *VAD lookahead*.
- **Mixer — filters / no filters**: how much of the filtered signal and how much of the original (e.g. 50/50). 100% = filtered only.
- **Radio DNR** with level (a radio function, also available here).
- **Audio preset** (since 3.2.0) — buttons at the bottom of the AUDIO tab (the “Audio preset” row): **⤒ Export** saves the current program filter settings to a **.sTRXdr** file (the file gets the name you type, e.g. “SSB 80 m evening”; an empty field = UTC date and time); **⤓ Import** lists the presets and loads the one you pick; at the top there are 4 built-in ones (★) with a description: **Clean phone**, **Weak DX**, **Natural sound**, **Narrow CW** (a built-in preset does not change input gain, boost or mix); **📁** opens the presets folder (`zestawy-audio` in the program data folder). To use a .sTRXdr file from a friend, just put it into that folder. A preset holds only the program filters — no radio settings (RF, SQL, DNR) — so it fits any radio.
- **Spectral NR**, **BPF** (presets SSB, SSB-N, CW, AM, DATA and Low/High sliders), **NB**, **ANF**, manual **NOTCH**, **Equaliser**, **AGC**.
- **Spatial sound (mono → stereo)** — for headphones, off by default: **Haas effect** delays the right channel (1–50 ms), **Crossover** sends low tones to the left ear and high tones to the right (split 300–1200 Hz), **Invert right phase** makes the sound feel wider. It only affects what you hear.
- **Record RX** — records the receive audio to a WAV file in the `nagrania` folder until you click again. The last 60 s are always available in the **Black box** (15).
- **Input gain** (in the AGC box) — signal level before the filters. Always active, also with AGC off; with AGC on the loudness is levelled automatically, so the change is hardly audible.

#### 13.2.1 DSP filters and the VAD gate — in brief

- The program’s **DSP** (digital sound processing) works on the audio you **hear** (receive from the radio) — it does not change the signal on the air or what you transmit. Switching a filter off always brings back the sound “as from the radio”, so feel free to experiment.
- Fighting noise: **AI NR** (neural network; best on speech), **spectral NR**, **BPF** (band-pass filter — choose the preset matching the mode), **ANF / NOTCH** (remove a whistle), **NB** (impulses).
- **VAD** (*Voice Activity Detection*): the program checks whether there is a voice in the audio. The **VAD** indicator in the AUDIO panel lights up when it finds one. With the **VAD gate** on (in the AI NR settings) the program **attenuates the sound more in the gaps without speech** — the noise between words quietens and the voice stays clean.
- **Gate sliders** (in the AI NR section): **VAD gate** (0–100 %) — the higher, the higher the speech-detection threshold and the deeper the attenuation of the gaps; 0 = gate off, sound unchanged. **Speech sensitivity** (0–100 %, default 50 %) — how easily the gate takes the sound for speech, also in AUTO: to the right it catches weaker and fading voices but lets noise through more often; to the left it opens only for clear speech. **VAD hangover** (0–1000 ms) — how long the gate stays open after the last syllable: too short clips word endings, too long lets noise through. **VAD lookahead** (0–30 ms, default 30 ms) — how much the program delays the audio while the gate is on, so the gate can open before the first syllable instead of clipping it; with the gate at 0 the audio is not delayed. With the gate closed the AGC does not raise the noise in the gaps.
- **VAD gate – AUTO** (3.1): the program picks the smallest gap attenuation that still removes the noise (threshold just above how RNNoise rates the noise itself, attenuation only as much as is missing for silence). The *VAD gate* slider is then inactive and what the gate is doing right now is shown next to it: “voice 0 dB” — a voice is detected, the gate is open and nothing is attenuated; “AUTO −12 dB” — a gap, with the attenuation picked by the program. Works only with AI NR on. *Speech sensitivity*, *Hangover* and *Lookahead* stay manual. **AUTO – deepest (dB): 10 / 15 / 20 / 30 / 40** — the attenuation limit, from gentle to strongest (default 20; from about 30 dB the other station's voice may suffer, 40 dB = maximum); pick it for the band conditions. Once the gate recognises a voice, AUTO stops learning the noise (it learns only in the gaps).

- **CW and digital modes** (FT8, FT4, PSK31, RTTY, SSTV): with the module on **you do not have to switch anything off** — the decoder gets the radio audio from before the program's filters, so AI NR and the VAD gate do not harm it. Exception: if you switch off the **pre-filter** button in the CW module, the CW decoder listens after the filters. The filters do change what **you hear**: when copying CW by ear, switch AI NR and the VAD gate off — they are made for speech and can “clip” tones.
- **On SSB** start with a 50/50 mix (the **Mixer** slider), then increase the strength.

**Not working? Check:** word beginnings or ends are cut — set **VAD gate** to 0 or a longer **hangover**; the voice sounds metallic — lower the **AI NR** strength and the **mixer**; a filter changes nothing — **mixer** at 100%, and check you are listening to the program, not the radio speaker; no sound — chapter 7.

### 13.3 TX (transmit)
![TX panel](zrzuty/en-bok-tx.png)

- At the top the **transmit state**: whether it is on and what is missing. **Microphone** — which one is used, **Level** — the bar must move when you speak, **Gain** (−20…+20 dB) — how loud your voice goes to the radio.
- **TX compressor (software)** — evens out your voice so it sounds stronger. Do not combine it with strong PROC in the radio.
- **PTT — hold** — transmits only while you hold it. Below: PO / SWR / ALC / COMP meters.
- **Voice keyer F1–F4** — four recordings, e.g. “CQ CQ”, that the program transmits for you:
  1. Click **⏺** at a number and speak into the computer microphone; **■** ends the recording. Recording transmits nothing.
  2. **F1 ▶** (or the **F1** key, or the button on the bottom bar) **transmits** the message. 🗑 deletes the recording.
  3. **Repeat F1 every … s** — calls CQ again and again, with a pause for listening (6 s by default, 2 s minimum).
  4. To stop: **STOP ■**, **Esc** or clicking F1–F4 again.
  Not working? Check: the recording exists, transmitting is allowed (16.2), the computer microphone is selected and the cursor is not in a text field.
- **TX modulation (depends on the radio)** — radio functions (P-EQ only on the FT-710 and FTDX101D; on the IC-7300 there is no equaliser and it is hidden): **MIC** (radio mic gain), **PROC** + level, **P-EQ** (radio parametric EQ) with two sets: *without PROC* and *with PROC*. The graph shows the 3-band curve (EQ1 100–700 Hz, EQ2 700–1500 Hz, EQ3 1500–3200 Hz); **drag the points** (frequency and level −20…+10 dB) or use the lists; **Q** = bandwidth. **Read from radio** loads the current settings, **Write to radio** sends them (menu EX03 03 02–19).
- **Band SWR sweep** — SWR chart for the whole current band. The first click asks for confirmation; then **hold** the button until the chart reaches the end of the band: the program sets **5 W** and FM mode (an unmodulated carrier), transmits once and tunes the radio through 41 points, reading the SWR at each (about 7–10 s in total, 30 s at most). A point without RF is marked "no RF" (no false 1.00), a point above the SWR limit is cut off at once and marked red, and the sweep continues. Below the chart: progress (e.g. 7/41) and the lowest SWR with its frequency; **Save PNG** saves the chart. Releasing the button stops transmitting at once and restores power, mode and frequency. Requires transmitting to be enabled (chapter 16). Use on an antenna/load.

**Not working? Check:** “no RF” over the whole band — the radio is not transmitting: transmit permission, antenna, a band the radio may transmit on; the whole graph is red — the antenna is not for this band or the cable is disconnected.

### 13.4 QMB (quick memories)
![QMB panel](zrzuty/en-bok-qmb.png)

**QMB** is five quick slots for frequencies (Q1–Q5) in the program:

1. Set the radio and click **STO** in a free row — the frequency and mode are stored.
2. Click the row to go back there.
3. Type a name in the description field (e.g. “SP DX net”); it stays permanently.

**Radio memory** (M01–M99): choose a number and click **MR** — the radio recalls its stored channel. **Not working? Check:** the CAT connection; an empty number changes nothing; the Hamlib profile and the FTDX3000 / FT-891 have no radio memory here.

### 13.5 LOG
![LOG panel](zrzuty/en-bok-log.png)

All QSOs, newest first (up to 500 in the list; the file holds all). Clicking a call opens QRZ.com.

- **Search…** — call, name, QTH, country, locator or comment; next to it the lists of **bands** and **modes**.
- **✎** at a QSO — editing: call, date and time in **UTC (always 24 h, e.g. 18:30)**, frequency, mode, reports, numbers, name, QTH, locator, comment. Then **Save**. You can also delete the QSO in this window (the program asks first).
- **ADIF** — downloads the whole log as a file. **Cabrillo** — the file for a contest organiser (18).
- **Import** — adds QSOs from an ADIF or Cabrillo file. You see a preview first; duplicates are skipped unless you tick them.
- **Get from QRZ** — QSOs from your QRZ.com log (14, item 6).
- **Backup** — a copy of the log in the data folder, `sTRXdr-log-kopie`. The program also makes copies by itself.
- **Clear log** — deletes everything, after asking; an ADIF copy is saved to the Desktop first.

**Not working? Check:** a QSO is not visible — clear the **Search** field and choose “all bands / modes”; import says “0” — these QSOs are already in the log; wrong time — the log is in UTC, not local time; deleted by mistake — load a copy with **Import**.

### 13.6 Speech translator (optional)

The speech translator recognises speech in the received audio (e.g. an SSB conversation in a foreign language) and shows it as text with a translation. **Speech recognition works on your computer** — the audio is not sent anywhere. **Translation needs the internet:** only the recognised text goes to Google Translate (translate.googleapis.com). Without the internet you see the original text. The program uses the open-source **whisper.cpp** (MIT licence).

- It is **off by default** — it downloads nothing and does not load the computer.
- **First start, step by step (internet needed):**
  1. Click **Translator** next to WIDTH / SHIFT in the top strip. A window opens that you can move.
  2. Click ⚙ in that window and **Download** the whisper.cpp program (about 4 MB).
  3. Choose a **model** and download it: **tiny** (about 75 MB) — fastest, least accurate; **base** (about 140 MB) — more accurate; **small** (about 190 MB) — best for SSB, needs a faster computer.
  4. **Speech language**: “detect” or a specific one (more reliable). **Translate to**: one of 12 languages or **Transcription only** (no translation, no internet).
  5. **Turn translator on**. The text appears a few seconds late. **Clear** removes the bubbles.
- The program and models are downloaded only once (Hugging Face and GitHub) into `%LOCALAPPDATA%\sTRXdr\whisper\`.
- The audio source is the **radio audio input** chosen in ⚙ Settings → Audio — without it the translator has nothing to listen to.
- To remove the translator: close the program and delete the folder `%LOCALAPPDATA%\sTRXdr\whisper`.
- Speech recognition loads the processor — on a weaker computer choose the smaller model. It works best on clean, loud speech; in noise and QSB it makes more mistakes.

**Not working? Check:** nothing appears — receive audio must work (the **IN** bar moves) and the model must say “ready”; there is text but no translation — the internet and “No internet connections”; the text makes no sense — choose the speech language, use **small**, widen the radio filter; the computer slows down — use **tiny**.

### 13.7 PSKR — who hears me (3.2)

The **PSKR** tab (next to DX) shows **which stations around the world receive your signal**. The data come from two free services:

- **PSK Reporter** — reports from digital-mode programs (WSJT-X, JTDX, sTRXdr…) for **FT8, FT4, PSK, RTTY**. The program asks for new reports **every 5 minutes** (as the service requests), covering the last hour.
- **RBN (Reverse Beacon Network)** — automatic CW receivers (“skimmers”) all over the world; **CW** reports arrive **live**.

How to use it:

1. Enter your callsign in ⚙ Settings → Station and QRZ (and your locator — then the program computes the distance).
2. In the **PSKR** tab click **Enable**. The program sends **only your callsign** to these services. Disabling stops the downloads. The tab is off by default.
3. Call CQ (FT8, FT4, CW…). After a while the table shows the receivers: **UTC** (when they heard you), **Receiver** (callsign; green = RBN skimmer), **dB** (how strong you are there), **km** (distance from your locator), **Band** and mode, **Country**.
4. **current band / all** — band filter. Above the table: the number of stations and the farthest one. Below the buttons: the status of both services (✓ and the time of the latest data, or an error).
5. **🗺 Map** — the world map window with the stations that hear you (for RBN skimmers without a locator — the centre of the country).

Reports older than 60 minutes disappear. The PSKR tab can also be detached to a separate window or placed on the tab board (12.7).

**Not working? Check:** the table is empty — transmit something and wait 5 minutes (RBN only for CW with “CQ” or “TEST”); your call is entered and the switch is on; ✓ at the service name; choose **all** bands. In versions older than 3.7 the **Enable** button did not work — update the program.

### 13.8 Hunting 🎯 – calls and DXCC entities (3.6; formerly “Call list”)

The **🎯 Hunting** button (bottom of the DX tab) opens a window with two tabs. The program checks Cluster spots on all bands, no matter where your radio is tuned. At least one Cluster source must be on.

**Calls** — each call has its own row and a comment shown in the notification. Asterisk = start of a call, e.g. `3Y*`. Into **Paste a whole list** you can paste many calls at once: separated by commas, spaces or one per line; put a comment after the call (`SP9AGB Arek`). **Split into rows** adds them to the list in alphabetical order; a repeated call is kept once. The list holds up to 200 calls. The same station on the same band and mode — at most once every 30 minutes. When you add a call (or turn on 🔔 for an entity) that is already in the Cluster, the notification appears right away.

**DXCC entities** — the 340 entities of the DXCC list. **✓** means worked; the program marks it from your log (a QSO is enough, no QSL confirmation needed) and shows the number of QSOs and the bands. Click ✓ to correct it, e.g. when the program guessed the entity wrongly from an unusual call; the log itself is not changed, and a second click undoes the mark. From version 3.6.1 the program takes the entity from the DXCC number stored in the ADIF file (files from QRZ and most programs have it) then the name of the island or territory in the log, and the call only when there is neither; expeditions such as 3Y0J (Bouvet) or K1N (Navassa) then count for the right entity. If your log was loaded earlier, load the same file again (or click “Get from QRZ”) and click **Import** without ticking the duplicates: no QSO is doubled, the program only fills in the entity numbers. From version 3.7 the program also knows over 3000 past expeditions and special event stations with their dates, so many of them count without loading the log again, and after an import it tells you how many QSOs were given an entity number and how many have none. With **missing only** on, entities worked in your log are hidden; one you marked by hand stays on the list with ✓. A country with several entities is a group: type “Spain” and you see Spain, the Balearic Islands, the Canary Islands, and Ceuta & Melilla.

- **🔔** next to an entity or a whole group — notify when it appears in the Cluster. It switches off by itself after a QSO with that entity.
- **Notify about all missing entities** — works when the log contains QSOs or entities are marked by hand. Load your log first (LOG tab → Import). The 🔔 bells next to all missing entities then light up; when you untick it, only the ones you switched on yourself remain.
- **Notify about modes** — **Phone**, **CW**, **Digital**; applies to all entities, including those with 🔔. A mode that is off gives no notification and no green label. All are on by default, and one always has to stay on. The **Calls** list is not affected.
- The same entity is announced at most once an hour. Spots older than 10 minutes are not announced.
- **A whole group** — the bell at the group name turns on all its entities at once.

The notification appears on the computer (a click tunes the radio), on the phone, on the watch and in Android Auto; the entity name and the comment are for now shown only on the computer and on the open page on the phone. On the graph and in the 3D spectrum, calls from the list have a red label and stations from hunted entities a green one (also in the spot list). A green label without a notification is correct: the colour stays as long as the spot is on the list, while the notification appears only once.

**What a notification looks like:** a box at the top of the screen with the call, frequency, mode and entity. In version 3.7.0 it disappears by itself after 20 seconds.

**From version 3.7.2** a notification waits until you close it: **✕** closes one, **Close all** closes them all, and a click on the text tunes the radio and closes it too. Clicking elsewhere closes nothing. On the phone page a tap closes it. The same call is announced once per program run, also on another band; after restarting the program, once again. Another station from the same entity is announced too, but not more often than every 10 minutes.

**Not working? Check:** no notifications — a source is on in the DX tab, 🔔 at the entity or “all missing”, the right mode (Phone / CW / Digital); on Windows the program window just has to be open; a worked entity is not counted — import the log again; silence on the phone — allow the app to show notifications.

### 13.9 DX globe with the band advisor (3.6)

The **🌍 DX globe** button (top of the DX tab) opens a separate window with the globe. You can move it to another monitor; the program remembers its position and size, and if it was open when you closed the program, it comes back by itself at the next start. On Windows the globe window stays **always on top**, so it does not hide under the program; turn this off with the **Always on top** button in the panel on the right ("View" section).

![DX globe](zrzuty/en-kula.jpg)

- **What the arcs show:** who hears whom around the world. The light travels from the transmitting station to the one that reported it. The data come from the sources turned on in the DX tab and, when the PSKR tab is on, also from the reports of your own signal. These are "I hear" reports, not confirmed contacts.
- **Controls:** drag to rotate; the mouse wheel zooms in and out. Click a station to see its country, distance, azimuth and who hears it; the **Tune to…** button sets the radio and enters the call in the log. The calls in this box can be clicked too: if a station is only receiving, you see whom it hears, and a click on a call takes you to that station, where the tune button is.
- **Advisor (top and bottom of the window):** the headline says which band is best right now and in which directions. The bars show the number of reports from your area, the ↗ ↘ arrow the change against the previous time window, and three dots the forecast from the Sun (based on SFI and Kp; not available for 6 m and above). Your locator is needed (Settings → Station and QRZ). Quiet does not mean the band is closed: maybe nobody is using it.
- **Bands:** a click adds or removes a band, so you can watch several at once. A double click leaves only one, **All** shows everything.
- **Panel on the right:** from where (whole world, my area, my call only), mode, time window, number, colour, height and thickness of the arcs; switches for rotation, aurora, the Moon, the Sun, city lights, borders, callsigns, reach, greyline and locator fields. **Image quality → economy** relieves a weaker graphics card.
- **The Sun, the Moon, day and night** are real for this moment. The Moon has its natural size and distance, so you usually do not see it; **Show the Moon** sets the view so that it appears next to the Earth, and **Show the Sun** does the same with the Sun. The **Sun** switch hides only its disc and glow; day, night and the band rating stay. The **aurora** is the current map from the US service NOAA; it is not shown without the Internet.
- **▶** plays the last 3 hours (since the program started collecting reports). The **H** key hides and restores all panels.
- A station position marked **≈** is approximate (centre of the country or call area) when the service gave no exact one. A locator from your log or from QRZ / HamQTH takes priority over the home QTH given by the spot service.
- **Not working? Check:** the window does not open — Chrome may have blocked the pop-up (allow it at the address bar); the globe is empty — turn on sources in the DX tab and wait a few minutes; no advisor — enter your locator; the picture stutters — **Image quality → economy**; black screen — the graphics card does not support WebGL2.

### 13.10 Log globe – your contacts on the Earth (from version 3.7.2)

The **🌍 Log globe** button (LOG tab, next to the band and mode selectors) opens a separate window with the Earth and all contacts from your log.

- **What you see:** each station is a dot in the colour of its band, and animated arcs run from your home to the stations. Click a station to see its country, distance, azimuth and the list of contacts with UTC date and time.
- **How the program knows the place:** first it uses the locator saved with the contact. If there is none, it uses that station's locator from other contacts or from QRZ / HamQTH, and finally an approximate place from the callsign or the country (marked **≈** on the station card).
- **Bands at the bottom:** **All** or the selected ones. A click adds or removes a band, a double click leaves only one. The numbers under the bars are contacts on the band.
- **Panel on the right:** period (whole log, last days, a chosen year or your own **range from – to** with UTC date and time, e.g. `2026-12-30 18:30`; without the time the whole day counts), mode, number, colour, height and thickness of the arcs. Below are the switches: **Callsigns**, **Arcs**, rotation, Sun, Moon, city lights, borders. With a large log, arcs are drawn for the chosen number of stations and dots for all of them.
- **▶ Play the history:** contacts pop up on the globe one after another, oldest first, with the callsign and the arc. The corner shows the UTC date and time, and the Sun lights the Earth as it did at the moment of that contact. The first contact of the log stays on the screen longer than the others. The length is set automatically: a short log shows every contact separately, in a large one the camera stops at new countries and the farthest stations, and the more contacts, the longer it is: 50 take about a minute, 2000 about 2.5 minutes, 4 minutes at most. Another length can be chosen under **History and video**. **Esc** stops it.
- **⏺ Save a video:** the same playback saved to an MP4 file in your downloads, for example for your website or social media. You can choose landscape, square or portrait. The program renders the video frame by frame, so it is smooth even on a slow computer; it just takes longer. **Saving puts a heavy load on the computer, sometimes for over ten minutes:** the spectrum and audio may stutter, so do not save a video while operating the radio. Two minutes of video take about 150 MB. Want to send it through Messenger or another chat app? Set **Video size → up to 25 MB**: the picture is a bit smaller and weaker, but the file is light. The video shows only the contacts you selected (bands, period, mode).
- **Not working? Check:** no arcs and the bottom buttons are grey — enter your locator (Settings → Station and QRZ); a new contact is missing — it appears within 15 seconds after saving; the video is not saved — use Chrome or Edge on the computer at the radio; the picture stutters — **Image quality → economy**.

### 13.11 QSL card with the globe (from version 3.7.2)

Any contact in the log can become a ready QSL card: the Earth with the path between you and the other station, and all the details of the contact. Print it or send it.

![QSL card](zrzuty/en-qsl.png)

1. Open the **LOG** tab and click **🌍** next to the contact (beside ✎). The same button, **🌍 QSL card**, is in the contact editing window.
2. The card draws itself within a few seconds. If you like, change the **Text on the card**; the program remembers it.
3. Choose:
   - **Save PDF** – a file for printing, in the size of a QSL card (14 × 9 cm);
   - **Save picture** – a JPG file, for example for an e-mail;
   - **Copy picture** – then press **Ctrl+V** in a messenger, an e-mail or on Facebook and the card is pasted;
   - **✉ Send by e-mail** – a ready message to the other operator opens, with the address from QRZ. The card is already copied: click in the message text, press **Ctrl+V** and send.

Files go to your **Downloads** folder, named for example `QSL-DL1ABC-2026-12-30-2140.pdf`.

**What is on the card:** both callsigns, names, towns and locators, date and UTC time, band, frequency, mode, the report sent, distance and antenna heading. At the bottom your radio, antenna and power from **Settings → Station & QRZ** (empty fields are left out). Day and night on the globe are as they were at the time of the contact.

**Something wrong? Check:**

- **No path on the globe** – the program does not know one of the places. Enter your locator in **Settings → Station & QRZ**, and the other station's locator when editing the contact (**✎**).
- **“~” next to the distance** – the other station has no locator, so the place is approximate, taken from the country. Enter the locator and open the card again.
- **Wrong name, report or time** – correct the contact (**✎**, **Save**) and open the card again.
- **The printer changes the size** – choose “Actual size” or “100%” in the print window.
- **“The card could not be drawn: WebGL2”** – the graphics card or browser does not support 3D graphics; the same applies to the DX globe.
- **There is no “Send by e-mail” button** – QRZ does not give the address of this station (many operators hide it), or your QRZ account is not entered in **Settings → Station & QRZ**. A free QRZ account may not receive addresses.
- **Nothing opens after “Send by e-mail”** – no mail program is set in the system. Use **Copy picture** and paste the card in your web mail. If your mail does not accept Ctrl+V, save the PDF or picture and drag the file into the message.

The card is made on your computer. The program does not send it by itself and does not store the e-mail address in the log.

---

## 14. Log at the bottom, station data, export

![Log bar](zrzuty/en-logbar.png)

1. **CALL** — type it or click a spot / a station on the spectrum / an FT8 decode / a call in the CW chat (key **L** moves the cursor to the call field).
2. The program looks up **station data**: country, CQ/ITU zones, continent (cty.dat — always, offline), name and QTH from **your history**, **HamQTH** and **QRZ XML** (when you enter a login in Settings → Station and QRZ), distance and bearing (beam heading) from the locator. When the station has no known locator and is outside your own country, the program shows an approximate heading to the centre of its country, marked **~**; hover over it to see the long path (LP) too. Your own locator is needed in Settings → Station and QRZ. **A free QRZ.com account does not give programs the locator** (only name and QTH; the rest needs a paid XML subscription), so it is worth entering a login for the free HamQTH too: the program takes from there what QRZ did not give. You can also type the locator by hand when editing a QSO. You also see how many times you have worked the station and on which bands.
3. **RST S / RST R**, **NR S / NR R** (the serial number in contests is filled in automatically).
4. **CONTEST** — "Plain log (no contest)" or the contest name (chapter 18).
5. **Log QSO (Enter)**. A **DUPE** warning appears if the station was already worked on this band (in contests — according to the contest rules).
6. **Export** — always saves an **ADIF file on the Desktop** (`sTRXdr-log-YYYY-MM-DD_HHMM.adi`), and when you enter a **QRZ Logbook API key** in Settings, it also uploads new QSOs to QRZ Logbook (the message shows how many). Since 3.6 the program asks: **New only** (QSOs not yet on QRZ or in the previous file of this kind; upload the `…-log-nowe-…adi` file to QRZ) or **Whole log** (e.g. as a backup). When importing a file downloaded from QRZ, leave **This is a QRZ log** ticked — the program remembers that these QSOs are already there.
   **Your QRZ log without typing on their site (3.6)** — requires a QRZ.com XML subscription and the API key from your logbook settings on QRZ:
   - Enter the key in ⚙ Settings → Station & QRZ and click **Save**. The key works like a password: do not share it.
   - In the LOG tab click **Get from QRZ**. You will see a preview; duplicates are skipped and nothing changes in your QRZ log.
   - The **Send new QSOs to QRZ automatically** checkbox sends each new QSO about a minute after the QSO time, so you have a moment to correct a mistake. Without internet the QSO waits and is sent later. QSOs from before you ticked the box are sent by the **Export** button. Next to it is the tick **contest QSOs too** (from version 3.7.5, 18.2).
   - The program only adds: it never deletes or overwrites anything on QRZ. If you correct or delete a QSO that was already sent, also correct it on the QRZ site.
7. **Clear (Esc)** — clears the fields; from version 3.7.5 the cursor returns to the **Call** field, so you can type the next station right away. **QRZ** — opens the station's page on qrz.com.
8. **Spot** (3.6) — sends the call from the CALL field and the current frequency to the DX cluster. The program always asks first and lets you add a short comment (up to 30 characters), because stations all over the world will see the spot. You need a connected radio, your callsign in the cluster settings and the **Telnet** source turned on. Some nodes accept spots only after registration — you will then see their reply. The same station on the same band cannot be sent again for 5 minutes. Spots cannot be sent from the phone or remotely.

**Not working? Check:** the QSO is not saved — the **CALL** field must not be empty; wrong frequency in the log — connect CAT, the log takes it from the radio; no name and QTH — a QRZ or HamQTH login in ⚙ → Station & QRZ and the internet; QRZ refuses — the API key and a valid subscription; the **Spot** does not go out — CAT, the **Telnet** source and your call.

---

### 14.1 Sending the log to LoTW, eQSL and Club Log (from version 3.7.2)

**What is it?** Three websites where radio amateurs confirm contacts and count countries. When you and the other station both send the same contact, the service confirms it. You do not have to use any of them. You can turn on one, two or all — they work side by side, and alongside QRZ.

| Service | What it is for | What you need |
|---|---|---|
| **LoTW** | confirmations accepted for ARRL awards such as DXCC | the free **TQSL** program and a certificate for your call (it usually takes a few days) |
| **eQSL** | electronic QSL cards | an account on eqsl.cc |
| **Club Log** | a summary of countries and bands | an account on clublog.org and a token |

**Club Log or eQSL is the easiest place to start**, because LoTW needs proof of your licence.

![Service fields in the settings](zrzuty/en-logsend.png)

#### Before you start

1. Click **⚙ Settings** at the top of the window.
2. Click the **Station & QRZ** card.
3. Check that the callsign field holds your call. If not, type it and click **Save**.

#### Club Log, step by step

A “token” is a long string of letters and digits that lets the program into your account instead of a password.

1. Open **clublog.org** in your browser and log in. If you have no account, create one and add your call there.
2. On that site click **Settings**.
3. Click **API**.
4. Click **Create token**.
5. The token is shown **only once**. Select it and copy it (Ctrl+C).
6. Go back to sTRXdr: **⚙ Settings → Station & QRZ**.
7. Click the **Club Log – API token** field and paste the token (Ctrl+V).
8. If new contacts should go out by themselves, tick **send new ones** next to it.
9. Click **Save**. A ✓ appears next to the field and the field itself is empty — that is normal, the program does not show a saved token.

The token works like a password: do not share it. If you lose it, create a new one the same way. Club Log deletes a token not used for 6 months.

#### eQSL, step by step

1. Create an account on **www.eqsl.cc**. If you already have one, go on.
2. In sTRXdr open **⚙ Settings → Station & QRZ**.
3. In the **eQSL.cc – login** row type your user name (usually your call) in the first field and your eQSL password in the second.
4. If new contacts should go out by themselves, tick **send new ones** next to it.
5. Click **Save**.

An eQSL account has a **start date**. eQSL does not accept contacts older than that date. If you have an old log, correct the date on the eQSL site, in your profile.

#### LoTW, step by step

LoTW accepts only electronically “signed” contacts. The free **TQSL** program signs them, using a **certificate**: a file from ARRL proving that the call is yours. You do this once. **Do you already have TQSL with a certificate and a location? Go to step D.**

**A. Install TQSL and request a certificate**

1. Go to **lotw.arrl.org/lotw-help/installation**, download TQSL and install it.
2. Start TQSL. It asks whether to request a certificate — click **Yes**. If it does not ask, choose **Callsign Certificate → Request New Callsign Certificate** from the menu.
3. Enter your call, choose your country and give the date of your **first contact** with this call. Leave the end date empty.
4. Enter your name, address and e-mail. When asked for a certificate password, **leave it empty**: with a password, sending from sTRXdr may stop.
5. Finish and send the request. Do not send it twice, because that cancels the first one.

**B. Prove that the call is yours**

- **Licence from outside the USA:** e-mail a scan or photo of your **licence** and of **one more official document with your name and address** (e.g. a driving licence or a bill) to **LoTW-help@arrl.org**, the address given by ARRL on its site. You may cover document numbers.
- **US licence:** wait for a postcard with a code and enter the code at **lotw.arrl.org/lotw/postcard**.

Then wait for an e-mail with the file **YourCall.tq6** and a login and password for the LoTW site. Check your spam folder too.

**C. Load the certificate and create a location** — on the same computer that sent the request

1. Save the **.tq6** file from the e-mail to your disk.
2. In TQSL click the **Callsign Certificates** tab, then **Load a Callsign Certificate**, and choose that file.
3. Click the **Station Locations** tab and create a new location. A “location” is the place you transmit from: choose your call and enter your locator.
4. At the end give it a name, e.g. `Home`.

**D. Turn on LoTW in sTRXdr**

1. Open **⚙ Settings → Station & QRZ**. If you have only just installed TQSL, close and restart sTRXdr first.
2. In the **LoTW – station location from TQSL** row choose your location from the list.
3. If new contacts should go out by themselves, tick **send new ones** next to it.
4. Click **Save**.

#### Sending

**By itself:** with **send new ones** ticked, a contact goes out about a minute after the contact time, so you have a moment to correct a mistake. Contacts go to LoTW in batches, at most every 10 minutes. Without internet a contact waits and goes out later.

**Older contacts** (from before you ticked the box) are sent by hand:

1. Click **Export** at the bottom of the window, next to the log.
2. Click **Send** next to the service. The number in brackets is how many contacts are waiting.
3. Wait for the message, e.g. “Club Log: sent 25”. A large log may take a few minutes.

![The Export window with the services](zrzuty/en-logexp.png)

**Is the whole log already there?** Click **Mark as sent**. Nothing goes out then; the program only remembers that these contacts are already in the service. Do this only when you are sure.

**Good to know:**

- The service receives only the contact data: calls, date, band and frequency, mode, reports. Names and notes stay with you.
- The program only adds. If you delete a contact in the program, delete it on the service's site too. A corrected contact is sent again; remove the old version on the site yourself.
- Contacts from the CB band (11 m) are not sent.
- The password and token are encrypted on the disk and do not go into the settings backup. On a new computer enter them again.

**Not working? Check:**

| Message | What to do |
|---|---|
| “turn on in Settings → Station & QRZ” | This service is not set up yet. Fill in its fields and click **Save**. |
| “wrong password or token” | Type the password again. In Club Log create a new token. |
| “wrong eQSL password or QSOs older than the account start date” | Check the password by logging in on eqsl.cc. If it is right, correct the start date in your eQSL profile. |
| “this account does not have your call sign” | Add your call in the Club Log settings and check your callsign in sTRXdr. |
| “TQSL not found” | Install TQSL and restart sTRXdr. |
| “no location in TQSL” | Create a location in TQSL (part C). |
| “TQSL sent nothing” | The reason is in brackets. *No valid callsign certificates* = there is no certificate for this call. If the contacts are already in LoTW, click **Mark as sent**. |
| “TQSL is not responding” | The certificate probably has a password. Remove it in TQSL. |
| “not accepted …” | The service refused single contacts; the reason is in brackets. Correct them in the log and send again. |
| “no connection” | Check the internet and whether “No internet connections” is on (⚙ → Phone / Internet). |

When the password, token or certificate is wrong, the program stops sending by itself. Correct the data and click **Save**, and it starts again.

### 14.2 Your own locator base (from version 3.7.2)

A **locator** is a short way to write a place on the Earth, e.g. `JO90MT`. From it the program knows the distance, the antenna heading and the station's place on the globe.

**You do not have to turn anything on.** Whenever the program sees a call together with a locator, it remembers it: from FT8 and FT4, PSK Reporter, QRZ, HamQTH, your log, some spots, and from CW, PSK31 and RTTY conversations when the station gives its locator.

- **When does it help?** When the locator is neither in QRZ or HamQTH nor in your log. Instead of the centre of the country you then see the real place.
- **How many are there?** ⚙ Settings → Station & QRZ, the sentence “Your own locator base: … call signs”. The number is small at first and grows as you use the program.
- **Where is it?** Only on your computer, in the file `sTRXdr-lokatory.txt` (3.4). Nothing is sent anywhere. To start from zero, close the program and delete this file; the locators from your log come back by themselves.
- **How many fit?** 100 thousand calls. After that the oldest ones drop out.

**Not working? Check:** the number stays at zero — a log without locators and a new program, turn on FT8 for a while (17.2); a locator is wrong — the station has moved or gave a wrong one, type the right one when editing the QSO, because the log comes before the base; a station with `/P` — the program deliberately does not remember its place, because it is not home.

---

### 14.3 Log fields in the middle of the screen, handier in contests (from version 3.7.5)

This is how the bottom bar looks right after installing or updating. Prefer the old layout? Untick ⚙ Settings → **Appearance** → **Show log fields in the centre**.

- **On the left:** recent contacts over the full height of the bar. The time is UTC; point the mouse at it to see the date too. Scroll the list with the mouse wheel through the whole log.
- **In the middle, first row:** Call, RST S, RST R, serial sent, serial received, **Log QSO** and **Clear** — everything you use for every contact.
- **Second row:** name, QTH, note, contest, **QRZ**, **Spot** and **Export**.
- RX volume, the black box and PTT stay on the right.

**Contesting without the mouse:** type the call → **space** (the cursor moves to the **received serial**) → type the number you received → **Enter** logs the contact and the cursor returns to the Call field. **Esc** clears the fields. **Tab** moves through the fields in the same order as on the screen.

**Not working? Check:** space does not move the cursor — the option must be on and the cursor must be in the Call field; the contact list is cut off — a small screen shows less, scroll it with the wheel; the full list is also in the **LOG** tab.

---

## 15. Bottom bar

- **RX** — volume, 🔊 mute, **AI NR**, **ANF**, **NB** (quick switches for the program filters).
- **Black box · 60 s** — the large button opens the player. The program always keeps the **last 60 s of receive** (with your AUDIO filters).
  - **Sound graph:** click anywhere or drag the line — it plays from that point at once. **⏪ 10 s / 10 s ⏩** jumps, **▶ / ⏸** plays and pauses, **0.5× / 0.75× / 1×** slows down without changing the voice pitch.
  - **Part:** two handles below the graph select a part. **🔁** repeats it in a loop, **🔒 Keep** stores it on a permanent list, **💾 WAV** saves it to a file.
  - **Kept recordings** (the list below the graph): the description automatically gets the **UTC** date and time, frequency and mode — add the rest (e.g. the callsign) and press Enter. ▶ opens the recording on the same graph, 💾 downloads the WAV file, 🗑 deletes it. Files: the `nagrania/skrzynka` folder.
  - During playback **live receive is muted** while the black box keeps recording. On pause and at the end the radio sound returns by itself; **■ LIVE** also returns to the current graph. Transmitting (PTT) or switching audio off stops playback immediately. Playback goes only to the computer speakers, never to the radio.
- **CQ / F1–F4** — voice keyer: transmits the messages recorded in the TX tab (13.3). A lit button = there is a recording.
- **ATU** (tuner on/off), **TUNE** (tune the tuner, with confirmation), **PTT** (hold; Space).

**Not working? Check:** the black box is empty — receive audio must be on; **ATU / TUNE** grey — the radio lacks this over CAT; **PTT** does not transmit — 16.4 and 28.

---

## 16. Transmitting from the computer microphone — step by step

**How it works:** the program keys the radio with a CAT command (transmit / receive) and sends the computer microphone audio to the radio over USB — **only while you hold PTT**. How the radio takes the audio is set in the radio menu (chapter 5): FT-710 — MOD SOURCE = AUTO; FTDX101D — SSB MOD SOURCE = REAR + REAR SELECT = USB (the radio microphone is disabled; **to be confirmed**); IC-7300 — DATA OFF MOD (**to be confirmed**).

### 16.1 Microphone in Windows
1. Connect a microphone (a USB headset or a jack microphone). Windows: *Settings → System → Sound → Input* — choose the microphone, say something and check that the bar moves. Set the input volume to about 70–90%.
2. *Settings → Privacy & security → Microphone* — turn on **Microphone access** and **Let desktop apps access your microphone**.
3. Do not choose *Microphone (USB Audio CODEC)* as the microphone — that is receive from the radio.
4. A headset is recommended — the loudspeaker then does not feed back into the microphone.

### 16.2 In the program
1. ⚙ **Settings → Transmit**: **PC microphone**, **Output to the radio** = *Speakers (USB Audio CODEC)*, **🎙 Mic test** (level without transmitting).
2. **Max single transmission (s)** (default 180 s).
3. Tick **Allow transmitting from the program** and confirm. The setting stays permanently; the same box turns it off.
4. ⚙ **PTT & shortcuts**: the PTT key (default **Space**) — you can assign a mouse side button or a USB pedal.
5. **TX audio band (Hz)** — from–to, which tones of your voice go to the radio. **Allow FT8/PSK through another output** — leave it unticked; it is only for a separate audio interface (e.g. FT-891). **Apply** confirms the changes.

### 16.3 Test on a dummy load (before the first transmission into an antenna)
1. A dummy load or a matched antenna, low power (5–10 W).
2. SSB, a free frequency, the modulation source set in the radio (chapter 5).
3. Hold PTT and speak normally. Watch **ALC** — it must not enter the red zone. Too strong → reduce *Gain* in the TX tab or the modulation level from USB in the radio (FT-710 USB MOD GAIN, IC-7300 USB MOD Level; FTDX101D: SSB OUT LEVEL / the menu level — to be confirmed).
4. Check the safeguards: release PTT (immediate receive), hold it and click outside the window (receive), set the limit to 10 s and hold longer (receive after 10 s).
5. The radio's own PTT microphone must transmit from the radio microphone, not from the computer (FTDX101D: with SSB MOD SOURCE = REAR the radio microphone is disabled).

### 16.4 Transmit safeguards
- PTT only **while held** (no latching). The window confirms “holding” about every 150 ms; **no confirmation for 0.7 s = receive** (watchdog). In remote operation the tolerance is larger (1.5 s) because the link may be slower.
- A **time limit** for one transmission (default 180 s, range 10–900 s) and **one transmit source** at a time (computer, phone, keyer, CW, FT8, PSK31, SSTV).
- **Consent to transmit** in the settings (off by default) and a **separate consent for the phone / remote client**.
- **SWR protection:** the program stops transmitting when the radio reports high SWR or when the meter shows more than the set limit twice in a row (⚙ → Transmit, **4.0** by default, range 1.5–9.9). Digital modules will not transmit then.
- Disconnecting CAT, closing the program or the window always switches transmit off first.
- A red **ON AIR** bar with time and source, a red window frame. **Stop TX** interrupts any transmission.
- **The radio protects itself too** — set the TOT (chapter 5): FT-710 / FTDX101D: TX TIME OUT TIMER; IC-7300: Time-Out Timer (CI-V). The installer requires you to confirm that you will do it.
- The program sends the radio only commands from the official manual of that radio (a whitelist).

**Not working? Check:** PTT does nothing — (1) transmit permission in ⚙ → Transmit; (2) CAT connected; (3) audio on; (4) the cursor is not in a text field (Space then types a space); (5) click the program window. **The radio transmits but with 0 W** — “Output to the radio” is not the radio card, or the radio has the wrong modulation source (chapter 5). **Transmitting stops by itself** — time limit, SWR, a stuttering window (chapter 24) or a weak link in remote work. **Distorted voice** — lower Gain, watch ALC.

---

## 17. Modules — the MODES tab

The **MODES** tab in the side panel contains the modules: **CW**, **FT8**, **FT4**, **PSK31**, **RTTY**, **SSTV**, **FM 10 m**, **METEO**, **WINLINK**. **One module is active at a time** — switching another one on first switches the previous one off (the radio returns to its settings).

![MODES — FT8](zrzuty/en-bok-ft8.png)

Rules common to the modules:
- **Enable module** — the program **remembers the present radio settings** and applies the “Module settings” (an editable list: ⚙ Settings → *CW / FT8 / PSK31 / SSTV conf*, or the **FT8 / PSK31 / SSTV settings** button in the module — **Save** permanently, **Defaults**). The list is for the current radio; each radio has its own.
- **Disable module** — the radio returns to the remembered settings (phone mode, frequency, power, PROC / COMP). If the program were interrupted midway (e.g. a power cut), it restores them on the next connection.
- The digital modules (FT8, FT4, PSK31, RTTY, SSTV) transmit through the same PTT mechanism as the microphone: transmit consent, time limit, SWR protection, **Stop TX**. They transmit only when the radio is in **DATA** mode and the DATA modulation source is **USB** — if not, the reason is shown under the panel.
- The radio's **PROC / COMP** is set to **0** (off) for the whole time a digital module works and is restored only when the module is switched off — also after Auto TX, “Transmit”, Stop TX, a power change and QSY.
- **Power:** only with the program's top **POWER** slider (a module has no separate power slider). Entering FT8 sets **40 W**, PSK31 — 30 W, SSTV — 25 W (values from the “Module settings”; after the module is switched off the previous power returns).
- **The radio settings for the modules** are changed in ⚙ Settings → **CW / FT8 / PSK31 / SSTV conf**.

**Not working? Check:** no module transmits — transmit permission (16.2), CAT (6.2), audio and **Output to the radio** (7); the radio transmits with 0 W — chapter 28.2; a module does not switch on — release PTT and switch the previous module off.

### 17.1 CW — Morse chat

![CW](zrzuty/en-cw.png)

The CW module works like a messenger: **what you receive appears as bubbles on the left**, what you send — on the right. Decoding runs all the time; it pauses while you transmit and resumes automatically afterwards.

#### 17.1.1 Preparation (once)
1. Enable transmitting from the program (16.2). CW is sent by the **radio's keyer** (the text goes into a keyer memory and the radio sends it), so you need no key or interface.
2. Connect an antenna / load, set the power.

#### 17.1.2 Step by step — CW console
1. **CW** tab in the side panel → **Enable module**. The program remembers the current radio settings and applies **CW conf**: CW-U mode, break-in, keyer, keyer memory 5 = text, DNR off. The side panel widens, the spectrum narrows.
2. Tune a CW station (click on the spectrum). The received text appears live in a bubble, in colours: **call** (blue), **name** (amber), **RST** (green), **prosigns** K / KN / SK / BK / AR (red), **Q-codes** (purple). Hovering over an abbreviation shows its meaning.
3. **Click the other station's call** in the text — it becomes the **QSO partner** (the **DX call** field in the bar lights up; next to it **DX name**, and **QRZ** looks the station up and fills in the name). Since 3.6 the partner’s call always stands apart in the received text: “RK3QDE” → “RK3Q DE”, and when it arrives with one letter or digit missing (e.g. “RK3”), the program completes it. A completed call is in italics with an amber underline; hover over it to see what was really received.
4. Below the chat: a plain **explanation** of what the station sent (who is calling, to whom, report, name, QTH, closing), a literal translation of the abbreviations and a **suggested reply** in proper QSO order with your call, name and QTH from ⚙ Settings → Station (if missing, the program asks you to fill them in). Example: to "CQ … I8DFP K" → "I8DFP DE SQ9TN SQ9TN K"; to a report → "… UR RST 5NN 5NN NAME … QTH … HW? … KN"; to 73 → "… TNX FER QSO 73 GL SK".
5. Modes: **AUTO** — the suggestion is typed into the send field (it does not overwrite text you typed); **MANUAL** — the suggestion is only shown, the **to box** button inserts it; **MACRO** — no suggestions, macros only. **Nothing is ever sent by itself** — only **SEND** or **Enter** transmits (with the TX time limit, watchdog and SWR protection). **STOP TX** stops sending, **CONTINUE** puts the stopped text back into the field.
6. **Match** (on) — your sending speed follows the other station's speed (8–40 WPM). The **WPM** slider sets it manually.
7. **Quick log** under the send field: **Call**, **Name**, **Rcvd** (RST received), **Sent** (RST sent), frequency and UTC time — filled in with suggestions from the conversation (you can edit them); **SAVE** logs the QSO, **NEW** clears the fields. The same data is in the log bar at the bottom of the window.
8. **Turns** (3.2): received text is split into separate bubbles — a new bubble starts after a longer pause, after an ending such as K / KN / BK / SK, or when the sender changes. The program recognises the sender from the text (“DE SP5ABC”), from the tone pitch and from the speed — everyone sends a little differently, so a conversation of two stations does not merge into one text. Clicking a call in a bubble sets it as the other station.
9. **Call sign hint** (3.6): when a call sign came out uncertain (e.g. “RTUM7NY”) and the cluster, or the earlier chat, has a similar station on this frequency, a line “maybe: RT27NY?” appears under the text. If QRZ or HamQTH knows the call, the hint shows ✓. The received text is not changed, and the call goes into the field only when you click it. The **hints** button turns this off.
10. **End QSO** — a line with UTC time, call and frequency appears in the chat, the program offers to log the QSO and starts the next contact. **⤓ TXT** saves the whole chat (all QSOs, received and sent, separators, UTC times, frequency) to a .txt file (UTF-8, Desktop by default, name sTRXdr-CW-YYYYMMDD-HHMM.txt). **✕** clears the chat (with confirmation). The chat is kept after a program restart.
11. **Macros**: CQ, QRZ?, 5NN, TU, AGN, ?, QTH, 73 — click to send. **Shift+click** opens a small window for changing the text and, from the next version after 3.7.5, also the button name (up to 12 characters). Variables: `{MY}` your call, `{CALL}` the other call, `{RST}`, `{GRID}`.
12. **Disable module** (or close the program) — the radio **returns to the settings from before CW** (phone).

**Not working? Check:** the radio does not transmit after **SEND** — transmit permission (16.2), **BK-IN** in the radio, and on the FTDX101D and FTDX10 also the CW port (17.1.3); the text makes no sense — click exactly in the middle of the signal, narrow the filter, use weak-signal mode only for a weak station; nothing is decoded — receive audio must work (7); more in chapter 28.8. **The FTDX3000, FT-891 and the Hamlib profile** do not send CW text from the program — reception and the decoder work.

#### 17.1.3 CW on FTDX101D and FTDX10 — the second USB port (CW port)

On FTDX101D and FTDX10 the CW module transmits differently than on FT-710: the program itself keys the **DTR** line of the radio's second USB port. The radio shows two COM ports on the computer: the **Enhanced COM Port** (used for CAT) and the **Standard COM Port** (used for keying). The sending speed is the **WPM** setting.

**What you need to do (once):**

1. Connect the radio with the USB cable and check that both radio ports are present in the system (Windows: Device Manager → Ports (COM & LPT); Linux: `/dev/ttyUSB0`, `/dev/ttyUSB1`; macOS: two `/dev/cu.…` ports).
2. In sTRXdr connect CAT to the **Enhanced COM Port**, as before.
3. Open ⚙ **Settings** → **CW / FT8 / PSK31 / SSTV conf** tab. Only when FTDX101D or FTDX10 is selected, the **Port CW** (CW port) field is shown there.
4. In **Port CW** select the **second** port of the radio — the **Standard COM Port** (not the one used for CAT). The choice is remembered.
5. Switch on **BK-IN** (break-in) in the radio, so that the radio switches to transmit when keyed.
6. In the radio set **PC KEYING = DTR**: press **[FUNC]**, select **CW SETTING → MODE CW → PC KEYING → DTR** and save with the **[FUNC]** key. The program does not change this setting itself.
7. Switch on the **CW** module. The program checks that everything is OK.

**What the program does itself:**

- When the **CW module is switched on**, it checks the **PC KEYING** setting in the radio. If it is **DTR**, it opens the CW port with DTR off. If it is not DTR (or the radio does not answer), it shows a message asking you to set DTR, and CW transmission stays unavailable until you set it and switch the module on again.
- When the **CW module is switched off** and when the program is closed, it releases DTR and closes the CW port. The program does not change **PC KEYING**, neither when the module is switched on nor when it is switched off.
- When using programs other than sTRXdr, it is recommended to turn **PC KEYING** off (set it to **OFF**).
- **STOP TX**, the transmit time limit, SWR protection, switching the module off and closing the program always release DTR, so the radio never stays in transmit.

**Messages when switching on the CW module:**

| Message | What to do |
|---|---|
| **CW port: — Select the CW port in Settings – the radio's second port (Standard COM)** | The CW port is not selected. Do steps 3–4 above and switch the CW module on again. |
| **Cannot open port … – close other programs using this port** | The port is used by another program (e.g. a logger or a CW program) or does not exist. Close that program, check the USB cable and the port selection, then switch the CW module on again. The same message appears if the CAT port was selected as the CW port. |
| **PC KEYING: DTR Set PC KEYING = DTR in the radio menu: [FUNC] → CW SETTING → MODE CW → PC KEYING → DTR. If the radio is also used with other programs, turn PC KEYING off (OFF) when you finish working in sTRXdr. If you use only sTRXdr, it can stay on.** | PC KEYING in the radio is not set to DTR, or the radio did not answer the read. Set PC KEYING = DTR in the radio menu, check the CAT connection and switch the CW module on again. |

#### 17.1.4 CW conf
The **CW conf** button (or ⚙ Settings → **CW / FT8 / PSK31 / SSTV conf**) shows the list of radio settings that the module changes. You can add/change an item, **Save** (permanent) or **Defaults**.

#### 17.1.5 Chatting with a friend
The module is good for a free conversation: type sentences and press Enter — longer text is split into parts of up to 50 characters (the radio's keyer memory) and sent one after another. Polish letters are converted to Latin (Ą→A, Ł→L etc.).

**Note:** the decoder works well on clean and medium signals; on very weak signals (in the noise) it makes more mistakes — help it with a filter (BPF CW in AUDIO) and a narrower radio filter.

#### 17.1.6 Band plan, decoder and weak signals

- **Retuning by the band plan is off by default.** Entering and leaving the CW module **does not change** your frequency — you tune yourself and stay where you are after switching the module off. If you want the module to set the start of the CW sub-band, enable that option in **CW conf**.
- **Pre-roll:** the decoder keeps the last **about 1.5 s** of audio. When it locks onto a tone it **decodes backwards**, so it does not lose the first characters of a call.
- **Fast tone change:** after retuning (a click on the spectrum, a frequency change) the decoder looks for the new tone immediately.
- **Weak-signal mode:** detection thresholds relative to the noise (SNR) and a wider tone range. Enable it when a station is barely audible; leave it off for strong signals.
- **Before / After the filter** — where the decoder takes its audio: **before** the program’s filters (BPF, NR from the AUDIO tab) or **after** them. It concerns the **program’s filters**, not the radio’s. Default is “before” (the full signal); choose “after” when a narrower program filter helps cut off a neighbouring station.
- For very weak signals a narrower radio filter and a matching tone help (the radio’s sidetone = the decoder tone).
- **Noise and fading (3.2):** the decoder tells characters from noise better and does not lose letters when the signal fades (QSB). In plain noise, with no station, it does not print random letters.
- **Farnsworth (3.2):** many stations send letters fast but with stretched gaps between them (e.g. 25 WPM letters with 15 WPM spacing). The decoder learns the gaps a station makes, so word spaces come out right (earlier such text broke into single letters).
- **The sender’s speed and spacing (3.6):** the decoder also learns the gaps between letters and between words from the sender, and when noise drags the speed too low it returns to the right one by itself. Strong stations therefore show far fewer “_” and run-together letters. Errors still happen when the signal fades deeply.
- **Reading older text (3.6):** when you scroll the conversation up, the view stays put and new text is added at the bottom. Scroll all the way down to follow reception again. PSK31, RTTY, FT8, FT4, the translator and the Winlink log work the same way.

---

### 17.2 FT8

![FT8](zrzuty/en-ft8.png)

FT8 is a digital mode: stations transmit in turns in 15-second periods, and a QSO is an exchange of short messages (callsign, locator, report, RR73). The program does most of it automatically.

#### 17.2.1 Preparation (once)
1. **Your station**: ⚙ Settings → Station & QRZ → callsign and locator → Save.
2. **Transmitting from the program** enabled (chapter 16.2) and **Output to the radio** = *Speakers (USB Audio CODEC)*.
3. A computer with internet — the program checks the time against **NTP** servers by itself (the FT8 header shows “NTP ±0.0 s”) and counts periods by NTP, not by the Windows clock. **Without NTP synchronisation the program does not transmit.**
4. In the radio: the menu as in chapter 5 (the module sets DATA MOD SOURCE itself).

#### 17.2.2 The first QSO step by step
1. **MODES → FT8 → Enable module.** The program remembers the radio settings and applies the **FT8 conf**: DATA-U, DATA modulation source = USB, no NB / DNR / DNF / NAR, PROC / COMP = 0, power **40 W** (the top POWER slider).
2. Set the FT8 band and frequency (USB dial): **1.840 · 3.573 · 7.074 · 10.136 · 14.074 · 18.100 · 21.074 · 24.915 · 28.074 · 50.313 MHz**.
3. After 15–30 s the **decode list** appears: UTC time, dB (SNR), DT, Hz, message and country. **Green** = CQ, **red background** = someone is calling you, dimmed = the station is already in the log.
4. **Answering a CQ:** turn **Auto TX** on and click a CQ row. The program sets the correspondent, picks the right period and starts the sequence: your callsign + locator → report → RR73 / 73. The callsign goes to the log with the correspondent's data.
5. **Your own CQ:** turn **Auto TX** on and click **CQ**. CQ alone, without Auto TX, transmits nothing. When someone answers, the program runs the QSO.
6. **Auto TX** — when on, the program transmits by itself in its periods (only when the conditions in 17.2.3 are met). **Stop TX** interrupts at once.
7. **Back to CQ** — returns to the last CQ call.
8. **Auto-log** — after RR73 / 73 the QSO is saved by itself (mode FT8, reports, locator).
9. The small **0–3 kHz waterfall** at the top shows the channels; **clicking** sets your transmit frequency (**TX Hz**, preferably a free spot). **even / odd** — the transmit period. **From version 3.7:** the **⇤** button in the list header moves it to the place of the big waterfall (FT8 and FT4): you see a longer time and the free spots, the top graph stays, and the message list is longer. The 3D spectrum is off for that time and returns with the big waterfall. Change the height by dragging the bar between the graph and the waterfall. The big waterfall returns when you click again or switch the module off; the program remembers your choice for the next time FT8/FT4 is switched on.
10. **Macros**: CQ DX, CQ POTA, 73, RR73. A click inserts the message, **Shift+click** edits it. **Map** shows the received stations on a world map.
11. **Disable module** — the radio returns to its phone settings.

#### 17.2.3 When the program transmits automatically
Only when all of these hold at once: transmitting from the program is enabled, **Auto TX** is on, the program window is open (audio), NTP time is synchronised, the radio is connected, the radio is in DATA mode, the DATA modulation source = USB, the radio does not report high SWR. If any condition is not met, **the reason is shown under the decode list**.

| What you see | What to do |
|---|---|
| nothing is sent after clicking **CQ** | turn **Auto TX** on |
| it transmitted a few times and stopped | the QSO is finished or there were 5 tries without an answer — click **Next** |
| “transmitting is off” | permission in ⚙ Settings → **Transmit** |
| no NTP time | the internet; untick “No internet connections” in ⚙ Settings → **Phone / Internet** |
| the radio is not in DATA / wrong modulation source | switch the module off and on again; check the radio menu (chapter 5) |
| TX is lit but the power is 0 W | wrong **Output to the radio** — 28.2 |
| an empty list although signals are on the waterfall | 28.7 |
| transmission breaks off half-way | the program window stutters — close unneeded programs, use Chrome, update the program (chapter 24) |

#### 17.2.4 Watchdog and Auto TX — how it works
- **“Next” button.** After every finished QSO (RR73 / 73) the automation **stops** and the **Next** button next to Auto TX lights up. The program sends the next CQ or answer **only after you press Next** (the highlight goes off). The same after **5 transmissions without an answer** — the sequence stops (under the list: “brak odpowiedzi po 5 emisjach – sekwencja zatrzymana” = no answer after 5 transmissions) and waits for Next. This is a regulatory requirement: QSOs may not be fully unattended.
- **Operator presence watchdog.** When there is no action of yours in the FT8 module (click, key, mouse wheel) for the set time, transmitting is switched off (under the list: “brak akcji operatora przez N min – nadawanie wyłączone” = no operator action for N min – TX off). Time: ⚙ Settings → **CW / FT8 / PSK31 / SSTV conf** → **FT8 operator watchdog (min)**, 1–30, default 6.
- **Do not leave the station transmitting automatically (FT8 and other digital modes) without operator supervision.**
- **Every action of yours** (clicking a decode, CQ, Back to CQ, changing the correspondent) **resets the watchdog counter**.
- The safeguards of a single transmission do not change: time limit, SWR, consent, **Stop TX**. Switching Auto TX or the module off ends transmitting.

#### 17.2.5 Hints
- The **ALC** level in FT8 should not exceed half — too strong a signal from the computer may be distorted. **From version 3.7** you lower it with the **TX level** slider below the **Stop TX** button (shared by FT8, FT4, PSK31, RTTY and SSTV; it does not change the microphone). When ALC goes above half, the program shows a message, and with **AUTO** on it lowers the signal by itself while transmitting; it never raises it. The lowered level stays, also between transmissions, until the module is turned off. From version 3.7.2 there is a **max ALC** field next to **AUTO** (10–95%, 50 by default): enter how far ALC may go (if the power drops too much, enter more, e.g. 80, and raise the slider); AUTO and the message act only above that value. With the Hamlib profile this works only if the radio reports ALC through Hamlib: the **ALC** meter in the program must move while transmitting. Keep **PROC LEVEL** low (the program sets it to the lowest level by itself while the module is on). Closing or changing the module returns the level to 100%. In older versions reduce the USB modulation level in the radio (FT-710 USB MOD GAIN, IC-7300 USB MOD Level) or the power.
- Call stations with a good SNR. Transmit on a free frequency.
- **Two decoding passes (3.2):** after the first pass the program “subtracts” the decoded stations from the period recording and searches again — weak stations hidden next to strong ones come out. In tests on 77 recordings: about 13% more decodes (about 70% of what WSJT-X decodes), no previously decoded station was lost, and decoding finishes in time before your transmission.
- **SNR report** (3.2) computed as in WSJT-X — strong stations also get a true report (earlier all strong ones got about −08).

### 17.3 PSK31

![MODES — PSK31](zrzuty/en-bok-psk31.png)

- **Mode:** BPSK31 (default) or **BPSK63**. **Enable module** — as in the other modules (DATA-U, DATA source = USB, no NB/DNR/DNF/NAR, PROC/COMP = 0, power 30 W).
- **Receive:** a decoder with automatic tuning (AFC). Set the **audio frequency** (default 1000 Hz) in the field / by clicking the waterfall; the **Signal** indicator shows the SNR. **Squelch SNR** (default 6 dB) hides text weaker than the threshold; **show all** disables hiding.
- **Transmit:** type text (1–500 characters) and **SEND ⏎** (Enter); the **Callsign** field and the **CQ, ANS, RST, 73** macros insert ready-made texts; **Stop TX** interrupts. The program computes the text duration — if it exceeds the transmit limit (default 180 s) it refuses. It also refuses at a power above **50 W** (PSK31 is a continuous mode) and at high SWR. Macros only put text into the field — **SEND** transmits it. **UR IMD** inserts the quality of the other station’s signal.
- Conditions as in FT8: transmit consent, DATA mode, DATA source = USB, the audio window open.
- Icom radios have no separate PSK31 mode; the program uses USB-D and the signal from the computer, so you work the same way.
- **Not working? Check:** no text — click exactly on the signal on the waterfall, lower **Squelch SNR** or turn **show all** on, check the speed (BPSK31 / BPSK63); it does not transmit — the reason is below the panel, and power must be 50 W or less; 0 W — 28.2.

### 17.4 SSTV

![MODES — SSTV](zrzuty/en-bok-sstv.png)

- **Modes:** Martin M1/M2, Scottie S1/S2/DX, Robot 36/72, PD50/90/120/160/180/240/290. The mode is detected from the image header (VIS) or, when there was no header (switched on mid-image, fading), from the line rhythm after a few seconds. The screen is then cleared and the image is drawn from that point. An unsupported mode is shown with its name and code.
- **Mode** below the image: normally **Auto**. If detection fails, choose the mode by hand; switching the module on again returns to Auto.
- **Radio:** the module sets a 3000 Hz filter (Yaesu) and, on 160, 80 and 40 m, the lower sideband (DATA-L), as SSTV is sent there; DATA-U on higher bands. Frequencies: 3.735, 7.165, 14.230 MHz. After changing the band by hand, switch the module off and on so that the sideband matches.
- **Receive:** *Enable module* → the picture appears live. **Abort receive**, **Clear screen**. Finished pictures go to the **Gallery** (stored in `%APPDATA%\sTRXdr\sstv`); **Select all**, **Export PNG**, **Delete selected**.
- **Transmit:** **Choose image…** → choose the **mode** → the **callsign on image** option (adds your callsign) → **Transmit**; **Stop TX** interrupts. The picture is scaled to the mode size. The transmit time must fit within the **single transmission limit** (Settings → Transmit) — 180 s by default. When a picture takes longer the program refuses and shows the time. Longer than 180 s are **Scottie DX (270 s), PD180 (188 s), PD240 (248 s) and PD290 (289 s)** — raise the limit for them. Other times: Martin M1 115 s, M2 59 s, Scottie S1 110 s, S2 72 s, Robot 36 and 72 — 37 and 73 s, PD50 51 s, PD90 91 s, PD120 127 s, PD160 161 s.
- Transmit conditions as in FT8 (DATA, source USB, SWR, consent). Default power 25 W (SSTV transmits continuously for about 2 minutes).
- **Not working? Check:** no picture — frequency and sideband (14.230 USB, 3.735 and 7.165 LSB), receive audio (7), choose the **Mode** by hand; the picture is slanted — the sound stutters, close other programs; it does not transmit — choose a picture and check the limit in ⚙ Settings → **Transmit**.

### 17.5 FM 10 m

![MODES — FM 10 m](zrzuty/en-bok-fm.png)

A tuning module for 10 m repeaters (IARU R1): **Channel** (the repeater list) or manually **Frequency (MHz)**, **Shift** (direction) and **Offset (kHz)**, **CTCSS tone (TX)** (ENC). **Set radio** writes the parameters into the radio, **Read** reads them from the radio. The module does not transmit by itself — you transmit with the microphone (chapter 16).

- FT-710 and FTDX101D: the shift through the radio's FM settings (FTDX101D: RPT SHIFT(28 MHz) — **to be confirmed** which value the radio stores — questionnaire F5).
- IC-7300, IC-7300MK2, IC-7610: the shift through **SPLIT** — the radio transmits on the other VFO; the program sets its frequency and FM mode and restores them when you leave — **to be confirmed** (questionnaire F6).
- **Other radio (Hamlib)**: the shift through **SPLIT** (receive on VFO-A, transmit on VFO-B) and the CTCSS tone, if the radio and Hamlib support them (e.g. the IC-725 has no tone via CAT). If the radio refuses, the program tells you what to set by hand. Select VFO-A on the radio before switching the module on. When you leave, the program switches SPLIT off and restores VFO-A, but VFO-B stays on the transmit frequency. A new feature, not yet tested on a real radio.

**How it works on the transceiver side:** when you switch the module on, the program remembers the current frequency and settings. **Set radio** writes the channel frequency (VFO-A), the shift and the tone into the transceiver; if the CAT command queue is full, the program shows an error instead of silently dropping the command. When you leave the module the transceiver **returns to the frequency and settings from before the module**. If the frequency does not get set on your transceiver, send the author the `sTRXdr-diag.txt` file (24.3) — the “UI cat FA…” lines show what the program sent.

**Not working? Check:** the repeater does not open — the **CTCSS tone**, direction and spacing must match the repeater; the radio transmits on the receive frequency — click **Set radio** again while receiving; nothing is heard — the 10 m band may be closed (9).

### 17.6 RTTY

MODES → **RTTY** (45.45 Bd, 170 Hz shift, ITA2 code). RTTY uses the same radio settings as PSK31 (DATA-U, modulation from USB, 3000 Hz bandwidth) — the module switches the radio itself and restores it on exit.

1. **Enable module**, click the centre of the signal on the waterfall (two traces, Mark / Space).
2. Received text appears in the window; **Quality** shows the tone energy share. **Squelch** rejects garbage on weak signals (0 = off).
3. **REV** — reversed polarity (Mark ↔ Space) when text is garbled. **USOS** — unshift on space (standard).
4. Transmit: type text or click a **macro** (right click = edit; `{MY}` = my call, `{DX}` = the other station). PTT watchdog and TX time limit apply.
5. **Log it** — saves the QSO with mode RTTY (RST 599).
6. **Tone fading (3.2):** when one of the tones (Mark or Space) briefly weakens or disappears (fading on long paths), the decoder adapts by itself (ATC) — fewer wrong letters.
7. **Self-test** checks the decoder alone, without the radio and without transmitting. **Clear** removes the text. **Radio settings** — what the module changes in the radio.

**Not working? Check:** random letters — click exactly between the two traces, try **REV**, raise **Squelch**; the station uses another speed or shift than 45.45 Bd / 170 Hz — the program will not receive it; it does not transmit — as in FT8 (17.2.3), but without NTP and Auto TX.

### 17.7 Winlink

**Windows and Linux only.** MODES → **WINLINK** — radio e-mail via **Pat** (client) and **ardopcf** (ARDOP modem), downloaded on demand with the **Download** button into `%LOCALAPPDATA%\sTRXdr\winlink` (not part of the installer). These programs never touch the COM port — tuning and PTT go through sTRXdr (watchdog, 30 s TX limit per burst).

1. **Winlink account** is created on the first connection — most reliably once with the free **Winlink Express** (callsign, password, password-recovery e-mail, locator) and one **Telnet** session. Then enter the same password in sTRXdr (**Winlink password**).
2. **Winlink settings:** callsign, locator, RMS gateway, **Gateway frequency (kHz)** — enter the dial frequency (DATA-U), i.e. channel centre minus 1.5 kHz. You can name and store a gateway (**Add / Save gateway**) and later pick it from **Saved gateways**. **ARDOP bandwidth** — the signal width; narrower is more reliable with a weak signal. Finish with **Save**.
3. **Radio sound card** — pick it from the list of sound cards in the computer. The card set in AUDIO as "Output to the radio" is first on the list, marked **★ radio**, and is selected automatically if you have not changed this field. Depending on the radio and Windows it is e.g. **USB Audio CODEC** or **USB Audio Device**. If the card is not on the list, choose **✎ Other…** and type part of its name (Linux: also e.g. `plughw:1,0`; the session log shows the device list printed by ardopcf).
4. **Connect:** *Telnet* (internet, no radio — a good first test) or *ARDOP* (over the air). Write a new message with **Compose**; it waits in the Outbox and goes out at the next connection. Messages: **Outbox**, **Sent**, inbox; **Full Pat ↗** opens the full Pat interface.

Non-ASCII letters in the body are replaced with Latin ones (Winlink uses ISO-8859-1). Another module, disabling the module or closing the program stops Pat and ardopcf.

**Not working? Check:** connect over **Telnet** first — if that works, the account and password are right; ARDOP gets no answer — try another gateway and time of day, check the dial frequency (minus 1.5 kHz), the radio card, transmit permission; card and account errors — 28.17; details are in the **Session log**.

---

### 17.8 FT4 (3.2)

**FT4** is FT8's faster sibling: the same messages (call, locator, report, RR73), but periods last **7.5 s** instead of 15 s, so a QSO is twice as fast. It is used in contests and in good conditions; the signal is wider (about 90 Hz) and needs somewhat stronger reception than FT8.

1. **MODES → FT4 → Enable module**. The program remembers the radio settings, sets the radio up as for FT8 (the same **FT8 conf**: DATA-U, modulation from USB, PROC off, power from the module settings) and **retunes the radio to the FT4 frequency of the current band**: **3.575 · 7.0475 · 10.140 · 14.080 · 18.104 · 21.140 · 24.919 · 28.180 · 50.318 MHz** (on 160 and 60 m the radio stays on its frequency).
2. The FT4 panel looks and works like FT8 (17.2): decode list, small waterfall, **CQ**, **Auto TX**, **Next**, **Back to CQ**, **Stop TX**, TX Hz, even / odd period, macros. The same safeguards: transmit consent, NTP, DATA mode, the transmission and operator-presence watchdogs.
3. The QSO is logged with mode **FT4** (in the ADIF file as MFSK / FT4, as the standard requires).
4. **Disable module** — the radio returns to its settings and frequency from before FT4. Switching FT8 (or another module) on while FT4 is on first switches FT4 off.

FT8 and FT4 share one panel — the tab you select decides which module the **Enable module** button starts.

**Not working? Check:** the same as FT8 (17.2.3). An empty list although there are signals: the radio must be on the FT4 frequency, not the FT8 one.

### 17.8 METEO — weather maps and weather teletype (from version 3.7.5)

On shortwave, weather services send **weather maps turned into sound** (radiofax) and **forecasts by teletype**. The program turns them back into pictures and text. The module **only receives**, it never transmits. You need CAT (6.2) and audio switched on (7).

1. MODES → **METEO** → click a frequency next to a station. The module starts and the radio tunes itself (it sits 1.9 kHz below the listed map frequency and 1.5 kHz below for teletype, which is correct).
2. **Weather maps:** the picture is drawn line by line, 2 lines per second; a whole map usually takes several minutes or more. There are breaks between maps. A map received from the beginning aligns itself and **is saved automatically** as PNG; 📁 opens the maps folder.
3. **⛶** shows the map in the whole window, Esc goes back.
4. Joined in the middle and the map is shifted? Click **Left edge**, then the place on the map where it should begin. Vertical lines lean? Correct them with the **Slant** slider (the setting is remembered).
5. **Save now** also saves a fragment of a map.
6. **Weather teletype:** text appears as it arrives, for example wind and wave forecasts for shipping. **Clear** removes the text.
7. A dimmed frequency = by its schedule the station is not using it now (UTC hours in the tooltip). The **i** button next to “Weather maps” opens the **broadcast times**: what each station sends and when, in UTC and in your time, with the current and the next item marked.
8. **Disable module** — the radio returns to its previous frequency and mode.

Some maps are sent sideways, and sometimes a station sends a blank white map — that is not an error.

**Not working? Check:** nothing is drawn or only noise — the station has a break or does not reach you, choose another frequency (lower in the morning and evening, higher by day); on the small waterfall a map lies between the 1500 and 2300 Hz marks; random letters in the text — the signal is too weak.

## 18. Contests and Cabrillo

1. In the log at the bottom choose a **CONTEST** from the list (27 contests, including CQ WW SSB/CW/RTTY, CQ WPX, ARRL DX, IARU HF, WAE, SP DX Contest, SP DX RTTY, EU HF Championship, Russian DX, RSGB IOTA, ARRL 10 m, CQ 160 m) or "Plain log".
2. The program suggests the exchange (report + serial or zone / province), numbers QSOs itself and checks DUPEs per the contest rules.
3. After the contest: **LOG** tab → **Cabrillo** — enter the category (operator, band, power, e.g. `SINGLE-OP ALL LOW`) and save a **Cabrillo 3.0** file on the Desktop (18.1).

**Not working? Check:** the number does not increase — the QSO must be saved and the contest selected; “DUPE” — you already have this station on this band; the organiser rejects the file — enter your call (⚙ Settings → **Station & QRZ**) and the right category.

### 18.1 The file for the organiser when the log also holds ordinary QSOs

You do not have to delete anything or start a separate log. With every QSO the program stores the contest selected in the **CONTEST** field and recognises it by that later.

1. **Before the first QSO** choose the contest in the **CONTEST** field at the bottom. Without it the QSO is saved as an ordinary one and will not be in the file.
2. **After the contest** check that the same contest is still selected.
3. Open the **LOG** tab, click **Cabrillo** and enter the category.
4. A file `CALL-CONTEST-DATE.cbr` appears on the Desktop. The program does not send it anywhere: you upload it on the organiser's page or e-mail it, as the rules say.
5. Set **CONTEST** back to “Plain log”, so that the next QSOs do not get the contest name.

**The file contains** QSOs of the selected contest from its latest edition: 4 days back from the last QSO in that contest. From version 3.7.5 you can make the file whenever you like; **in older versions make it no later than 4 days after the contest**, as they count from today.
**It does not contain** ordinary QSOs, QSOs downloaded from QRZ, other contests or last year's edition.

Note on the general national contest entry (serial + county): two different contests within 4 days share the same name, so they end up in one file. The **Cabrillo** button sends nothing to QRZ and changes nothing in the log.

### 18.2 Contests and QRZ

These are two separate things: the Cabrillo file goes to the organiser, while QRZ receives ordinary log QSOs, contest ones included.

| Settings → Station & QRZ | What happens to a contest QSO |
|---|---|
| **Send new QSOs to QRZ automatically** off | nothing goes by itself; send with the **Export** button |
| on, **contest QSOs too** ticked (default) | goes by itself about a minute after saving |
| on, **contest QSOs too** unticked | ordinary ones go by themselves, contest ones wait |

The **contest QSOs too** tick is available from version 3.7.5; before that contest QSOs went together with the others. Send the waiting QSOs after the contest with the **Export** button (with an API key it sends everything QRZ does not have yet) or by ticking the box again. Click **Save** after each change. LoTW, eQSL and Club Log have their own ticks (14.1) and send contest QSOs too.

---

## 19. Operation over the internet: server and client

### 19.1 How it is built

**One computer is connected to the radio — the server.** Only it talks to the radio (CAT, audio, spectrum). Other devices connect to it as **clients** and see what the server sees:

| Role | What it is | What it does |
|---|---|---|
| **Server (at the radio)** | the computer with the USB cable to the radio, the program in the *“at the radio (server)”* mode (the default) | controls the radio, sends audio, shares the window with clients after consent and PIN |
| **Client — second computer** | a second computer with sTRXdr in the *“remote (client)”* mode **or** an ordinary Chrome browser | the full program window (same functions), with no radio connection of its own |
| **Client — phone / tablet** | Chrome (Android) / Safari (iPhone), the simplified app `…/m/` | frequency, spectrum, S-meter, PTT, DX, log |

The connection goes through **Tailscale** (a private network, no router port opening) or at home over Wi-Fi (LAN). **Audio goes through the server computer — the program window on the server must be open.**

**Program ports** (in the code): **8712** — the program window on the server (this computer only; `tailscale serve` goes through this port), **8713** — access from the local network / the Tailscale address (enabled only after ticking “Allow access”, “Also on the local network” and setting a PIN). Note: if someone mentions “port 8711” — this version has no such port; **8712 and 8713** apply. If port 8712 is busy the program uses another free port and says so in the console — then `tailscale serve` must point to that other port.

### 19.2 Server — the computer at the radio

1. Install sTRXdr, connect the radio, set up CAT and audio (chapters 3–7). Check that everything works locally.
2. ⚙ Settings → **Phone / Internet**:
   - tick **Allow access from phone / Internet**;
   - set a **PIN** (4–64 characters) → *Set PIN*;
   - *(optional)* **Allow transmitting from the phone** — a **separate consent**; it also needs transmitting from the program enabled (chapter 16.2). Without it a remote client **cannot transmit**;
   - *(optional)* **Economy audio for the phone** — lower bandwidth use;
   - *(optional)* **Also on the local network (Wi-Fi)** and the port (default 8713) — access at home by the computer's IP address;
   - **Apply**. **Log out all phones** invalidates every session.
3. Leave the **This computer: at the radio (server)** field (section “Security and network”) unchanged.
4. **Phone session lifetime (days)** — default 30. After that the client enters the PIN again.

![Settings — Phone / Internet (server)](zrzuty/en-ust-rem.png)

Every connection from outside this computer requires the **PIN** (a session cookie). Connections through an intermediary (e.g. `tailscale serve`) are recognised by the program as remote, so they also ask for the PIN.

### 19.3 Tailscale — step by step

1. **Account:** go to https://login.tailscale.com and create a free account (sign in with Google, Microsoft, Apple or GitHub). The free plan is enough.
2. **Computer at the radio:** download Tailscale from https://tailscale.com/download (Windows), install it and sign in (tray icon near the clock → *Log in*).
3. **Phone / second computer:** install Tailscale (Google Play / App Store / Windows) and sign in with **the same account**. In the device list (https://login.tailscale.com/admin/machines) you see both with **100.x.y.z** addresses and names.
4. **HTTPS (needed for the phone microphone):** in https://login.tailscale.com/admin/dns turn on **MagicDNS** and **HTTPS Certificates**.
5. **On the computer at the radio** open Command Prompt (cmd) and type:

   `tailscale serve --bg 8712`

   Tailscale prints an address, e.g. `https://my-pc.tail1234.ts.net/`. Check: `tailscale serve status`. Turn off: `tailscale serve reset`. You can copy the Tailscale address and the program folder path with the **Copy** buttons in ⚙ Settings → Phone / Internet — paste them on the phone or in Explorer instead of retyping.
6. **Addresses to use:**
   - **phone:** `https://my-pc.tail1234.ts.net/` (opens the phone app `/m/`; **only this address gives the phone microphone**, because it needs HTTPS);
   - **second computer in a browser:** `https://my-pc.tail1234.ts.net/?full=1` (the full window);
   - **the Tailscale IP address** of the computer at the radio (`tailscale ip -4` or the admin panel) with the LAN port: `http://100.x.y.z:8713/m/` — works without `tailscale serve`, but **without the phone microphone** (no HTTPS); this is also the address for the client mode (19.5).
7. **Security:** use `tailscale serve`, **not** `tailscale funnel` (funnel exposes the service publicly to the whole internet). Access is always protected by the PIN, and transmitting needs a separate consent. A short session lifetime and a strong PIN are recommended.

### 19.4 Phone

![Phone — portrait](zrzuty/en-tel-pion.png)

1. Open the Tailscale address (`…ts.net/` — redirects to `/m/`) → PIN.
2. Android (Chrome): ⋮ → **Add to Home screen**. iPhone (Safari): Share → **Add to Home Screen**.
3. Screen: frequency (**tap it to type a new one** — `14.250` is MHz, `14250` is kHz — then **OK**), S-meter, spectrum and waterfall (drag or tap = tune; tapping a spot = tune + mode), tuning knob, step, modes, bands, tabs DX / AUDIO / METERS / LOG / LEVEL, **PTT** (hold). The spectrum takes the upper and the waterfall the lower half of the display.
   - **LEVEL** tab: two large full-width sliders — **spectrum level** (moves the picture up and down) and **range** (contrast: the smaller it is, the clearer weak signals become). The spectrum and waterfall stay visible above the sliders, so you see the change at once. The settings are remembered.
4. **Menu ☰**: interface language (9 languages), light/dark, the supporters list, spectrum smoothing, “default spectrum”, keep the screen on, microphone consent, log out.
5. **PTT** works from the first press: on the first touch the phone asks for the microphone — allow it. **Transmitting from the phone needs the consents from 19.2.** When you release the button (or lose the link) transmitting ends by itself (watchdog, 16.4). During your own transmission the phone's receive audio is muted (without delaying PTT) and comes back about 0.1 s after you release the button.
6. **Weak link** (LTE): AUDIO → tick **economy audio**. The spectrum lowers its frame rate by itself on a slow link.
7. **SPAN under the spectrum:** a bar `− [10k 20k 50k 100k 200k … 1M] +` — SPAN buttons as on the PC (shown by the same rules as on the PC, e.g. "slice" on the FT-710). **−** narrows, **+** widens by one step; below the narrowest SPAN (or with SDR spectrum) **−** / **+** change the program zoom ×2 / ×4 / ×8 (×N shown next to kHz).

Instead of the browser you can use the **Android app** (chapter 30).

![Phone — landscape](zrzuty/en-tel-poziom.png)
![Phone — menu](zrzuty/en-tel-menu.png)

### 19.5 Client — second computer

There are two ways; both show the **full server window** (spectrum, controls, log, modules):

**A. With a browser only** (no installation): on a second computer with Tailscale open in Chrome `https://my-pc.tail1234.ts.net/?full=1` and enter the PIN. Audio and microphone work through the browser (HTTPS).

**B. With sTRXdr in the client mode** (a convenient shortcut, its own icon):
1. Install sTRXdr on the second computer (the installer, chapter 3). The radio choice on this computer does not matter — a client does not connect to the radio.
2. Start the program → ⚙ Settings → **Phone / Internet** → the section **Security and network**.
3. **This computer:** choose **remote (client)**.
4. **Server address:** enter the address of the computer at the radio, starting with `http://` or `https://`, e.g. `http://100.101.102.103:8713` (the Tailscale IP address and the LAN port from 19.2) **or** `https://my-pc.tail1234.ts.net` (the address from `tailscale serve`).
5. **Apply** and **restart the program** (the mode change takes effect only after a restart).
6. After the start the client **does not connect to the radio** (CAT auto-connect is off) and opens the full server window in the browser (`address/?full=1`). Enter the PIN. Transmitting follows the server settings (a separate consent for remote clients).
7. **Going back to work at the radio:** in the same place choose *at the radio (server)*, Apply and restart the program.

![Settings — client mode](zrzuty/en-ust-rem-klient.png)

**Trusted proxies (X-Forwarded-For)** — for advanced users only (your own reverse proxy); off by default, do not enable without need. **No internet connections** — turns off the cluster, PSKR, the DX globe, QRZ, HamQTH, the weather, translation, updates and NTP (FT8 stops transmitting without NTP).

### 19.6 Common remote-operation problems

| Symptom | What to do |
|---|---|
| Phone: “Microphone needs HTTPS” | Use the `https://…ts.net/` address from `tailscale serve` (not the IP address with port 8713). |
| Phone: no audio / choppy | The program window on the server must be open; turn on “economy audio”. |
| No page | Is Tailscale running on both devices (the same account)? `tailscale serve status` on the server. “Allow access” ticked and a PIN set? |
| Keeps asking for the PIN | The session expired or “Log out all phones” was used — enter the PIN again. |
| The client still shows the phone version | Add `?full=1` to the address in the browser. |
| The client cannot transmit | No consent for transmitting from the phone / remotely, or transmitting from the program is off on the server (Settings → Transmit). |
| The client has no radio | The client mode does not connect to the radio — that is normal; the view comes from the server. |

---

## 20. Settings — all tabs

Fields you have typed but not yet saved stay in place until you click **Save** or close the Settings window (3.6).

| Tab | What it contains |
|---|---|
| **Radio** | Radio choice and **Save and apply** (4.3), the Hamlib profile with model, port and PTT (4.6), **radio profiles** (4.3), CI-V address (Icom), spectrum source and its settings (12), the folder with the FTDI libraries (FT-710: 3.3). |
| **CAT** | Port and **↻**, speed, stop bits, RTS, connect automatically on start, **Connect CAT / Disconnect** (6.2), **Set radio clock** (20.3); below: **CAT server** for JTDX and other programs (6.3) and **Rotator** (6.4). |
| **Audio** | Receive input (the radio card), output (your speakers), **Output to the radio** (the same field as in the Transmit tab), start receive on launch, mute while transmitting (7). |
| **Transmit** | Permission to transmit, time limit (10–900 s), SWR protection and its limit, computer microphone, output to the radio, microphone test, TX audio band (16.2). |
| **PTT & shortcuts** | the PTT key (keyboard, mouse, pedal), the shortcut table, PTT while typing in fields (16.2, 22). |
| **Cluster** | Spot sources: Telnet (a node from the list or **add a node (host:port)**), DX Summit, HamQTH, Spothole; how many minutes of spots to show; save and connect (13.1). A spot is sent only by the **Spot** button next to the log, after you confirm (14). |
| **Phone / Internet** | access, PIN, transmitting from the phone, economy audio, local network + port, logout; **This computer: server / client**, server address, trusted proxies, session lifetime, “no internet connections”, the list of servers the program connects to. |
| **Appearance** | Colours, brightness, font colour, VFO size, waterfall background, window scale, tooltips, spectrum options, time format, **Save CPU**, **Hide spectrum and waterfall**, **Reset appearance** — every option is described in 12.5. |
| **Station & QRZ** | callsign, locator, name; QRZ.com XML (login, password, Test), HamQTH, QRZ Logbook API key, sending new QSOs to QRZ, sending the log to LoTW, eQSL and Club Log (14.1), the number of calls in your own locator base (14.2), weather for the CW assistant (typed by hand or “automatically from my locator” from Open-Meteo.com: every hour, without your call sign; with no fresh weather the assistant leaves it out). |
| **CW / FT8 / PSK31 / SSTV conf** | What the modules change in the radio (mode, filter, power…), the **CW port** (FTDX101D and FTDX10: 17.1.3), **FT8 operator watchdog (min)** (17.2.4). **Defaults** restores the program values. |
| **Radio backups** | Dated backups of the radio settings: **Back up now**, **Restore**; below, a backup of the program settings in one file (21). |
| **Diagnostics** | scope state, version, frame dump, “Copy diagnostics”, **Open log (txt)** (the only program log, `sTRXdr-diag.txt`), **Zip logs to send** (ZIP, chapter 24.3). |
| **Useful tools** (3.6) | four free SQ9TN web pages, each with a short description and an **Open** button: Road to QSO (learning Morse code), Super Cluster (DX spots), Feeder Trace (antenna line losses), Antenna line of sight (terrain profile). |
| **Contact / report a bug** | The author’s address sq9tn.cq@gmail.com, **Copy diagnostics** and **Write** (24.2). |
| **Troubleshooting** | The most common problems; full description in chapter 28. |
| **Buy me a coffee** | A thank-you to the author (the page opens in the browser). |
| **Version** | Version number, **Check for updates**, **Check for a version with fixes**, check at startup, start with the system, anonymous statistics (section 3.2, 20.1), the **Project supporters** list and testers (20.2). |

![Settings — Station & QRZ](zrzuty/en-ust-st.png)

All changes are saved **permanently** (the `sTRXdr.json` file in `%APPDATA%\sTRXdr`).

**Not working? Check:** a setting is not remembered — click **Save** or **Apply** in that tab; the Settings window does not fit — lower **Interface scale** (12.5) or drag the window by its top bar; a field is missing — it appears only for a radio that has the function.

### 20.1 Language, update, version with fixes, SWR sweep

- **Interface language** — list in the window header: Polski, English, Deutsch, العربية (right-to-left layout), русский, italiano, français, español, português. The phone has the same choice in the ☰ menu.
- **Font colour** — ⚙ Settings → **Appearance** → *Font colour*: a colour palette (white, cream, amber, green, blue, pink, violet, grey; first field = default). In the light theme the colour is darkened automatically for readability. **Reset appearance** restores the default.
- **Update** — **Version** tab → **Check for updates**: the program checks strxdr.netlify.app; when a newer version exists it downloads the installer, starts it and closes itself. Not available while transmitting, and only on the computer running the program (not from the phone).
- **Version with fixes** (from version 3.7) — **Version** tab → **Check for a version with fixes**: the latest fixes before they reach the public version. The program does not offer it by itself; after the click it shows the number and changes and asks for your consent. The **Public version** button opens the program website with the regular version; you can install it at any time (your settings stay). On the phone and watch the APK is installed by hand.
- **SWR sweep** — transmitter panel, *SWR sweep* box: **hold** the button until the plot reaches the band edge (FM carrier 5 W, one transmission, 41 points, about 7–10 s, hard 30 s limit). Releasing the button aborts; mode, frequency and power are restored. **Save PNG** saves the plot.
- **Troubleshooting** — a tab with the most common troubles (expandable items); full description in chapter 28.

---

### 20.2 Volume, supporters, log

- **Volume boost** — the AUDIO panel, a slider under the volume (13.2). Stored in the panel settings; default 0 dB.
- **Project supporters** — ⚙ Settings → **Version**: a scrollable list of the callsigns of people who bought the author a coffee (callsign or name, as each person prefers). Under the list there is the line “Want to be on this list? Click” with a cup icon — it opens the coffee page (buymeacoffee.com – card; in the Polish interface buycoffee.to with BLIK). The same list is in the ☰ menu of the phone app.

![Settings — Version](zrzuty/en-ust-ver.png)

- **Diagnostic log** — ⚙ Settings → **Diagnostics**: a single file `sTRXdr-diag.txt` (24.3).
- **Troubleshooting** — new entries: Yaesu power reset (28.20) and Linux permissions (29.4).

---

### 20.3 Radio clock, check at startup, watchdog, sweep

- **Set radio clock** — ⚙ Settings → **CAT**, a button shown only for radios that have the DT command in their official CAT manual (FT-710, FTDX101D, FTDX10). A click sets the radio to the **computer's UTC date and time** (commands `DT0` and `DT1`). It works only with CAT connected and while the radio is not transmitting; a message shows the result. The program does **not** set the clock by itself. Keep the computer clock synchronised (NTP).
- **Check at startup** — ⚙ Settings → **Version** (chapter 3.2).
- **FT8 operator watchdog (min)** — ⚙ Settings → **CW / FT8 / PSK31 / SSTV conf** (17.2.4).
- **S-meter sweep** — buttons above the spectrum, the settings window, on the phone the SWEEP tab (12.3).

### 20.4 Thunderstorm warning (from version 3.7.2)

When the forecast says a thunderstorm is possible in your area within 2 hours, “⚡ Possible thunderstorm nearby around 16:30” appears at the top of the window (and on the phone page). The time is local, from the computer clock. The box stays until you close it with **✕**. One storm means one notification.

1. Enter your locator: ⚙ Settings → **Station & QRZ** → **Locator**.
2. The **warn me when a thunderstorm is coming** box is there too. It is on from the start; untick it to turn the warning off.
3. Click **Save**.

**Important:** this is only a forecast, not lightning detection. A storm may come without a warning, and a forecast one may not come. The program does not protect your equipment: when you hear thunder or leave home, disconnect the antenna yourself.

The forecast comes from Open-Meteo.com, asked every 15 minutes. It receives the position from your locator rounded to about 10 km and four points around it, without your call sign.

**Not working? Check:** the locator is entered and saved; the box is ticked; **No internet connections** is off (19.5); the program is running — it does not warn when closed. In the Android app the warning is visible only while the program screen is open, and it is not on the watch or in Android Auto.

---

## 21. Radio settings backups and restore

- On every connection to the radio (every start) the program saves a **dated backup of the radio settings** (the menu items the program can change). **The first backup** = the radio state before the program was first used.
- ⚙ Settings → **Radio backups**: backup list, **Back up now**, **Restore** (with confirmation) — the radio returns to the state of the selected backup.
- The CW, FT8, PSK31, SSTV and FM 10 m modules always restore the phone settings when switched off. If the program is interrupted (e.g. power cut), it restores them on the next connection.

![Radio backups](zrzuty/en-ust-bk.png)

**Program settings backup (3.6)** — at the bottom of the same tab:

- **Save to Desktop** creates one file `sTRXdr-ustawienia-….json`: radio, profiles, appearance, audio, memories and station data. Useful for a new computer or before bigger changes.
- **Load from file** accepts such a backup; the new settings work **after you close and restart the program**. The previous ones stay in `sTRXdr-przed-wczytaniem.json` in the data folder (chapter 27).
- The backup does **not** contain passwords, the QRZ key, the PIN code or the transmit permission — these stay as they are on the given computer. Copy the QSO log separately (ADIF export).

**Not working? Check:** the backup list is empty — connect CAT and wait a moment, the backup is made in the background; **Restore** changes nothing — the radio must be receiving; loaded settings do not work — close the program and start it again. There are no radio-settings backups in the Hamlib profile.

---

## 22. Keyboard shortcuts

| Key | Action |
|---|---|
| **Space** (or assigned) | PTT — hold |
| F1–F4 | voice keyer |
| Esc | stop keyer / clear log |
| ← → | tune by one step (Shift ×10) |
| ↑ ↓ | change step (with a VFO digit selected: change that digit) |
| mouse wheel | tune (spectrum, waterfall, VFO) |
| Ctrl/Alt + click on spectrum | Split: VFO-B to that frequency |
| L | log call field; Enter = save |
| M | mute |
| N / A / B | AI NR / ANF / NB |
| R | record receive |
| P | Peak Hold |
| ? | help |

Shortcuts do not work while the cursor is in a text field — click an empty place in the window. The PTT key can be changed, and PTT while typing turned on, in ⚙ Settings → **PTT & shortcuts**.

**Your own shortcuts (from version 3.7.2).** ⚙ Settings → **PTT & shortcuts** has a table **Shortcuts you can change**: bands, modes, SPLIT, A⇄B, NB, DNR, AMP, ATT, AGC, WIDTH, radio volume, spectrum, modules, tabs, and the digital TX level, AUTO and **max ALC**.

1. Click the field next to a function. It shows “Press a key…”.
2. Press a key, alone or with **Shift** or **Alt**. **Esc** = cancel.
3. Done, the shortcut works at once. **✕** removes the key, **Restore defaults** returns to the table above.

If the key is taken, the program says by which function. Arrows, Esc, Enter, Space, F1–F4, **?** and Ctrl combinations cannot be assigned. Transmitting cannot be assigned here: only the PTT key and F1–F4 start it. A module shortcut opens its tab and turns the module on; pressing it again turns it off.

*Not working?* Check that the sTRXdr window is in front and the cursor is not in a field. “Not available now” means the radio is not connected or does not have this function; the TX level changes only while a module is on.

---

## 23. Limitations of each radio

The program hides in the interface the functions that a radio lacks or that cannot be controlled safely from the documentation.

| Area | FT-710 | FTDX101D | IC-7300 |
|---|---|---|---|
| Connection | CAT, 38400, 2 stop bits, Enhanced COM | CAT, 38400, 1 stop bit, Enhanced COM | CI-V, 115200, 1 stop bit, address 94h |
| Built-in spectrum | yes (FT4222, D2XX) | **no** (no spectrum over USB; board on the ACC socket: 12.8) | yes (CI-V, command 27), SPAN and CENTER / FIX from the program |
| External SDR | yes (a separate antenna or a splitter with TX protection) | yes — **IF OUT 9.005 / 8.900 MHz** or **RX OUT** | yes, but the radio **has no IF output or RX OUT** — an SDR needs a separate antenna or a splitter with protection against transmitting |
| S-meter sweep | yes | yes | yes |
| Modulation source from the computer (SSB) | MOD SOURCE = AUTO | SSB MOD SOURCE = REAR + REAR SELECT = USB (the radio microphone is disabled; to be confirmed) | DATA OFF MOD (to be confirmed) |
| Filters / receiver | SHIFT, WIDTH, CONTOUR, APF, NAR, DNF, NB, DNR | SHIFT, WIDTH, CONTOUR, APF, NAR, DNF, NB, DNR, AGC with OFF/AUTO | **no** SHIFT / Twin PBT, CONTOUR, APF, NAR; has DNF (auto notch), NB, NR; AGC only FAST/MID/SLOW |
| ATT / preamp | per radio | ATT 6/12/18 dB, IPO / AMP1 / AMP2 | ATT 20 dB, P.AMP1 / P.AMP2 |
| FINE / FAST (step) | yes | FINE yes, FAST no | no |
| PROC | PROC + P-EQ | PROC, AMC, EQ, TX BPF | PROC = COMP (level 0–10) |
| Power | 5–100 W | 5–100 W | 2–100 W |
| CW text from the keyboard | up to 50 characters per command, STOP exists | up to 50 characters; **no STOP command** (the program interrupts by briefly switching BK-IN OFF — to be confirmed) | up to 30 characters per command, STOP exists |
| Two receivers | – | MAIN / SUB (VFO-A = MAIN, VFO-B = SUB), VC-Tune (experimental) | – |
| 11 m (27 MHz) range | per radio | per radio | the radio may not transmit outside the amateur bands — a radio limitation |
| VDD / IDD meters | yes | yes | yes |

**FTDX10, FTDX3000, IC-7300MK2, IC-7610 and Hamlib (summary):**

| Area | FTDX10 | FTDX3000 | IC-7300MK2 | IC-7610 | Hamlib |
|---|---|---|---|---|---|
| Connection | CAT, 38400, 1 stop bit, Enhanced COM | CAT, 38400, 1 stop bit | CI-V, address B6h | CI-V, 115200, address 98h | rigctld (own or host:port) |
| Spectrum | **none over USB** — board on the ACC socket (12.8) / external SDR (e.g. hardware IF output) / sweep | external SDR (IF / RX OUT) / sweep | from the radio (CI-V 27) | from the radio (CI-V 27) | none — SDR / sweep |
| Notes | CW from the keyboard through the second USB port (17.1.3) | no WIDTH, SHIFT, NAR, DNF, SPLIT or CW text from the program | ATT 20 dB | ATT 6/12/18 dB; MAIN / SUB | basics always; other buttons depend on the radio (4.6) |

**Yaesu FT-891:** CAT 38400, 1 stop bit; spectrum only from an SDR or sweep; no WIDTH, SHIFT or CW text from the program; ATT only OFF / ON; digital modes need a separate audio interface (4.6).

Common limitations:
- The program sends only commands from the official manuals (a whitelist) — what is not in the command table is not available.
- For the FTDX101D and IC-7300 some values (S-meter scale, PO / SWR / ALC / COMP meters, behaviour on a mode change) need **confirmation on the radio** — see the questionnaires (chapter 26).
- Two CAT programs on the same radio at once — no (chapter 4.4).

---

## 24. Symptom table and reporting problems

An extended step-by-step description of typical troubles (symptom → cause → fix) is in chapter 28 at the end of the manual.

### 24.1 Symptom table

| Symptom | What to do |
|---|---|
| CAT does not connect | Did you switch the radio on **before** the program? Port *Enhanced* (Yaesu) / CP210x (IC-7300); speed and stop bits from chapter 6.2; in the radio CAT RATE / CI-V USB Baud Rate matching the program; no other program (WSJT-X, HRD, wfview…) holds the port; the CP210x driver without a yellow exclamation mark. |
| IC-7300: CAT connects but no spectrum | CI-V USB Port = **Unlink from [REMOTE]**, CI-V USB Baud Rate = 115200 (chapter 5.3). The program warns with “Link”. |
| FT-710: no spectrum, “cannot see FT4222” | SCU-LAN10 = ON, restart the radio, replug USB, close wfview / 710 Console. Missing ftd2xx.dll / LibFT4222-64.dll: download the LibFT4222-v1.4.8 zip, unpack it, copy `LibFT4222-64.dll` from `imports\LibFT4222\dll\amd64` into `C:\Program Files\sTRXdr` (chapter 3.3). |
| FTDX101D: no spectrum | Expected — the FTDX101D has no spectrum over USB. Use a board on the ACC socket (chapter 12.8), an SDR (chapter 12.3) or the sweep. |
| SDR: “connection refused” | The program starts the server itself and retries every 10 s. Close other SDR programs, replug the receiver and click **Restart server** (12.3, 28.13). |
| SDR: spectrum offset / mirrored | Change **Correction (Hz)** or tick **inverted spectrum**; check that the RF/IF mode matches the cable (RX OUT = RF, IF OUT = IF 9.005 / 8.900 MHz). |
| SDR: overload | Reduce the gain, add an attenuator. |
| No audio | Settings → Audio: input USB Audio CODEC; AUDIO → Start; the USB output level in the radio; not muted (M). |
| Audio heard twice | Close the program with “Quit” and start it again. If you use Edge, install Chrome. |
| PTT does not transmit | The TX panel shows the reason (transmit off, no CAT, no output to the radio). The window must be active. |
| Transmits without modulation | The modulation source in the radio (chapter 5), output to the radio = Speakers (USB Audio CODEC), the modulation level from USB. FTDX101D: SSB MOD SOURCE = REAR + REAR SELECT = USB. |
| FT8 / PSK31 / SSTV does not transmit | Under the decode list / panel there is a reason (NTP, DATA mode, modulation source ≠ USB, SWR, transmit off, Auto TX off). |
| After a module is switched off the radio does not return to its previous settings | ⚙ Settings → Radio backups → Restore (chapter 21) and report (ZIP, 24.3). |
| 11 m: “The radio does not transmit on this frequency” | A radio limitation (outside the amateur bands), not the program's. |
| Spectrum axis offset | A screenshot from ⚙ → Diagnostics (axis) in CENTER and FIX, and send it. |
| S-meter differs from the radio | The scale is approximate — write what you see (radio S-meter vs program). |
| Windows Defender deletes `sTRXdr.exe` | A false positive — chapter 25. |
| A Yaesu transceiver does not respond after the computer has run a long time | Power-reset the transceiver — chapter 28.20. |
| Linux: no access to the CAT port or the scope | The dialout group, the udev rule — chapter 29.4. |
| Linux: the radio transmits but without modulation; RX audio and modulation go to the computer speakers | The program opened in Firefox. Install Chrome or Chromium and start the program again — chapter 29.1. |
| macOS: “cannot verify the developer” on first launch | First launch — chapter 31.3. |
| macOS: no CAT port | Port `/dev/cu.SLAB_USBtoUART`, CP210x driver — chapter 31.5. |
| macOS: no microphone / sound | macOS microphone permission for the browser — chapter 31.5. |
| macOS: no FT-710 scope | FTDI libraries (.dylib) — chapter 31.5. |
| The Android app does not connect | Chapter 30.6. |
| A green call on the spectrum but no notification | Normal: the colour lasts as long as the spot, the notification comes once — 12.4 and 13.8. |
| PSKR shows nothing | 13.7 — up to version 3.6.1 the **Enable** button did not work. |
| JTDX / WSJT-X does not connect to sTRXdr | 6.3. |
| The spectrum is gone and tabs are in its place | Turn off **Hide spectrum and waterfall** — 12.5. |
| Strange characters instead of accented letters in the log or on the QSL card (e.g. “ChynÃ” instead of “Chynów”) | From version 3.7.5 the program repairs this by itself at startup and completes cut names from QRZ (API key needed, 14). Without a key, load your QRZ log again with Import. A copy of the log from before the repair stays in the backup folder. |
| A different number of entities than QRZ or Club Log | Load the log again (Import or **Get from QRZ**) — 13.8. |
| The log is not sent to LoTW, eQSL or Club Log | 14.1, the table of messages. |
| Something else | Report it (24.2). |

### 24.2 Reporting problems

⚙ Settings → **Contact / report a bug** → **Copy diagnostics** → **Write** (opens the mail program with a prepared message; paste the diagnostics) to **sq9tn.cq@gmail.com**. Describe step by step what you clicked and what happened.

### 24.3 Logs to send

The program writes **one diagnostic log: `sTRXdr-diag.txt`**. It is the only file you need to send to the author. It contains the program start (version, transceiver, port, data folder), CAT frames (during the first 2 minutes after connecting and all errors and frequency changes), client connections, the audio state, settings changes (without the PIN, passwords and keys), every 5 minutes the program state (uptime, memory, number of threads) and module errors.

**When the program hangs** it writes a `=== ZAWIESZENIE ===` (hang) block by itself: what stopped responding (CAT reading, the spectrum, an HTTP request or the program window) and a dump of all thread stacks. The trace of a program crash is appended to the same file at the next start.

**Where the file is:** Windows — `%APPDATA%\sTRXdr\sTRXdr-diag.txt`; Linux — `~/.config/sTRXdr/sTRXdr-diag.txt`; macOS — `~/Library/Application Support/sTRXdr/sTRXdr-diag.txt`. The file is about 2 MB; the older part is in `sTRXdr-diag-1.txt` — if it exists, attach both files.

**How to send it:** ⚙ Settings → **Diagnostics**. **Open log (txt)** opens the file, **Copy folder** copies the folder path, **Zip logs to send** gathers the log into one file **`sTRXdr-logi-YYYYMMDD-HHMMSS.zip`** in the `logi` folder, opens that folder with the file selected (on Linux just the folder) and a new e-mail to the author. Drag the file into the message, describe the problem and click *Send* (the program itself sends nothing). If no message opens, the window shows the address with a **Copy address** button. **Open log folder** opens the folder only. **Passwords and keys are masked in the log** (`***`). Attach the file to your mail and write what you clicked and at what time the problem occurred.

---

## 25. When Windows Defender blocks sTRXdr

sTRXdr is an open-source program (GPL-3.0) without a paid code-signing certificate. Windows Defender sometimes treats an unsigned Go `.exe` as a threat and **deletes `sTRXdr.exe` and the desktop shortcut**. This is a **false positive**, not a virus in the program.

**To run the program again:**

1. Open **Windows Security** → **Virus & threat protection** → **Protection history**.
2. Find the entry for `sTRXdr.exe` (or the shortcut) and choose **Allow** (restore the file).
3. You can also add an exclusion: on the same page, **Manage settings** → **Exclusions** → **Add an exclusion** → the folder `C:\Program Files\sTRXdr`.

**Report the false positive to Microsoft** (this also helps other users):

1. Go to [https://www.microsoft.com/en-us/wdsi/filesubmission](https://www.microsoft.com/en-us/wdsi/filesubmission).
2. Sign in with a Microsoft account.
3. Choose that the file was **incorrectly detected** (false positive).
4. Submit the `sTRXdr.exe` file from this version (from `C:\Program Files\sTRXdr`). In the description, write that it is a console for the Yaesu FT-710, FTDX101D and Icom IC-7300 by SQ9TN, and that Defender removes it as a virus even though this is a false positive.

---

## 26. Tester questionnaires

For FTDX101D and IC-7300 testers **four question files** were prepared (one per radio and one per language) — available from the author:

- `sTRXdr-pytania-FTDX101D.txt` / `sTRXdr-questions-FTDX101D.txt` (PL / ENG),
- `sTRXdr-pytania-IC-7300.txt` / `sTRXdr-questions-IC-7300.txt` (PL / ENG).

Open the file in **Notepad**, type the answers after the arrow `->` (if you do not know something — “don't know”), save and send back to SQ9TN (mail / messenger). Attach the **log ZIP** (24.3) to your answers. The questionnaire has sections: A — radio and computer, B — radio menu settings, C — connection, D — functions (OK / BAD / MISSING), E — modules, F — things **to check on the radio** (these are the “to be confirmed” items of this manual), Z — finally. Test transmitting at low power (5–10 W) and on a dummy load.

---

## 27. Program files, licences

- Program: `C:\Program Files\sTRXdr` (`sTRXdr.exe`, `odinstaluj.exe`, the `licencje` folder, possibly `ftd2xx.dll` and `LibFT4222-64.dll` for the FT-710 spectrum).
- Data: `%APPDATA%\sTRXdr` — `sTRXdr.json` (settings), `sTRXdr-log.json` (QSO log), `nagrania\` (recordings), `sstv\` (SSTV gallery), `kopie-ustawien-radia\` (radio backups), `backup\` (settings copies from updates), `logi\` (ZIP files to send), `sTRXdr-diag.txt` (the only program log, 24.3).
- Chrome window profile: `%LOCALAPPDATA%\sTRXdr` (the **Copy** button shows the path); speech translator: `%LOCALAPPDATA%\sTRXdr\whisper` (model + whisper.cpp, MIT licence; downloaded on request).
- ADIF export from the log: a file on the Desktop (the name starts with `sTRXdr-log-…`) and `sTRXdr-log-kopia-….adi` copies.
- sTRXdr: GPL-3.0. Components: RNNoise (BSD), ft8_lib (MIT), gorilla/websocket, go-serial, Go (BSD), cty.dat (AD1C); list of past expeditions: CQRLOG (OK1RR, OK2CQR; GPL-2.0-or-later); Earth map in the DX globe: NASA Blue Marble and Black Marble, Natural Earth borders (public domain); aurora and solar data: NOAA SWPC. FTDI libraries (D2XX, LibFT4222): the FTDI licence, downloaded separately. Details: the `licencje` folder.
- Linux: the program is a single file `sTRXdr-<version>-x86_64.AppImage` (in any folder); data in `~/.config/sTRXdr`, downloaded tools in `~/.local/share/sTRXdr` (29.3). macOS: the `sTRXdr.app` application in the Applications folder; data in `~/Library/Application Support/sTRXdr` (31.4). The Android app keeps only the connection profiles (address and PIN) on the phone.
- Source code (GPL-3.0): https://github.com/TomNiedzielsky/sTRXdr
- Author: SQ9TN, sq9tn.cq@gmail.com.

---

## 28. Troubleshooting

The most common troubles are also in the program: ⚙ Settings → **Troubleshooting**.

Every problem is described the same way: **Symptom** (what you see) → **Cause** (why) → **How to fix** (step by step). Start with the short check in 28.1 — it solves most troubles. A short symptom table (SDR, FT-710 spectrum, S-meter…) and reporting problems are in chapter 24.

### 28.1 Five quick checks

1. **Order:** switch the **radio** on first, then start the program (4.1).
2. **COM port:** ⚙ Settings → CAT → the right port (Yaesu: *Enhanced*), no other program holds it (28.4).
3. **Audio:** input and **Output to the radio** = *USB Audio CODEC* (28.2, 28.6).
4. **Radio:** DATA mode, DATA modulation source = USB (chapter 5).
5. **Windows clock** synchronised with the internet (28.7) and consent to transmit in the settings (16.2).

### 28.2 The radio transmits (TX lit) but the output power is 0 W in FT8 / PSK31

This is the **most common mistake** of beginners.

**Symptom:** in FT8 or PSK31 the program and the radio show transmitting (TX lit), but the PO power meter shows 0 W and ALC is zero. Nobody hears you.
{: .sym }

**Cause:** **no audio reaches the radio**. Most often:
{: .cause }

- **Wrong “Output to the radio”** — it points to a monitor (e.g. “Intel display audio”), the computer speakers or headphones instead of **Speakers (USB Audio CODEC)**. The mistake is treacherous: the choice is stored permanently.
- The radio **does not have the DATA modulation source = USB** (FT-710: *MODE PSK/DATA → MOD SOURCE*; FTDX101D: *DATA MOD SOURCE = REAR*, *REAR SELECT = USB*; IC-7300: *DATA MOD = USB*).
- **Windows mixer muted** or the “USB Audio CODEC” device volume at zero; the program’s **TX gain** at zero.

**How to fix:**
{: .fix }

1. ⚙ Settings → **Audio** (or **Transmit**) → **Output to the radio** → choose **Speakers (USB Audio CODEC)**. The name may differ (e.g. “USB Audio Device”) — choose the card with the same name as the radio input. The program warns you if you choose another one and does not let FT8 / PSK31 transmit to the wrong card.
2. Windows → **Settings → System → Sound → Volume mixer**: check that Chrome (the sTRXdr window) is not muted and that the “Speakers (USB Audio CODEC)” device slider (*Properties*) is not at 0 (50–100% recommended).
3. In the radio check the DATA modulation source (chapter 5). With the module on, the program sets it itself — if a reason is shown under the decode list, remove it.
4. In the TX panel check **Gain** (not 0). Test on a dummy load: transmit in FT8 / PSK31 and watch **PO** and **ALC** — ALC should flicker slightly.

### 28.3 Empty sound card lists in sTRXdr

**Symptom:** the audio input and output lists are empty or contain only “(auto)” / “(none)”; no “USB Audio CODEC”.
{: .sym }

**Cause:** Chrome has no microphone permission — **Windows blocks access for desktop apps** (Chrome is a desktop app) or the program’s isolated profile **remembered a denial**. Without permission the browser does not show audio device names.
{: .cause }

**How to fix:**
{: .fix }

1. Windows → **Settings → Privacy & security → Microphone**: turn on **Microphone access**, **Let apps access your microphone** and **Let desktop apps access your microphone**.
2. In the program window click the **site settings / padlock** icon (if shown) and set Microphone = **Allow**. If you once clicked “Block”, unblock it here.
3. Unplug and replug the radio’s USB cable (or switch the radio on again), wait until “USB Audio CODEC” appears in Windows (Settings → System → Sound) and **refresh** the program window (**F5**).
4. Still empty? Close the program with **Exit** and start it again with the radio on. As a last resort close the program and delete the folder `%LOCALAPPDATA%\sTRXdr\sTRXdr-browser` (the window profile; the program settings stay in `%APPDATA%\sTRXdr`), start again and allow the microphone.

### 28.4 No connection to the radio / COM port open error

**Symptom:** “Connect CAT” ends with an error, a message about a busy or unavailable port, the frequency does not respond.
{: .sym }

**Cause:** (a) **another program holds the port** — s710dr, WSJT-X, FLDigi, HRD, wfview, N1MM; (b) the **Standard** port was chosen instead of **Enhanced** (Yaesu); (c) the **Silicon Labs CP210x** driver is missing (a yellow exclamation mark in Device Manager); (d) **wrong baud rate**, stop bits or CAT RTS, or (IC-7300) a wrong **CI-V address** (default **0x94**).
{: .cause }

**How to fix:**
{: .fix }

1. Close **all** other programs that use the radio (also in the tray and in Task Manager). Only one program can hold the port.
2. Device Manager → **Ports (COM & LPT)**: there should be “Silicon Labs … CP210x” entries. Missing or with an exclamation mark → install the driver (6.1) with USB unplugged.
3. ⚙ Settings → CAT: **Enhanced COM Port** (FT-710, FTDX101D) or the only CP210x (IC-7300). Baud rate and stop bits per the table in 6.2: FT-710 38400 / 2 bits, other Yaesu 38400 / 1 bit, Icom 115200 / 1 bit — matching the radio menu (5.1–5.3).
4. **IC-7300:** ⚙ Settings → Radio → **CI-V address = 94h** (as in the radio: MENU → SET → Connectors → CI-V Address); CI-V USB Port = *Unlink from [REMOTE]*.
5. Switch the radio off and on, unplug and replug USB, click **Connect CAT**. The program retries by itself a few times — give it a moment.

### 28.5 The CAT connection drops during operation (Serial port not found)

**Symptom:** after a while, especially **while transmitting**, the message *Serial port not found* / the connection is lost; the program shows “no CAT” although the radio works.
{: .sym }

**Cause:** (a) Windows **switches the USB port off to save power** (“USB selective suspend” in the power plan); (b) **RF interference**: while transmitting, RF returns to the computer along the USB cable without ferrite cores and momentarily “hangs” the USB bridge.
{: .cause }

**How to fix:**
{: .fix }

1. Control Panel → **Power Options** → *Change plan settings* → *Change advanced power settings* → **USB settings → USB selective suspend setting = Disabled**.
2. Device Manager → *Universal Serial Bus controllers* → USB hubs → Properties → *Power Management* → untick **Allow the computer to turn off this device…**.
3. Put **ferrite cores** on the USB cable (preferably at both ends), use a short, good cable; do not run it parallel to the antenna cable. Check the station grounding.
4. Test: reduce power (e.g. 20 W). If the disconnects stop, RF is the cause.
5. After a drop click **Connect CAT** (the “connect automatically” option does the same).

### 28.6 No sound from the radio, overload, squeal or feedback

**Symptom:** silence in AUDIO although there are signals; or the sound crackles / is overloaded; or you hear a **squeal** (feedback, an echo of your own audio).
{: .sym }

**Cause:** (a) **“(auto)”** was chosen as the input instead of *USB Audio CODEC*; (b) **“Listen to this device”** is on in Windows for the USB Audio CODEC microphone — the radio audio returns to the speakers and to the radio; (c) **input level too high** in Windows or **USB OUT LEVEL** in the radio.
{: .cause }

**How to fix:**
{: .fix }

1. ⚙ Settings → Audio → **input = Microphone (USB Audio CODEC)** (not “(auto)”), then AUDIO → **Start**; check that **Mute** is not pressed.
2. Windows → *Settings → System → Sound → More sound settings → Recording* → *USB Audio CODEC microphone* → Properties → **Listen** tab → **untick “Listen to this device”**.
3. **Levels** tab: set about **30–60%**; in **Advanced** turn off “enhancements” and exclusive mode if the sound stutters. The **IN** meter in the program should show about −30…−10 dBFS; if it is in red, lower the level in Windows or USB OUT LEVEL in the radio (chapter 7).
4. Do not set the radio as the Windows **default device** (system sounds would go on air) and do not choose *Microphone (USB Audio CODEC)* as the “PC microphone”.
5. Squeal while transmitting: use headphones so the speaker does not return to the microphone.

### 28.7 FT8 / PSK31 does not decode although signals are on the waterfall

**Symptom:** the waterfall shows traces, but the decode list is empty or very short.
{: .sym }

**Cause:** (a) **the Windows clock is off** — FT8 needs time accurate to **under 1 s** (NTP synchronisation); without it the program does not transmit and decoding is poorer; (b) **wrong sideband** — it must be **USB / DATA-U** (not LSB, not AM); (c) **a radio filter that is too narrow** (e.g. 500 Hz) cuts the FT8 band (up to 3 kHz); (d) audio too quiet or overloaded (28.6).
{: .cause }

**How to fix:**
{: .fix }

1. Windows → *Settings → Time & language → Date & time* → turn on **Set time automatically** and click **Sync now**. In the FT8 header “NTP ±0.x s” should be under 1 s.
2. Set the radio mode to **USB / DATA-U** (the program does it when the module is switched on — check that nobody changed it manually).
3. Widen the radio filter to at least 2.4–3 kHz.
4. Audio input = *USB Audio CODEC*, IN level about −30…−10 dBFS. The program's own filters (AI NR, BPF, VAD gate) do not affect decoding (13.2.1).
5. Dial on the standard FT8 frequency (17.2.2, step 2).

### 28.8 CW: the radio does not key / the decoder loses the start / does not catch weak stations

**Symptom:** (a) after “SEND” the radio does not send CW; (b) the decoder loses the first letters; (c) weak stations are not decoded.
{: .sym }

**Cause:** (a) **BK-IN** (break-in) is off in the radio; (b) the decoder needs a moment to lock onto the tone, and the decoder tone does not match the received one; (c) the weak-signal mode is off.
{: .cause }

**How to fix:**
{: .fix }

1. Turn **BK-IN** on in the radio (the program sets it itself when the CW module is switched on — check that it was not switched off).
2. Tune the station so that its tone matches the radio’s sidetone (CW PITCH) — click the centre of the trace on the spectrum.
3. Turn on the **weak-signal mode** (17.1.6). The decoder has a **pre-roll of about 1.5 s**, so after locking onto the tone it recovers the start of the call.
4. **Before / After the filter** concerns the **program’s filters** (BPF / NR in AUDIO), not the radio’s. “Before” = the decoder sees the full signal (default); “After” = what you hear after the filters.
5. Narrow the radio filter (e.g. 250–500 Hz) and turn on BPF CW in AUDIO.
6. CW is sent by the radio’s keyer — check the speed (WPM) and the text in the keyer memory.

### 28.9 PROC or other radio settings differ after leaving a digital mode

**Symptom:** after switching the FT8 / PSK31 / SSTV module off, the speech processor PROC, power, mode or filter did not return to the previous values.
{: .sym }

**Cause:** a digital module sets PROC / COMP to zero while it works (on purpose, for a clean signal) and restores them **after the transmission ends**. If you switch the module off **during transmission (TX)**, the radio rejects the command and the settings return only a moment later.
{: .cause }

**How to fix:**
{: .fix }

1. **Wait for receive (RX)** or press **Stop TX**, and only then switch the module off.
2. If the settings did not return: switch the module on and off once more, now in receive.
3. Rescue: ⚙ Settings → **Radio backups** → pick the backup from before the digital work (the program makes one at every connection) → **Restore** (chapter 21).
4. You can also set PROC manually in the TX panel.

### 28.10 Remote access from the phone over Tailscale does not work

**Symptom:** the phone does not open the program page, “cannot connect”, no PIN window.
{: .sym }

**Cause:** (a) **Tailscale is not running on both devices** (the computer at the radio and the phone) or they are on different accounts; (b) the **Windows firewall** blocks port **8713** (home network and the 100.x.y.z address); the `…ts.net` address does not use it; (c) **127.0.0.1** was typed (the “this very computer” address — it will not work on the phone) instead of the **100.x.y.z** address or the `…ts.net` name from Tailscale.
{: .cause }

**How to fix:**
{: .fix }

1. Open Tailscale on both devices and check that they are **logged in with the same account** and connected (https://login.tailscale.com/admin/machines).
2. In ⚙ Settings → **Phone / Internet** click **Copy** next to the Tailscale address and paste it on the phone (do not retype). Use `https://…ts.net/` (with the microphone) or `http://100.x.y.z:8713/m/`.
3. On the computer at the radio in cmd: `tailscale serve --bg 8712`, then `tailscale serve status` (19.3).
4. Firewall: when Windows asks for access, allow **sTRXdr** on the private network; or *Windows Security → Firewall → Allow an app* → add sTRXdr.exe; optionally a rule for port 8713.
5. The computer at the radio **must be on** with the program window open; in the settings tick “Allow access” and set a PIN (19.2).
6. The phone keeps asking for the PIN → the session expired; enter the PIN again.

### 28.11 “I spoiled the colours” or the interface slowed down after many hours

**Symptom:** unreadable text, strange colours; or after many hours of work the spectrum and buttons respond slowly and the sound stutters.
{: .sym }

**Cause:** (a) experiments with palettes and the brightness slider; (b) long browser run (memory, many open windows, fast waterfall ×3, heavy averaging).
{: .cause }

**How to fix:**
{: .fix }

1. ⚙ Settings → Appearance → **Reset appearance** — restores colours and theme. Radio settings and the log are not touched.
2. **Refresh the window** (**F5**) — frees memory without closing the program.
3. Check that ⚙ Settings → Appearance → **Save CPU** is on, and turn **Glow** off there. Close unneeded Chrome windows and programs that load the processor heavily. Use the waterfall ×1; switch AI NR off if not needed.
4. Once a day close the program with **Exit** and start it again.
5. If the problem returns, send the author the diagnostic log: the file `sTRXdr-diag.txt` is in the program data folder (`%APPDATA%\sTRXdr`). Easiest: ⚙ Settings → **Diagnostics → Zip logs to send** (24.3). Passwords in the log are masked.

### 28.12 The speech translator does not work or does not download the model

**Symptom:** after clicking download nothing happens, an error appears or the translator shows no text.
{: .sym }

**Cause:** (a) **no internet** during the first download from Hugging Face / GitHub (or “No internet connections” is on); (b) **antivirus or firewall** blocks the download or deletes the downloaded program (an unknown .exe); (c) **the radio audio input is not selected**; (d) the computer is too weak for the large model.
{: .cause }

**How to fix:**
{: .fix }

1. Check the internet (open https://huggingface.co in a browser). In ⚙ Settings → Phone / Internet **turn off** “No internet connections” for the time of the download (without the internet you will later see only the original text, without a translation).
2. Windows Security → Protection history: if a file from `%LOCALAPPDATA%\sTRXdr\whisper\` was deleted, choose **Allow** and add that folder to the exclusions (as in chapter 25), then download again.
3. Settings → Audio → **input = USB Audio CODEC** and **Start** in AUDIO — the translator listens to that audio.
4. A damaged download: close the program, delete the folder `%LOCALAPPDATA%\sTRXdr\whisper` and download again.
5. Too slow: choose the smaller model (about 75 MB), close other programs.

### 28.13 The external SDR receiver (RTL-SDR / SDRplay) does not start

**Symptom:** the SDR spectrum does not appear; the message “connection refused” (*actively refused*) or the SDR server does not start.
{: .sym }

**Cause:** (a) for **RTL-SDR** the **WinUSB** driver is missing (installed with **Zadig**); (b) **another SDR program** (SDR#, SDRuno, HDSDR…) holds the device or port 1234; (c) the SDR server (*rtl_tcp* / *rsp_tcp*) is not running; (d) SDRplay: the SDRplay API is missing.
{: .cause }

**How to fix:**
{: .fix }

1. Close **all other SDR programs** — the device serves one program at a time.
2. **RTL-SDR:** run **Zadig** → *Options → List All Devices* → “Bulk-In, Interface (Interface 0)” → driver **WinUSB** → *Replace Driver* (12.3). Unplug and replug the SDR.
3. ⚙ Settings → Radio → spectrum source **External SDR (rtl_tcp)** and the **SDR model** from the list. The program starts the bundled server itself; if the port is busy it picks another one. **Restart server** starts again.
4. **SDRplay:** install the **SDRplay API** (from the manufacturer’s site) and try again.
5. Bias-T (antenna power over the cable) is **always switched off** by the program because it could damage the radio output. Power an active antenna separately.
6. Mirrored or shifted spectrum → *inverted spectrum* / correction (12.3, 24.1).

### 28.14 The window does not open or the audio settings “went back to defaults”

**Symptom:** after starting there is no window; or the window is there but audio and settings look like defaults.
{: .sym }

**Cause:** (a) port **8712** is busy (a second copy of the program or another program) — the window gets a different address and the browser treats it as a “new page”; (b) Chrome / Edge is missing; (c) browser data was cleared.
{: .cause }

**How to fix:**
{: .fix }

1. Close the program with **Exit** (also in the tray), wait a few seconds and start **one** copy.
2. Install Chrome (recommended); the program uses it in a separate profile and does **not** clear your data.
3. Choose the audio again (⚙ Settings → Audio) — the choice is saved at once, and the program finds the device by name even when Windows changes its number.

### 28.15 PTT does not transmit or the radio transmits without modulation

**Symptom:** the PTT button does nothing; or the radio transmits but with no voice.
{: .sym }

**Cause:** transmitting is off in the settings, no CAT, no output to the radio, the window is inactive; the wrong modulation source in the radio.
{: .cause }

**How to fix:**
{: .fix }

1. The TX panel shows the **reason** — remove it (consent to transmit: 16.2).
2. **Hold** PTT (do not click) — releasing it or losing the window focus ends transmitting (a safety feature).
3. No voice: output to the radio = *Speakers (USB Audio CODEC)*, the modulation source in the radio (chapter 5), “PC microphone” is your microphone (not USB Audio CODEC).
4. Transmitting ends by itself after the time limit (180 s by default) — that is normal; raise the limit in the settings if needed.

### 28.16 Windows Defender deletes the program

A false positive — how to restore the file and add an exception: chapter 25.

### 28.17 Winlink: "playbackdevice … not found" or "AccountDoesNotExist"

<div class="sym" markdown="1">**Symptom:** the session log shows `ERROR: playbackdevice = 'USB AUDIO CODEC' not found` and ardopcf stops; or `400 AccountDoesNotExist`.</div>
<div class="cause" markdown="1">**Cause:** the name in "Radio sound card" does not match the Windows device names (e.g. the card is called *USB Audio Device*); the Winlink account does not exist yet.</div>
<div class="fix" markdown="1">**Fix:** pick the radio card from the list (**★ radio**) or use **✎ Other…** to type, from the log, the part of the name common to the radio input and output (e.g. **USB Audio Device**), save and re-enable the module. Create the account once with Winlink Express (Telnet) — 17.7. Telnet works even without a sound card.</div>

### 28.18 Hamlib: no connection to the radio

<div class="sym" markdown="1">**Symptom:** the "Other radio (Hamlib)" profile does not connect or does not change frequency.</div>
<div class="cause" markdown="1">**Cause:** Hamlib not downloaded, wrong model number, COM port or speed; another program holds the port; the external rigctld is not running at the given host:port.</div>
<div class="fix" markdown="1">**Fix:** click **Download Hamlib**, pick the model from the list, check port and speed (as in the radio menu), close other CAT programs. If CAT works but the radio refuses to transmit, set **PTT** to RTS or DTR (4.6). Functions the model does not support in Hamlib are disabled with a single log entry.</div>

### 28.19 "Check for updates" reports an error

<div class="fix" markdown="1">**Fix:** "Radio is transmitting" — stop transmitting. "No connection to the program website" — check the internet and try later. If the installer does not start, download it manually from **strxdr.netlify.app** — your settings are kept.</div>

### 28.20 A Yaesu transceiver stops responding after the computer has run a long time

<div class="sym" markdown="1">**Symptom:** a Yaesu transceiver is connected by USB, the computer has run for a long time without the transceiver being switched on, and after you switch it on the program does not connect to CAT or there is no sound from the USB card.</div>
<div class="cause" markdown="1">**Cause:** this is a Yaesu hardware issue, not a program fault. When the transceiver is connected over USB and the computer runs for a long time without the transceiver being switched on, the transceiver may need a power reset.</div>
<div class="fix" markdown="1">**Fix:** switch the transceiver's power off for a moment (power switch or unplugging the power supply) and on again. Then refresh the program window and connect CAT (6.2). If that does not help, unplug and replug the USB cable. The same entry is in ⚙ Settings → Troubleshooting.</div>

### 28.21 Did not find your problem?

See the symptom table (24.1). If it does not help, report the problem (24.2) and attach the ZIP log (24.3) — describe step by step what you clicked and what happened.

## 29. The Linux version

The Linux version works just like Windows: the same interface, CAT / CI-V, sound from the USB card, spectrum and waterfall, modules, log, remote operation and updating. Only the installation and the USB permissions differ.

The Linux version has the same features as the Windows version (no beta label since 3.2.0). Please report problems to the author (24.2) with the `sTRXdr-diag.txt` log.

### 29.1 Requirements

- An **x86_64** computer (no Raspberry Pi) running a system with **glibc 2.34 or newer**: Ubuntu 22.04+, Debian 12+, Fedora 35+ or newer.
- **Chrome, Chromium, Edge or Brave** — the program opens its window in “--app” mode; if it finds none of them, it opens the default browser.
- **Install Chrome or Chromium** (e.g. Arch: `sudo pacman -S chromium`, Ubuntu/Debian: `sudo apt install chromium`, or Google Chrome from Google). Without them the program opens in Firefox, and in sTRXdr 3.2.0 and older Firefox sends all audio only to the system's **default sound card**: the modulation does not reach the radio (it transmits without audio) and the computer speakers may howl with feedback. From version 3.3.0 the sound card choice also works in Firefox, but Chrome/Chromium remains recommended.
- A transceiver with a USB cable. CAT is the `/dev/ttyUSB*` or `/dev/ttyACM*` port (the program detects it by VID/PID); sound is the transceiver's USB card visible in the system.

### 29.2 Running it

1. Download `sTRXdr-3.7.0-x86_64.AppImage` from the program website (strxdr.netlify.app).
2. Make the file executable: `chmod +x sTRXdr-3.7.0-x86_64.AppImage` (or in the file manager: Properties → Allow executing file).
3. Run it: `./sTRXdr-3.7.0-x86_64.AppImage`. FUSE is not needed.
4. Then as in chapter 4: choose the transceiver, ⚙ Settings → CAT (the port, e.g. `/dev/ttyUSB0`) and Audio.

The program exits when you close its window.

### 29.3 Where the files are

- Settings, QSO log and the diagnostic log (`sTRXdr.json`, `sTRXdr-log.json`, `sTRXdr-diag.txt`): `~/.config/sTRXdr`.
- Tools downloaded by the program (e.g. Pat and ardopcf for Winlink): `~/.local/share/sTRXdr`.
- The speech translator (whisper), `rigctld` (Hamlib) and `rtl_tcp` (RTL-SDR) are found by the program in the system `PATH` — install them from your package manager.
- The log to send to the author: `~/.config/sTRXdr/sTRXdr-diag.txt` (24.3).

### 29.4 USB permissions

1. **CAT port:** add your user to the `dialout` group: `sudo usermod -aG dialout $USER`, then log out and back in (Arch and Manjaro: the `uucp` group). When permissions are missing the program writes this hint into the log and the window.
2. **FT-710 scope** (FT4222 chip, USB 0403:601C): create the file `/etc/udev/rules.d/99-strxdr.rules` with the line:

   `SUBSYSTEM=="usb", ATTRS{idVendor}=="0403", ATTRS{idProduct}=="601c", MODE="0660", GROUP="plugdev", TAG+="uaccess"`

   Then `sudo udevadm control --reload-rules && sudo udevadm trigger` and replug the transceiver's USB cable.
3. **The `libft4222.so` library:** it may not be distributed with the program (FTDI licence). Download “LibFT4222 Linux” from the FTDI website, unpack it and pick the folder in ⚙ Settings → Radio.
4. **Port busy although other programs are closed:** ModemManager sometimes grabs `/dev/ttyACM*` — disable it: `sudo systemctl disable --now ModemManager`.

The same hints are in ⚙ Settings → Troubleshooting.

### 29.5 Updating and differences from Windows

- **Check for updates** (⚙ Settings → Version) downloads a new AppImage and replaces the current file.
- The CP210x drivers are part of the Linux kernel; the installer and the drivers from chapter 6 are not needed. The FT-710 scope only needs the library from 29.4.
- A virtual port (pty, socat, bridges) also connects without the RTS/DTR modem lines.
- Winlink: Pat and ardopcf are downloaded in their Linux versions with one click.

**Not working? Check:** the program does not start — the execute permission (29.2, step 2) and glibc 2.34; CAT does not connect — the `dialout` group and logging in again (29.4); sound does not reach the radio — Chrome or Chromium (29.1).

---

## 30. Android apps: phone, Android Auto and Wear OS

The apps **do not control the transceiver directly**. They connect to the sTRXdr program on the computer at the transceiver (the server, chapter 19) over Tailscale or your home network and use the same protection: the PIN and the transmit consents. **The program window on the computer must be open**, because it provides the audio.

### 30.1 Preparation and installation

1. On the computer: ⚙ Settings → **Phone / Internet** — enable phone access and set a PIN; set up Tailscale as in 19.3. Transmitting from the phone needs the consents from 19.2.
2. Download `sTRXdr-android-3.7.0.apk` from the program website (Android 8.0 or newer).
3. Allow installation from outside the store: Settings → Apps → Special access → **Install unknown apps** → pick your browser or the Files app → **Allow** (menu names depend on the phone maker).
4. Open the downloaded file and install the app.

### 30.2 Connecting to the program

On first start choose **Profiles → + New** and enter: **Profile name**, **Address (Tailscale / LAN)** — e.g. `100.x.y.z`, `computer.tailnet.ts.net` or `192.168.1.10` — and the **PIN**; then **CONNECT**. You can keep several profiles (e.g. home and travel); **Delete** removes a profile. After connecting, the panel opens as in 19.4, extended with the features from 30.3.

When connecting fails, the app shows the reason, e.g.: “Tailscale is off on this phone” (the **Open Tailscale** button), “sTRXdr does not answer at this address”, “Wrong PIN”, “Phone access is disabled on the computer”.

### 30.3 Phone app features

- **Background listening** — the sound keeps playing with the screen off and when you switch to another app. The notification has **step −**, **receive audio** (on / off), **step +** and **Disconnect** buttons.
- **PTT on the volume button** — hold a volume button (up or down); the ☰ menu has a “PTT on the volume button” switch (on by default). You transmit **only while you hold it**; releasing the button, losing the link or the TX time limit ends the transmission (the program's watchdog on the computer, 16.4). The phone vibrates while transmitting, and the receive audio in the phone speaker is muted for that time. The microphone permission is needed (the app asks on first use).
- **8 tuning steps:** 10 Hz, 50 Hz, 100 Hz, 500 Hz, 1 kHz, 5 kHz, 10 kHz, 100 kHz. The chosen step is shared by the panel, the notification, Android Auto and the watch.
- **Ordinary watches** control it through the media buttons: next / previous = frequency ± step.
- Dark or light theme, 9 interface languages (☰ menu), the **Project supporters** list and the “powered by SQ9TN” footer.

When transmitting is not possible the app shows the reason: transmitting disabled on the computer or from the phone, no CAT, the program window closed, or no output to the radio (⚙ Settings → Transmit).

### 30.4 Android Auto

The app is a **media app**: in the car it appears among the media apps.

- **Listening** to the transceiver; the track description shows the frequency, mode and S-meter.
- **Next / previous** changes the frequency by ± step; the **Step −/+** and **Band −/+** actions; pick lists for **step, band and mode**.
- **Voice search:** e.g. “20” (20 m band), “14.250” (frequency), “USB” (mode).
- **There is no transmitting** — for safety while driving.

Because the app does not come from Google Play, you have to enable unknown sources in Android Auto:

1. On the phone open the Android Auto settings.
2. Scroll to **Version** and tap it **10 times** (developer mode).
3. Menu (three dots) → **Developer settings** → tick **Unknown sources**.
4. Disconnect and reconnect the phone to the car.

### 30.5 Wear OS

1. First install the phone app (30.1) and connect it to the program.
2. Install `sTRXdr-wear-3.7.0.apk` on the watch through **ADB** (on the watch enable Developer options and ADB debugging, then on the computer `adb connect watch-address:port` and `adb install sTRXdr-wear-3.7.0.apk`) or with the **Wear Installer** app. Wear OS 3 or newer is required.
3. The watch reaches the transceiver **through the phone** — it needs no internet of its own, but the phone must have the app running with an active connection. Without the phone the watch shows “No phone with sTRXdr”.
4. The screen: frequency, mode and S-meter (moves smoothly since 3.6). The **crown or bezel** changes the frequency by the chosen step (with a vibration). **MENU:** step, band, mode, receive audio. **PTT:** hold the button — you transmit only while you hold it.

The Wear OS app is new. If something does not work on your watch, report it to the author (24.2) with the watch model.

### 30.6 Common problems

- **“Tailscale is off on this phone”** — switch Tailscale on on the phone (the **Open Tailscale** button).
- **“No connection to the computer”** — check that sTRXdr is running on the computer and the phone is on the same Wi-Fi or in Tailscale (19.6, 28.10).
- **No sound** — the sTRXdr window on the computer must be open with receive running.
- **“Wrong PIN” / “Too many wrong PINs”** — correct the PIN in the profile or wait a moment.
- **PTT does not transmit** — read the message and check the consents in 19.2 and the output to the radio (16.2).
- **Android Auto does not show the app** — enable “Unknown sources” (30.4).

---

## 31. The macOS version

The macOS version works just like Windows: the same interface, CAT / CI-V, sound from the USB card, spectrum and waterfall (including the FT-710), the CW, FT8, FT4, PSK31, RTTY, SSTV and FM 10 m modules (no Winlink), log, remote operation and updating. It is one app for Macs with **Intel** and **Apple M** processors.

The macOS version (no beta label since 3.2.0) is built the same way as the others; the author has no Mac, so feedback on how it works for you is especially welcome. Please report problems to the author (24.2) with the `sTRXdr-diag.txt` log (31.4), your Mac model and macOS version.

### 31.1 Requirements

- **macOS 13 (Ventura) or newer**, an Intel or Apple M processor (M1, M2, M3, M4…).
- **Chrome, Chromium, Edge or Brave** — the program opens its window in “--app” mode.
- A transceiver with a USB cable.

### 31.2 Installation

1. Download `sTRXdr-3.7.0-macOS.zip` from the program website (strxdr.netlify.app).
2. Unzip it and drag **sTRXdr** to the **Applications** folder. The app has to be in Applications, not in Downloads — otherwise the built-in updater will not work.

### 31.3 First launch

The app is not signed with a paid Apple Developer ID, so macOS warns on first launch that it cannot verify the developer.

1. **macOS 13–14:** right-click the app → **Open → Open**.
2. **macOS 15 and newer** (right-click is no longer enough): try to open the app, close the dialog with **Done** (not “Move to Trash”), then **System Settings → Privacy & Security → “Open Anyway”** next to sTRXdr and confirm with your password.
3. Or in Terminal: `xattr -dr com.apple.quarantine /Applications/sTRXdr.app` and open it normally.

Only needed once; updates installed by the built-in updater do not ask again. Then continue as in chapter 4: choose the transceiver, ⚙ Settings → CAT and Audio.

### 31.4 Where the files are

- The program: `/Applications/sTRXdr.app`.
- Settings, log and the diagnostic log: `~/Library/Application Support/sTRXdr` (the file to send to the author: `sTRXdr-diag.txt`).
- Uninstalling: delete `sTRXdr.app` from Applications and the data folder.

### 31.5 CAT, sound and scope

- **CAT port:** transceivers with a CP210x chip appear as `/dev/cu.SLAB_USBtoUART` (the FT-710 has two ports — choose the first one, Enhanced, for CAT). Choose the port in ⚙ Settings → CAT. Older macOS versions may need the CP210x driver from Silicon Labs.
- **Microphone and sound:** when you first start receiving, macOS asks for microphone permission for the browser. If you did not grant it: **System Settings → Privacy & Security → Microphone** → enable Chrome (or the browser you use).
- **FT-710 scope (FT4222):** the FTDI libraries may not be bundled with the program (FTDI licence). Download **LibFT4222 for macOS** and the D2XX library (`libftd2xx.dylib`) from the FTDI website, unpack them into one folder and point to it in ⚙ Settings → Radio.

### 31.6 Updating and differences from Windows

- **Check for updates** (⚙ Settings → Version) downloads the new version and replaces the app in Applications.
- The Windows installer and drivers from chapters 3 and 6 are not needed.
- Winlink is not available in the macOS version. The speech translator works only if you install the `whisper-cli` program (whisper.cpp) yourself — sTRXdr then downloads the model; nobody has confirmed this yet.
- The program window is a browser window; sTRXdr does not show its own icon in the Dock.

**Not working? Check:** the app does not open — 31.3; no port or sound — 31.5; updating does not work — the app must be in the Applications folder (31.2).

---

<div class="badge"><a href="https://www.qrz.com/db/SQ9TN">powered by <b>SQ9TN</b></a></div>
