// SPDX-License-Identifier: GPL-3.0-only
// 3.1.0: bramka VAD AUTO (dsp-worklet.js, NR AI). Program sam dobiera NAJMNIEJSZE ustawienie bramki, które jeszcze
// wycisza szum (prośba SQ9TN 18.12.2026, zgłoszenie FTDX101: przy bramce 0 % szum w przerwach):
//   – próg: tuż nad tym, jak RNNoise ocenia sam szum (średnia + 3 odchylenia VAD ramek bez mowy + zapas),
//     więc szum nie otwiera bramki, a słaba mowa tak (próg 0,35…0,85 – zakres suwaka),
//   – głębokość: tylko tyle dB, ile brakuje, by szum w przerwach był VAD_GAP dB pod mową (0…40 dB – zakres suwaka);
//     ciche pasmo = bramka prawie nic nie robi, głośny szum = wycisza mocniej.
// Wszystko na ramkach RNNoise (10 ms); zmiany powolne (sekundy), bez skoków przy każdym słowie.
// Zgłoszenie Tomka 18.12.2026 („AUTO walczy cały czas, wycina”): ciche sylaby w środku mowy liczyły się jako szum,
// próg rósł w czasie mowy aż do 0,85 i bramka cięła coraz więcej. Teraz po rozpoznaniu głosu AUTO przestaje się
// uczyć szumu na VAD_HOLD ramek (każda ramka mowy odnawia ten czas) – uczy się tylko w prawdziwych przerwach.
export const VAD_GAP = 40; // dB: docelowy odstęp mowa – szum w przerwach
// Poziomy AUTO (decyzja Tomka 18.12.2026): najgłębsze wyciszenie 10 / 15 / 20 / 30 / 40 dB – od łagodnego do najmocniejszego
// (Tomek: przy −30 dB głos korespondenta już się psuje; 40 dB = osobny, najmocniejszy poziom i maksimum automatu);
// AUTO dobiera głębokość sam, poziom tylko ją ogranicza. Domyślnie 20 dB (poziom 3).
export const VAD_LV = [10, 15, 20, 30, 40];
export function vadAutoDepth(a, lv) { return Math.min(a.depth, VAD_LV[Math.max(1, Math.min(VAD_LV.length, lv | 0 || 3)) - 1]); }
export const VAD_HOLD = 150; // ramki 10 ms: 1,5 s po ostatniej ramce mowy bez nauki szumu

// Suwak „Czułość mowy” (prośba Tomka 28.12.2026): przesuwa próg rozpoznania mowy bramki, w AUTO i przy bramce ręcznej.
// s 0…1: 0,5 = próg bez zmian; w prawo próg spada nawet do 1/5 (słabsze głosy, ale i szum), w lewo rośnie aż do 0,95 (tylko pewna mowa).
export function vadSens(thr, s) {
  s = s == null ? 0.5 : Math.max(0, Math.min(1, +s));
  return s === 0.5 ? thr : s > 0.5 ? thr * (1 - 1.6 * (s - 0.5)) : Math.max(thr, thr + (0.95 - thr) * (1 - 2 * s));
}

export function vadAutoNew() {
  return { nv: 0.1, nv2: 0.02, en: -60, es: -20, thr: 0.5, depth: 0, hold: 0, run: 0 };
}

// a: stan, vad: 0…1 z RNNoise, eDb: moc ramki po RNNoise [dBFS]
export function vadAutoStep(a, vad, eDb) {
  a.run = vad >= a.thr ? (a.run || 0) + 1 : 0; // pojedyncza ramka nad progiem to zwykle trzask szumu, nie głos
  if (a.run >= 3) a.hold = VAD_HOLD; // głos rozpoznany (30 ms) – zatrzymaj naukę szumu
  else if (a.run > 0) { /* może głos – nie ucz się, czekaj */ }
  else if (a.hold > 0) a.hold--;
  else { // ramka bez mowy: statystyka VAD szumu i poziom szumu (szybko w dół, wolno w górę – nie łapie końcówek słów)
    a.nv += (vad - a.nv) * 0.01; a.nv2 += (vad * vad - a.nv2) * 0.01;
    a.en += (eDb - a.en) * (eDb < a.en ? 0.05 : 0.005);
  }
  if (vad >= 0.8) a.es += (eDb - a.es) * 0.02; // pewna mowa: poziom mowy
  const sd = Math.sqrt(Math.max(0, a.nv2 - a.nv * a.nv));
  a.thr = Math.max(0.35, Math.min(0.85, a.nv + 3 * sd + 0.1));
  a.depth = Math.max(0, Math.min(40, VAD_GAP - (a.es - a.en))); // 40 dB = maksimum automatu (decyzja Tomka 18.12)
  return a;
}
