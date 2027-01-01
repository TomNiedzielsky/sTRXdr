// Testy reguł statystyk (node --test). Uruchamianie: node --test netlify/lib/staty.test.mts
import { test } from "node:test"
import assert from "node:assert/strict"
import { readFileSync } from "node:fs"
import { BYE, appKey, parseAppKey, hitKey, parseHitKey, srcGroup } from "./staty.mts"

const now = new Date("2026-12-17T10:00:00Z")
const id = "0123456789abcdef0123456789abcdef"

test("zgłoszenie programu → klucz i z powrotem", () => {
  const k = appKey({ id, v: "3.0.5", os: "windows/amd64", radio: "ft710", err: "crash" }, "PL", now)
  assert.equal(k, `app/2026-12-17/${id}~3.0.5~windows_amd64~ft710~crash~PL`)
  assert.deepEqual(parseAppKey(k!), { day: "2026-12-17", id, v: "3.0.5", os: "windows_amd64", radio: "ft710", crash: true, crashV: "3.0.5", country: "PL" })
})

test("awaria zapisana przy wersji, która padła, nie przy tej, która wysłała", () => {
  const k = appKey({ id, v: "3.3.6", os: "windows/amd64", radio: "ft710", err: "crash", errv: "3.3.5" }, "PL", now)!
  const r = parseAppKey(k)
  assert.deepEqual([r.v, r.crash, r.crashV, r.country], ["3.3.6", true, "3.3.5", "PL"])
  const zly = appKey({ id, v: "3.3.6", err: "crash", errv: "../a~b:c" }, "PL", now)!
  assert.equal(zly.split("~").length, 6)
  assert.ok(!zly.slice(15).includes("/"), zly)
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
  assert.equal(hitKey("visit", undefined, "DE", now, "r1"), "web/2026-12-17/visit/-/DE/h10-r1")
  assert.equal(hitKey("dl", "win", undefined, now, "r2"), "web/2026-12-17/dl/win/-/h10-r2")
  assert.equal(hitKey("dl", "virus", "PL", now, "r3"), null)
  assert.equal(hitKey("x", "win", "PL", now, "r4"), null)
  for (const m of ["strona", "okno", "program", "telefon"]) assert.equal(hitKey("coffee", m, "US", now, "k"), `web/2026-12-17/coffee/${m}/US/h10-k`)
  assert.equal(hitKey("coffee", "inne", "US", now, "k"), null)
  assert.deepEqual(parseHitKey("web/2026-12-17/dl/mac/PL/r5"), { day: "2026-12-17", kind: "dl", file: "mac", country: "PL", hour: -1 })
})

test("źródło wejścia → grupa", () => {
  assert.equal(hitKey("visit", "m.facebook.com", "PL", now, "r6"), "web/2026-12-17/visit/facebook/PL/h10-r6")
  assert.equal(hitKey("visit", "", "PL", now, "r7"), "web/2026-12-17/visit/direct/PL/h10-r7")
  assert.equal(hitKey("visit", undefined, "PL", now, "r8"), "web/2026-12-17/visit/-/PL/h10-r8")
  assert.equal(srcGroup("l.facebook.com"), "facebook")
  assert.equal(srcGroup("www.google.pl"), "google")
  assert.equal(srcGroup("youtu.be"), "youtube")
  assert.equal(srcGroup("old.reddit.com"), "reddit")
  assert.equal(srcGroup("www.qrz.com"), "qrz")
  assert.equal(srcGroup("strxdr.netlify.app"), "strona")
  assert.equal(srcGroup("www.sp-forum.pl"), "sp-forum.pl")
  assert.equal(srcGroup("notfacebook.com"), "notfacebook.com")
  const k = hitKey("visit", "a/b~c..//x", "PL", now, "r9")!
  assert.equal(k.split("/").length, 6, k) // wrogie dane nie dodają ukośników
})

test("godzina w kluczu (UTC), odczyt w czasie polskim; stare klucze bez godziny", () => {
  const k = hitKey("visit", "", "PL", new Date("2026-12-19T07:59:00Z"), "abc")!
  assert.equal(k, "web/2026-12-19/visit/direct/PL/h07-abc")
  assert.equal(parseHitKey(k).hour, 8) // odczyt: czas polski
  assert.equal(parseHitKey("web/2026-12-18/visit/-/PL/1b2c3d4e-0000").hour, -1)
  const n = parseHitKey("web/2026-12-18/dl/win/PL/h23-x") // u nas już po północy
  assert.deepEqual([n.day, n.hour], ["2026-12-19", 0])
  assert.ok(appKey({ id }, "PL", new Date("2026-12-18T23:30:00Z"))!.startsWith("app/2026-12-19/"))
})

test("powód odinstalowania → klucz; złe dane odrzucone albo wyczyszczone", () => {
  assert.equal(hitKey("bye", "crash", "PL", now, "r", "3.4.1"), "web/2026-12-17/bye/crash~3.4.1/PL/h10-r")
  assert.equal(hitKey("bye", "crash", "PL", now, "r"), "web/2026-12-17/bye/crash~-/PL/h10-r")
  assert.equal(hitKey("bye", "", "PL", now, "r", "3.4.1"), null)
  assert.equal(hitKey("bye", "cokolwiek", "PL", now, "r", "3.4.1"), null)
  const k = hitKey("bye", "other", "PL", now, "r", "../a~b/c")!
  assert.deepEqual([k.split("/").length, k.split("~").length], [6, 2], k)
})

test("te same powody w deinstalatorze, na serwerze i w panelu", () => {
  const read = (p: string) => readFileSync(new URL("../../" + p, import.meta.url), "utf8")
  const nsh = [...read("instalator/powod.nsh").matchAll(/insertmacro WhyOpt \d+ Why_(\w+) "(\w+)"/g)]
  assert.deepEqual(nsh.map((m) => m[2]), BYE)
  for (const m of nsh) assert.equal(m[1], m[2])
  const panel = /const POWOD=\{(.*)\};/.exec(read("strona/staty/index.html"))![1]
  assert.deepEqual([...panel.matchAll(/(\w+):"/g)].map((m) => m[1]), BYE)
})

test("okno odinstalowania podaje adres pomocy po polsku i angielsku", () => {
  const nsh = readFileSync(new URL("../../instalator/powod.nsh", import.meta.url), "utf8")
  assert.match(nsh, /!define WHYMAIL "sq9tn\.cq@gmail\.com"/)
  for (const lang of ["POLISH", "ENGLISH"])
    assert.match(nsh, new RegExp(`LangString WhyHelp \\$\\{LANG_${lang}\\} ".*\\$\\{WHYMAIL\\}`))
  assert.match(nsh, /NSD_CreateLink\} .*WhyHelp/)
})

// Wersja z poprawkami (1.01.2027): tylko znane kroki, numer wersji oczyszczony
test("fix: krok i wersja w kluczu", () => {
  const now = new Date("2027-01-02T10:00:00Z")
  assert.equal(hitKey("fix", "ok", "PL", now, "r", "4.0.1"), "web/2027-01-02/fix/ok~4.0.1/PL/h10-r")
  assert.equal(hitKey("fix", "cokolwiek", "PL", now, "r", "4.0.1"), null)
  assert.equal(parseHitKey(hitKey("fix", "klik", "PL", now, "r", "../a~b/c")!).country, "PL")
})
