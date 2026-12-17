// Testy reguł statystyk (node --test). Uruchamianie: node --test netlify/lib/staty.test.mts
import { test } from "node:test"
import assert from "node:assert/strict"
import { appKey, parseAppKey, hitKey, parseHitKey } from "./staty.mts"

const now = new Date("2026-12-17T10:00:00Z")
const id = "0123456789abcdef0123456789abcdef"

test("zgłoszenie programu → klucz i z powrotem", () => {
  const k = appKey({ id, v: "3.0.5", os: "windows/amd64", radio: "ft710", err: "crash" }, "PL", now)
  assert.equal(k, `app/2026-12-17/${id}~3.0.5~windows_amd64~ft710~crash~PL`)
  assert.deepEqual(parseAppKey(k!), { day: "2026-12-17", id, v: "3.0.5", os: "windows_amd64", radio: "ft710", crash: true, country: "PL" })
})

test("złe lub wrogie dane są odrzucane albo czyszczone", () => {
  assert.equal(appKey({ id: "SQ9TN" }, "PL", now), null)
  assert.equal(appKey(null, "PL", now), null)
  const k = appKey({ id, v: "../../x~y", os: "a/b", radio: "", err: "cokolwiek" }, "pl/../x", now)!
  assert.ok(!k.slice(4 + 11).includes("/"), k) // po „app/dzień/” nie może być ukośnika
  assert.equal(k.split("~").length, 6)
  assert.ok(k.endsWith("~-~-~-"))
})

test("sygnały strony", () => {
  assert.equal(hitKey("visit", "", "DE", now, "r1"), "web/2026-12-17/visit/-/DE/r1")
  assert.equal(hitKey("dl", "win", undefined, now, "r2"), "web/2026-12-17/dl/win/-/r2")
  assert.equal(hitKey("dl", "virus", "PL", now, "r3"), null)
  assert.equal(hitKey("x", "win", "PL", now, "r4"), null)
  assert.deepEqual(parseHitKey("web/2026-12-17/dl/mac/PL/r5"), { day: "2026-12-17", kind: "dl", file: "mac", country: "PL" })
})
