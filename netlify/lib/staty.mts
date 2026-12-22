// staty.mts: wspólne reguły statystyk sTRXdr (3.0.5) – budowa i odczyt kluczy w Netlify Blobs.
// Każde zgłoszenie to osobny klucz (bez liczników do podbijania), a wszystkie dane są w samej nazwie klucza,
// więc zliczanie = wylistowanie kluczy z danego dnia. Nie zapisujemy IP, znaku ani innych danych osobowych;
// kraj (dwuliterowy kod, np. PL) ustala Netlify z połączenia – zapisujemy tylko ten kod.

export const STORE = "staty"

// dzień w UTC, np. 2026-12-17
export const day = (d: Date) => d.toISOString().slice(0, 10)

// kod kraju: tylko dwie wielkie litery, inaczej „-”
export const country = (c: unknown) => (/^[A-Z]{2}$/.test(String(c)) ? String(c) : "-")

// tylko bezpieczne znaki, krótko (to dane od obcych – nie ufamy im)
export const clean = (v: unknown, max = 24) => String(v ?? "").replace(/[^A-Za-z0-9._:-]/g, "_").slice(0, max)

// Zgłoszenie z programu (stats.go). Zwraca klucz albo null, gdy dane są złe.
export function appKey(b: any, cc: unknown, now: Date): string | null {
  if (!b || typeof b.id !== "string" || !/^[0-9a-f]{32}$/.test(b.id)) return null
  const err = b.err === "crash" ? "crash" : "-"
  return `app/${day(now)}/${b.id}~${clean(b.v, 16)}~${clean(b.os)}~${clean(b.radio) || "-"}~${err}~${country(cc)}`
}

export function parseAppKey(k: string) {
  const [, d, rest] = k.split("/")
  const [id, v, os, radio, err, cc] = (rest || "").split("~")
  return { day: d, id, v, os, radio, crash: err === "crash", country: cc || "-" }
}

// Sygnał ze strony: wejście albo kliknięcie „Pobierz” (z rodzajem pliku).
export const FILES = ["win", "linux", "mac", "android", "wear", "pdf"]

// Klik w kawę (22.12.2026), gdzie: strona www, okno „słowo od autora”, przyciski w programie na komputerze, telefon.
export const COFFEE = ["strona", "okno", "program", "telefon"]

// Źródło wejścia (19.12.2026): nazwa strony, z której ktoś przyszedł (document.referrer, sam host) → grupa.
// „direct” = brak źródła (wpisany adres, zakładka, link z komunikatora/aplikacji, która go ukrywa); „-” = stara strona bez tej funkcji.
const SRC: [RegExp, string][] = [
  [/(^|\.)(facebook\.com|fb\.com|fb\.me|messenger\.com|instagram\.com)$/, "facebook"],
  [/(^|\.)google\.[a-z.]+$/, "google"],
  [/(^|\.)(youtube\.com|youtu\.be)$/, "youtube"],
  [/(^|\.)(reddit\.com|redd\.it)$/, "reddit"],
  [/(^|\.)qrz\.com$/, "qrz"],
  [/(^|\.)eham\.net$/, "eham"],
  [/(^|\.)(bing\.com|duckduckgo\.com|yahoo\.com|yandex\.[a-z]+|ecosia\.org)$/, "wyszukiwarka"],
  [/(^|\.)github\.com$/, "github"],
  [/^strxdr\.netlify\.app$/, "strona"],
]
export function srcGroup(host: unknown): string {
  if (host === undefined) return "-"
  const h = String(host).toLowerCase().replace(/^www\./, "")
  if (!h) return "direct"
  for (const [re, g] of SRC) if (re.test(h)) return g
  return clean(h, 32) || "direct"
}

// Godzina (19.12.2026): ostatni człon klucza zaczyna się od „hGG-” (godzina UTC 00–23), np. „h13-<losowe>”.
// Starsze klucze mają samo losowe UUID (cyfry szesnastkowe, nigdy „h”), więc odczyt daje dla nich godzinę -1.
const hourTag = (d: Date) => "h" + String(d.getUTCHours()).padStart(2, "0") + "-"

export function hitKey(kind: unknown, file: unknown, cc: unknown, now: Date, rnd: string): string | null {
  const tail = `${country(cc)}/${hourTag(now)}${rnd}`
  if (kind === "visit") return `web/${day(now)}/visit/${srcGroup(file)}/${tail}`
  if (kind === "dl" && FILES.includes(String(file))) return `web/${day(now)}/dl/${file}/${tail}`
  if (kind === "coffee" && COFFEE.includes(String(file))) return `web/${day(now)}/coffee/${file}/${tail}`
  return null
}

export function parseHitKey(k: string) {
  const [, d, kind, file, cc, rnd] = k.split("/")
  const m = /^h(\d\d)-/.exec(rnd || "")
  return { day: d, kind, file, country: cc, hour: m ? Number(m[1]) : -1 }
}
