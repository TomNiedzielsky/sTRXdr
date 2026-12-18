// SPDX-License-Identifier: GPL-3.0-only
// Testy czarnej skrzynki (blackbox.go): pasek czasu, zabezpieczanie nagrań z opisem, zmiana opisu, usuwanie, ochrona.
package main

import (
	"encoding/binary"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func bbTestWav(sec float64) []byte {
	n := int(sec * 16000)
	b := make([]byte, 44+2*n)
	copy(b[0:], "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(36+2*n))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], 16000)
	binary.LittleEndian.PutUint32(b[28:], 32000)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(2*n))
	return b
}

func bbTestDir(t *testing.T) string {
	d := t.TempDir()
	old := bbDir
	bbDir = func() string { return d }
	t.Cleanup(func() { bbDir = old })
	return d
}

func bbReq(method, target string, body []byte, local bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, strings.NewReader(string(body)))
	if local {
		r.RemoteAddr, r.Host = "127.0.0.1:50000", "127.0.0.1:8712"
	}
	w := httptest.NewRecorder()
	handleBB(w, r)
	return w
}

func TestBBEnvelope(t *testing.T) {
	// 1 s pełnej skali na końcu 2-sekundowego okna, 4 punkty: lewa połowa cisza (brak danych), prawa pełna
	pcm := make([]int16, 16000)
	for i := range pcm {
		pcm[i] = 32767
	}
	e := bbEnvelope(pcm, 32000, 4)
	if e[0] != 0 || e[1] != 0 || e[2] != 255 || e[3] != 255 {
		t.Fatalf("pasek: %v", e)
	}
	// −30 dBFS ≈ połowa skali paska
	for i := range pcm {
		pcm[i] = 1036
	}
	if v := bbEnvelope(pcm, 16000, 1)[0]; v < 125 || v > 130 {
		t.Fatalf("−30 dBFS → %d", v)
	}
	if len(bbEnvelope(nil, 960000, bbEnvN)) != bbEnvN {
		t.Fatal("pusty bufor: zła długość")
	}
}

func TestBBKeepListDescDelete(t *testing.T) {
	d := bbTestDir(t)
	utc := "2026-12-18T19:42:05Z"
	desc := "2026-12-18 19:42:05 UTC · 14.205 USB · SP9XYZ\nwołał  DX"
	w := bbReq("POST", "/api/bb/keep?utc="+url.QueryEscape(utc)+"&desc="+url.QueryEscape(desc), bbTestWav(12.34), true)
	if w.Code != 200 {
		t.Fatalf("keep: %d %s", w.Code, w.Body)
	}
	var it bbItem
	json.Unmarshal(w.Body.Bytes(), &it)
	if it.ID != "20261218-194205" || it.UTC != utc || it.Sec != 12.3 || it.Desc != "2026-12-18 19:42:05 UTC · 14.205 USB · SP9XYZ wołał DX" {
		t.Fatalf("wpis: %+v", it)
	}
	if _, err := os.Stat(filepath.Join(d, it.ID+".wav")); err != nil {
		t.Fatal("brak pliku nagrania")
	}
	// drugie nagranie w tej samej sekundzie nie nadpisuje pierwszego
	w = bbReq("POST", "/api/bb/keep?utc="+url.QueryEscape(utc), bbTestWav(1), true)
	var it2 bbItem
	json.Unmarshal(w.Body.Bytes(), &it2)
	if it2.ID != "20261218-194205-2" {
		t.Fatalf("drugie ID: %q", it2.ID)
	}
	// starsze nagranie (brak utc = teraz, zegar cofnięty) ląduje niżej na liście
	oldClock := bbClock
	bbClock = func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	bbReq("POST", "/api/bb/keep", bbTestWav(1), true)
	bbClock = oldClock
	var l []bbItem
	json.Unmarshal(bbReq("GET", "/api/bb/list", nil, false).Body.Bytes(), &l)
	if len(l) != 3 || l[2].ID != "20260101-000000" {
		t.Fatalf("lista: %+v", l)
	}
	// opis
	if w := bbReq("POST", "/api/bb/desc/"+it.ID+"?desc="+url.QueryEscape("nowy opis"), nil, true); w.Code != 204 {
		t.Fatalf("desc: %d", w.Code)
	}
	json.Unmarshal(bbReq("GET", "/api/bb/list", nil, false).Body.Bytes(), &l)
	if l[0].Desc != "nowy opis" && l[1].Desc != "nowy opis" {
		t.Fatalf("opis nie zmieniony: %+v", l)
	}
	// plik
	if w := bbReq("GET", "/api/bb/wav/"+it.ID, nil, false); w.Code != 200 || w.Body.Len() != len(bbTestWav(12.34)) {
		t.Fatalf("wav: %d %d", w.Code, w.Body.Len())
	}
	// usuwanie
	if w := bbReq("DELETE", "/api/bb/wav/"+it.ID, nil, true); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
	if _, err := os.Stat(filepath.Join(d, it.ID+".wav")); !os.IsNotExist(err) {
		t.Fatal("plik nie usunięty")
	}
	json.Unmarshal(bbReq("GET", "/api/bb/list", nil, false).Body.Bytes(), &l)
	if len(l) != 2 {
		t.Fatalf("po usunięciu: %+v", l)
	}
}

func TestBBGuards(t *testing.T) {
	bbTestDir(t)
	if w := bbReq("POST", "/api/bb/keep", bbTestWav(1), false); w.Code != 403 {
		t.Fatalf("zapis z sieci: %d", w.Code)
	}
	if w := bbReq("POST", "/api/bb/keep", []byte("RIFF....WAVEbad"), true); w.Code != 400 {
		t.Fatalf("zły WAV: %d", w.Code)
	}
	bad := bbTestWav(1)
	binary.LittleEndian.PutUint32(bad[24:], 48000)
	if w := bbReq("POST", "/api/bb/keep", bad, true); w.Code != 400 {
		t.Fatalf("WAV 48 kHz: %d", w.Code)
	}
	for _, id := range []string{"..%2F..%2Fsecrets", "x", "20261218-194205.wav"} {
		if w := bbReq("GET", "/api/bb/wav/"+id, nil, false); w.Code != 400 {
			t.Fatalf("id %q: %d", id, w.Code)
		}
	}
	if w := bbReq("DELETE", "/api/bb/wav/20261218-194205", nil, true); w.Code != 404 {
		t.Fatalf("usuwanie nieistniejącego: %d", w.Code)
	}
	var l []bbItem
	if w := bbReq("GET", "/api/bb/list", nil, false); w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &l) != nil || l == nil {
		t.Fatalf("pusta lista: %d %s", w.Code, w.Body)
	}
	if w := bbReq("GET", "/api/bb/env", nil, false); w.Code != 200 || w.Body.Len() != bbEnvN {
		t.Fatalf("env: %d %d", w.Code, w.Body.Len())
	}
	if long := bbCleanDesc(strings.Repeat("ż", 400)); len([]rune(long)) != bbDescMax {
		t.Fatal("opis nie przycięty")
	}
}
