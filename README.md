# sTRXdr

**A control panel for amateur radio transceivers: CAT / CI-V over USB, USB audio, a large spectrum with waterfall and Peak Hold, a virtual VFO knob, digital modes and remote operation from a phone.**

Version 3.7.0 · by Tomasz Niedzielski, SQ9TN · licence GPL-3.0-only

**Download ready-made programs and manuals (PL / EN): <https://strxdr.netlify.app>**

## What it is

sTRXdr is a single program that runs on the computer next to the transceiver. It opens in its own Chrome / Chromium / Edge / Brave window (`--app` mode, no browser bars) and talks to the transceiver through the USB cable. The interface is dark by default, with a light theme and 9 languages (PL, EN, DE, AR, RU, IT, FR, ES, PT).

- Large **spectrum and waterfall** with Peak Hold and colour palettes, also as a **3D spectrum** (from the transceiver, an RTL-SDR / SDRplay receiver, or an S-meter sweep).
- Full **CAT / CI-V control**: VFO A/B, bands, modes, filters, receiver and transmitter functions, memories, backups of the transceiver settings.
- **Audio** from the USB sound card with DSP (neural noise reduction, noise blanker, notch, equaliser, VAD gate), recording, optional speech translator.
- **Transmitting from the PC microphone** with safety rules: PTT only while held, a watchdog, a TX time limit and SWR protection.
- Modules: **CW** (keyer, decoder, chat), **FT8** and **FT4** with QSO automation, **PSK31**, **RTTY**, **SSTV**, **FM 10 m**, **Winlink** (Pat + ardopcf), DX cluster with alerts for wanted call signs and missing DXCC entities, a 3D DX globe with a band advisor, “who hears me” reports (PSK Reporter, RBN), DX map, a log with contest support, ADIF / Cabrillo, QRZ / HamQTH lookups and QRZ Logbook upload and download.
- A **CAT server** for other programs (WSJT-X, JTDX, Log4OM), several radio profiles and an antenna rotor through `rotctld` (not yet tested on a real rotor).
- **Remote operation**: the program on the PC next to the transceiver is the server; clients are another computer or a phone (browser or app) over Tailscale or the home network, protected by a PIN and separate transmit consents.

## Supported transceivers

| Transceiver | Status |
|---|---|
| Yaesu FT-710 (including the FT4222 spectrum) | supported |
| Yaesu FTDX101D (MAIN/SUB, VC Tune) | supported; spectrum through a small board in the ACC socket or from an SDR |
| Icom IC-7300 | supported |
| Yaesu FTDX10, Yaesu FTDX3000, Yaesu FT-891, Icom IC-7300MK2, Icom IC-7610 | supported (official CAT / CI-V manuals); FTDX10: spectrum through a small board in the ACC socket or from an SDR |
| Other transceivers through Hamlib (`rigctld`) | frequency, mode, PTT, power, S-meter and TX meters, plus the buttons the given radio knows (NB, DNR, AMP, ATT, AGC, SPLIT); no radio spectrum |

Only commands taken from the official manufacturers' CAT / CI-V manuals are used.

## Platforms

| Platform | Status | Notes |
|---|---|---|
| Windows 10 / 11 (64-bit) | release | installer `sTRXdr-<version>-setup.exe` |
| Linux x86_64 | supported | one AppImage, glibc 2.34+ |
| macOS 13+ (Intel and Apple M) | supported | `sTRXdr.app` in a zip, not signed with a paid Apple Developer ID; the author has no Mac, so reports are welcome |
| Android phone | release | WebView panel, listening in the background, PTT on the volume button, Android Auto (media app, no transmitting) |
| Wear OS watch | release | crown / bezel as the VFO knob, S-meter, PTT by holding; works through the phone app |

Binary downloads are on <https://strxdr.netlify.app>. This repository contains the source only.

## Repository layout

```
src/          Go program, web interface (src/web), build scripts (build.sh, build-linux.sh, build-mac.sh, pakuj.sh)
android/      Android phone app, Android Auto and Wear OS (Gradle, Kotlin)
instalator/   NSIS script of the Windows installer
mac-work/     notes on the macOS release
docs/         user manual sources (Markdown, PL and EN; the PDFs are on the website)
licencje/     texts of third-party licences;  THIRD-PARTY.md is the summary
```

## Building

All scripts are run from `src/`. The program is written in Go (see `src/go.mod`) and needs cgo (the FT8 module uses C).

- **Tests:** `cd src && CGO_ENABLED=1 go test ./...`
- **Windows** (cross-built on Linux; needs `gcc-mingw-w64-x86-64`, `makensis`, `7z`): `./build.sh` builds `sTRXdr.exe`, the NSIS installer in `../paczka/`, the Linux AppImage and the macOS zip, and checks the version inside each of them.
- **Linux AppImage:** `./build-linux.sh` (needs gcc, curl; `LABEL=X.Y.Z` changes only the file name).
- **macOS:** `./build-mac.sh` cross-builds a universal Intel + Apple M `sTRXdr.app` on Linux with `zig cc` (zig is downloaded once into `../mac-work/tools`; no Mac or Xcode is needed).
- **Android:** `cd android` and `./gradlew :app:assembleRelease :wear:assembleRelease` (the Gradle wrapper jar is included). Release signing reads `../android-keys/keystore.properties` (`storeFile`, `storePassword`, `keyAlias`, `keyPassword`). That file and the key are **not** part of the repository; without them the build produces unsigned APKs.

The version is defined in one place, `const Version` in `src/main.go`; the build scripts copy it into the Windows resources, the installer and the file names.

## Third-party components and the FTDI libraries

See [THIRD-PARTY.md](THIRD-PARTY.md). The FTDI libraries (`ftd2xx`, `LibFT4222`) are **not** distributed with sTRXdr; each user downloads them from FTDI and points the program to them (see [FTDI-LICENCJA.txt](FTDI-LICENCJA.txt)).

## Privacy

Since 3.0.5 the program sends anonymous usage statistics once a day (random installation number, version, system, radio model, crash flag; the website adds the country code, the IP address is not stored). No call sign, locator, log or other personal data. On by default; turn off in Settings → Version (details: `docs/INSTRUKCJA-EN.md`, section 3.2). Since 3.3.0 a click on the coffee link is counted too (only the click and its place, same switch). In newer versions checking for and installing the version with fixes is counted too (the step and the version number, same switch). Since 3.5.0 you can voluntarily give a reason when uninstalling on Windows (only the reason and version are sent). The website counts visits, download clicks and coffee clicks without cookies.

## Licence

sTRXdr is free software under the **GNU General Public Licence v3.0 only** — see [LICENSE](LICENSE). The program comes without any warranty. Transmitting is your responsibility: check the antenna and the SWR, and set the TOT timer in the transceiver.

Polish version of this file: [README-PL.md](README-PL.md).

---

<a href="https://www.qrz.com/db/SQ9TN">powered by <b>SQ9TN</b></a> — https://www.qrz.com/db/SQ9TN
