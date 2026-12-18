// SPDX-License-Identifier: GPL-3.0-only
// 3.1.0: bramka VAD AUTO (dsp-worklet.js, NR AI). Program sam dobiera NAJMNIEJSZE ustawienie bramki, które jeszcze
// wycisza szum (prośba SQ9TN 18.12.2026, zgłoszenie FTDX101: przy bramce 0 % szum w przerwach):
//   – próg: tuż nad tym, jak RNNoise ocenia sam szum (średnia + 3 odchylenia VAD ramek bez mowy + zapas),
//     więc szum nie otwiera bramki, a słaba mowa tak (próg 0,35…0,85 – zakres suwaka),
//   – głębokość: tylko tyle dB, ile brakuje, by szum w przerwach był VAD_GAP dB pod mową (0…40 dB – zakres suwaka);
//     ciche pasmo = bramka prawie nic nie robi, głośny szum = wycisza mocniej.
// Wszystko na ramkach RNNoise (10 ms); zmiany powolne (sekundy), bez skoków przy każdym słowie.
export const VAD_GAP = 40; // dB: docelowy odstęp mowa – szum w przerwach

export function vadAutoNew() {
  return { nv: 0.1, nv2: 0.02, en: -60, es: -20, thr: 0.5, depth: 0 };
}

// a: stan, vad: 0…1 z RNNoise, eDb: moc ramki po RNNoise [dBFS]
export function vadAutoStep(a, vad, eDb) {
  if (vad < a.thr) { // ramka bez mowy: statystyka VAD szumu i poziom szumu (szybko w dół, wolno w górę – nie łapie końcówek słów)
    a.nv += (vad - a.nv) * 0.01; a.nv2 += (vad * vad - a.nv2) * 0.01;
    a.en += (eDb - a.en) * (eDb < a.en ? 0.05 : 0.005);
  } else if (vad >= 0.8) a.es += (eDb - a.es) * 0.02; // pewna mowa: poziom mowy
  const sd = Math.sqrt(Math.max(0, a.nv2 - a.nv * a.nv));
  a.thr = Math.max(0.35, Math.min(0.85, a.nv + 3 * sd + 0.1));
  a.depth = Math.max(0, Math.min(40, VAD_GAP - (a.es - a.en)));
  return a;
}
