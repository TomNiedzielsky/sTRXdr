// SPDX-License-Identifier: GPL-3.0-only
// sTRXdr 3.2.0: przycisk „📁 Otwórz folder programu” – w oknie pomocy o bibliotekach FTDI (LibFT4222-64.dll, ftd2xx.dll)
// i w Ustawienia → Radio; otwiera folder z sTRXdr.exe, żeby nie trzeba go szukać (polecenie openExeDir).
// openDirBtn: HTML przycisku (pl = polski, inaczej angielski – okno pomocy jest PL/ENG)
function openDirBtn(pl){return `<button class="btn sm" data-open-exe>📁 ${pl?"Otwórz folder programu":"Open program folder"}</button>`}
if(typeof module!=="undefined")module.exports={openDirBtn};
if(typeof document!=="undefined")document.addEventListener("click",e=>{const b=e.target.closest&&e.target.closest("[data-open-exe]");if(b){e.preventDefault();send({cmd:"openExeDir"})}});
