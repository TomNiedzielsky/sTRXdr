// Testy reguł statystyk (node --test). Uruchamianie: node --test netlify/lib/staty.test.mts
import { test } from "node:test"
import assert from "node:assert/strict"
import { appKey, parseAppKey, hitKey, parseHitKey } from "./staty.mts"

const now = new Date("2026-12-17T10:00:00Z")
const id = "0123456789abcdef0123456789abcdef"

test("zgłoszenie programu → klucz i z powrotem", () => {
  const k = appKey({ id, v: "3.0.5", os: "windows/amd64", radio: "ft710", err: "crash" }, now)
  assert.equal(k, `app/2026-12-17/${id}~3.0.5~windows_amd64~ft710~crash`)
  assert.deepEqual(parseAppKey(k!), { day: "2026-12-17", id, v: "3.0.5", os: "windows_amd64", radio: "ft710", crash: true })
})

test("złe lub wrogie dane są odrzucane albo czyszczone", () => {
  assert.equal(appKey({ id: "SQ9TN" }, now), null)
  assert.equal(appKey(null, now), null)
  const k = appKey({ id, v: "../../x~y", os: "a/b", radio: "", err: "cokolwiek" }, now)!
  assert.ok(!k.slice(4 + 11).includes("/"), k) // po „app/dzień/” nie może być ukośnika
  assert.equal(k.split("~").length, 5)
  assert.ok(k.endsWith("~-~-"))
})

test("sygnały strony", () => {
  assert.equal(hitKey("visit", "", now, "r1"), "web/2026-12-17/visit/-/r1")
  assert.equal(hitKey("dl", "win", now, "r2"), "web/2026-12-17/dl/win/r2")
  assert.equal(hitKey("dl", "virus", now, "r3"), null)
  assert.equal(hitKey("x", "win", now, "r4"), null)
  assert.deepEqual(parseHitKey("web/2026-12-17/dl/mac/r5"), { day: "2026-12-17", kind: "dl", file: "mac" })
})
