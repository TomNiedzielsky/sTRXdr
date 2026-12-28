// SPDX-License-Identifier: GPL-3.0-only
// Okno powitalne wersji: nowości, kontakt i pytanie o kawę (web/thanks.js, treść nowości web/news.js). Decyzja Tomka
// 28.12.2026: samo pokazuje się w KAŻDEJ nowej wersji (dotąd tylko w nieparzystych). „Tak” / „Nie” = spokój do następnej wersji.
package main

// thanksAsk: czy pokazać okno w wersji v; answered = wersja, w której użytkownik ostatnio odpowiedział (Config.Thanks;
// do 3.5.2 zapisywane jako „3.5”, więc po aktualizacji okno pokaże się każdemu).
func thanksAsk(v, answered string) bool { return v != "dev" && v != answered }
