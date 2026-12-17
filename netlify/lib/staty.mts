// staty.mts: wspólne reguły statystyk sTRXdr (3.0.5) – budowa i odczyt kluczy w Netlify Blobs.
// Każde zgłoszenie to osobny klucz (bez liczników do podbijania), a wszystkie dane są w samej nazwie klucza,
// więc zliczanie = wylistowanie kluczy z danego dnia. Nie zapisujemy IP, znaku ani innych danych osobowych.

export const STORE = "staty"

// dzień w UTC, np. 2026-12-17
export const day = (d: Date) => d.toISOString().slice(0, 10)

// tylko bezpieczne znaki, krótko (to dane od obcych – nie ufamy im)
export const clean = (v: unknown, max = 24) => String(v ?? "").replace(/[^A-Za-z0-9._:-]/g, "_").slice(0, max)

// Zgłoszenie z programu (stats.go). Zwraca klucz albo null, gdy dane są złe.
export function appKey(b: any, now: Date): string | null {
  if (!b || typeof b.id !== "string" || !/^[0-9a-f]{32}$/.test(b.id)) return null
  const err = b.err === "crash" ? "crash" : "-"
  return `app/${day(now)}/${b.id}~${clean(b.v, 16)}~${clean(b.os)}~${clean(b.radio) || "-"}~${err}`
}

export function parseAppKey(k: string) {
  const [, d, rest] = k.split("/")
  const [id, v, os, radio, err] = (rest || "").split("~")
  return { day: d, id, v, os, radio, crash: err === "crash" }
}

// Sygnał ze strony: wejście albo kliknięcie „Pobierz” (z rodzajem pliku).
export const FILES = ["win", "linux", "mac", "android", "wear", "pdf"]

export function hitKey(kind: unknown, file: unknown, now: Date, rnd: string): string | null {
  if (kind === "visit") return `web/${day(now)}/visit/-/${rnd}`
  if (kind === "dl" && FILES.includes(String(file))) return `web/${day(now)}/dl/${file}/${rnd}`
  return null
}

export function parseHitKey(k: string) {
  const [, d, kind, file] = k.split("/")
  return { day: d, kind, file }
}
