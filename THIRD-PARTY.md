# Third-party components / Składniki zewnętrzne

sTRXdr itself is **GPL-3.0-only** (see `LICENSE`). The components below are compatible with GPL-3.0 (BSD, MIT and Apache-2.0 code can be combined with it). Full licence texts are in `licencje/`.

## Go modules (compiled into the program)

| Component | Version | Licence | Text |
|---|---|---|---|
| github.com/gorilla/websocket | v1.5.4-0.20240701034025-d67f41855da4 | BSD-2-Clause | `licencje/gorilla-websocket-BSD-2-Clause.txt` |
| go.bug.st/serial | v1.8.0 | BSD-3-Clause | `licencje/go-serial-BSD-3-Clause.txt` |
| golang.org/x/sys | v0.50.0 | BSD-3-Clause | `licencje/golang-x-sys-and-Go-BSD-3-Clause.txt` |
| golang.org/x/net | v0.63.0 (indirect) | BSD-3-Clause | same file |
| Go standard library | toolchain go1.27.4 | BSD-3-Clause | same file |

## Bundled code and data

| Component | Licence | Notes |
|---|---|---|
| ft8_lib (K. Goba, YL3JG) with KISS FFT (M. Borgerding) — `src/ft8/lib` | MIT; KISS FFT BSD-3-Clause | FT8 encoder / decoder. `licencje/ft8_lib-MIT.txt` |
| RNNoise (Mozilla, J.-M. Valin, Xiph.Org) | BSD-3-Clause | noise suppression network. `licencje/RNNoise-BSD-3-Clause.txt` |
| @jitsi/rnnoise-wasm 0.2.1 (8x8 / Jitsi) — `src/web/rnnoise-sync.js` | Apache-2.0 | RNNoise compiled to WebAssembly, used unchanged. `licencje/jitsi-rnnoise-wasm-Apache-2.0.txt` |
| FT4222 scope frame layout and init sequence | GPL-3.0 | ported from wfview (W6EL, M0VSE) and n1mm-scope-bridge (N0RC) |
| cty.dat (DXCC prefixes) | free for use | AD1C Country Files, <https://www.country-files.com/> |
| `src/dxold.txt` (past DXpeditions: call signs, dates, DXCC numbers) | GPL-2.0-or-later | selected from CQRLOG `ctyfiles/CallResolution.tbl` (Martin OK1RR; CQRLOG by Petr OK2CQR), <https://github.com/ok2cqr/cqrlog> |
| web/land.json (land map) | public domain | Natural Earth, <https://www.naturalearthdata.com/> |
| `src/rspshim/pthread_shim.c` | own code | small shim used when building the SDRplay helper |

No web fonts are bundled: the interface uses system fonts (Consolas, Cascadia Mono, DejaVu Sans Mono and the default sans-serif). The icons and the logo are the author's own.

## FTDI libraries — NOT distributed

`ftd2xx` (D2XX) and `LibFT4222` are FTDI proprietary libraries, used only to read the FT-710 spectrum. They are **not** part of this repository or of the sTRXdr downloads and must not be redistributed. Each user downloads them from FTDI (<https://ftdichip.com/drivers/d2xx-drivers/>, LibFT4222: <https://ftdichip.com/products/ft4222h/#tab-downloads_tab>) under FTDI's terms (<https://ftdichip.com/driver-licence-terms-details/>) and points the program to them. The program loads them at run time with `dlopen` / `LoadLibrary`. See `FTDI-LICENCJA.txt`.

## Downloaded by the user at run time (not bundled)

| Component | Licence | Use |
|---|---|---|
| Hamlib 4.7.2 | LGPL-2.1+ (library), GPL (tools) | other transceivers via `rigctld` |
| Pat (la5nta) | MIT | Winlink |
| ardopcf (pflarue) | GPL-3.0 | Winlink ARDOP modem |
| whisper.cpp (ggml-org) and ggml models | MIT | optional speech translator |
| rtl_tcp (RTL-SDR), rsp_tcp (SDRplay RSPTCPServer) | GPL-2.0+ / MIT; the SDRplay API is installed by the user under SDRplay's terms | optional SDR spectrum source |

## Build tools (not part of the program)

- **zig** (<https://ziglang.org>, MIT) — only as the C compiler and linker for the macOS build. Not included in the resulting application. No Apple code or SDK is bundled.
- mingw-w64 (cross compiler for Windows), NSIS (installer), AppImage tools (`appimagetool`, runtime), 7-Zip (version check).

## Android and Wear OS apps (`android/`)

| Dependency | Licence |
|---|---|
| Kotlin standard library, kotlinx | Apache-2.0 |
| androidx.core:core-ktx 1.13.1, androidx.appcompat 1.7.0, androidx.media 1.7.0, androidx.webkit 1.12.1, androidx.activity:activity-compose 1.9.3 | Apache-2.0 |
| com.google.android.material:material 1.12.0 | Apache-2.0 |
| androidx.wear.compose (material, foundation, navigation) 1.4.0 | Apache-2.0 |
| com.squareup.okhttp3:okhttp 4.12.0 (and Okio) | Apache-2.0 |
| com.google.android.gms:play-services-wearable 19.0.0 | Google Play services SDK terms (proprietary; used for the phone ↔ watch Data Layer) |

The apps bundle the same web interface (`src/web/m`) as the program.

## Apple, Yaesu, Icom, FTDI

Product names are trademarks of their owners and are used only to describe compatibility. sTRXdr is an independent project.

---

powered by SQ9TN — https://www.qrz.com/db/SQ9TN
